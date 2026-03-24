package transport

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	quic "github.com/quic-go/quic-go"
	"github.com/redis/go-redis/v9"
)

func (s *Server) ListenAndServe(ctx context.Context) error {
	errCh := make(chan error, 4)

	go func() {
		errCh <- s.listenAndServeQUIC(ctx)
	}()
	go func() {
		errCh <- s.listenAndServeTCP(ctx)
	}()
	go func() {
		errCh <- s.serveHTTP(ctx)
	}()
	go func() {
		errCh <- s.serveHTTPS(ctx)
	}()

	select {
	case <-ctx.Done():
		return nil
	case err := <-errCh:
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
}

func (s *Server) registerRoute(ctx context.Context, sess *session) error {
	payload := routeStatus{
		RouteID:    sess.routeID,
		PublicURL:  sess.publicURL,
		Transport:  sess.transport,
		RemoteAddr: sess.remoteAddr,
		AccountID:  sess.accountID,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	claimed, err := s.redisClient.SetNX(ctx, s.routeKey(sess.routeID), data, time.Hour).Result()
	if err != nil {
		return err
	}
	if !claimed {
		return routeInUseError(sess.routeID)
	}

	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	s.sessions[sess.routeID] = sess
	return nil
}

func (s *Server) unregisterRoute(ctx context.Context, routeID string) {
	_ = s.redisClient.Del(ctx, s.routeKey(routeID)).Err()

	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	delete(s.sessions, routeID)
}

func (s *Server) resolveRoute(ctx context.Context, routeID string) (*session, *routeStatus, error) {
	data, err := s.redisClient.Get(ctx, s.routeKey(routeID)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil, nil
		}
		return nil, nil, err
	}

	var payload routeStatus
	if err := json.Unmarshal([]byte(data), &payload); err != nil {
		return nil, nil, err
	}

	s.sessionMu.RLock()
	defer s.sessionMu.RUnlock()

	sess := s.sessions[routeID]
	if sess == nil {
		return nil, &payload, nil
	}

	return sess, &payload, nil
}

func (s *Server) listenAndServeQUIC(ctx context.Context) error {
	listener, err := quic.ListenAddr(s.listenAddr, s.quicTLSConfig, s.quicConfig)
	if err != nil {
		return fmt.Errorf("listen on %q: %w", s.listenAddr, err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("accept QUIC connection: %w", err)
		}

		go s.handleQUICConn(ctx, conn)
	}
}

func (s *Server) handleQUICConn(ctx context.Context, conn *quic.Conn) {
	stream, err := conn.AcceptStream(ctx)
	if err != nil {
		conn.CloseWithError(1, "stream accept failed")
		return
	}

	sess := newSession("quic", conn.RemoteAddr().String(), &quicStreamConn{Conn: conn, Stream: stream})
	if err := s.expectHello(sess); err != nil {
		s.sendSessionError(sess, http.StatusUnauthorized, err)
		_ = sess.conn.Close()
		return
	}

	s.assignRoute(sess)
	if err := s.registerRoute(ctx, sess); err != nil {
		s.sendSessionError(sess, http.StatusConflict, err)
		_ = sess.conn.Close()
		return
	}
	_ = s.sendAssigned(sess)
	<-ctx.Done()
	s.unregisterRoute(context.Background(), sess.routeID)
	_ = sess.conn.Close()
}

func (s *Server) listenAndServeTCP(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.listenAddr)
	if err != nil {
		return fmt.Errorf("listen on TCP %q: %w", s.listenAddr, err)
	}
	defer listener.Close()

	go func() {
		<-ctx.Done()
		_ = listener.Close()
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("accept TCP connection: %w", err)
		}

		go s.handleTCPConn(conn)
	}
}

func (s *Server) handleTCPConn(conn net.Conn) {
	sess := newSession("tcp", conn.RemoteAddr().String(), conn)
	if err := s.expectHello(sess); err != nil {
		s.sendSessionError(sess, http.StatusUnauthorized, err)
		_ = conn.Close()
		return
	}

	s.assignRoute(sess)
	if err := s.registerRoute(context.Background(), sess); err != nil {
		s.sendSessionError(sess, http.StatusConflict, err)
		_ = conn.Close()
		return
	}
	_ = s.sendAssigned(sess)
}

func (s *Server) serveHTTP(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleHTTPRequest)

	server := &http.Server{
		Addr:    s.publicAddr,
		Handler: mux,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("public HTTP server: %w", err)
	}

	return nil
}

func (s *Server) serveHTTPS(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleHTTPRequest)

	server := &http.Server{
		Addr:      s.publicTLSAddr,
		Handler:   mux,
		TLSConfig: s.httpTLSConfig.Clone(),
	}

	listener, err := tls.Listen("tcp", s.publicTLSAddr, s.httpTLSConfig.Clone())
	if err != nil {
		return fmt.Errorf("public HTTPS listener: %w", err)
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("public HTTPS server: %w", err)
	}

	return nil
}

func (s *Server) handleHTTPRequest(w http.ResponseWriter, r *http.Request) {
	requestRouteID := extractRouteID(r.URL.Path)
	if requestRouteID == "" {
		writeRouterError(w, http.StatusNotFound, "missing anonymous tunnel route")
		return
	}

	sess, status, err := s.resolveRoute(r.Context(), requestRouteID)
	if err != nil {
		writeRouterError(w, http.StatusBadGateway, "route lookup failed")
		return
	}
	if status == nil {
		writeRouterError(w, http.StatusNotFound, "unknown anonymous tunnel route")
		return
	}
	if sess == nil {
		writeRouterError(w, http.StatusServiceUnavailable, "tunnel client offline")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeRouterError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer r.Body.Close()

	req := tunnelRequest{
		Method: r.Method,
		Path:   forwardedPath(r.URL.Path, sess.routeID),
		Query:  r.URL.RawQuery,
		Header: r.Header,
		Body:   body,
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()

	if err := sess.sendEnvelope(tunnelEnvelope{Type: "request", Request: &req}); err != nil {
		writeRouterError(w, http.StatusBadGateway, "tunnel request dispatch failed")
		return
	}

	envelope, err := sess.readEnvelope()
	if err != nil {
		writeRouterError(w, http.StatusBadGateway, "tunnel response read failed")
		return
	}

	if envelope.Type != "response" || envelope.Response == nil {
		writeRouterError(w, http.StatusBadGateway, "invalid tunnel response")
		return
	}

	resp := envelope.Response
	if resp.Error != "" {
		writeRouterError(w, resp.StatusCode, resp.Error)
		return
	}

	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	if resp.StatusCode == 0 {
		resp.StatusCode = http.StatusOK
	}

	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(resp.Body)
}

func (s *Server) expectHello(sess *session) error {
	envelope, err := sess.readEnvelope()
	if err != nil {
		return err
	}
	if envelope.Type != "hello" {
		return fmt.Errorf("expected hello envelope")
	}
	sess.routeID = strings.TrimSpace(envelope.RouteID)
	sess.token = strings.TrimSpace(envelope.Token)

	record, err := s.authStore.ValidateToken(context.Background(), sess.token)
	if err != nil {
		return err
	}
	if record != nil {
		sess.accountID = record.AccountID
	} else if sess.token != "" {
		return ErrInvalidToken
	}
	return nil
}
