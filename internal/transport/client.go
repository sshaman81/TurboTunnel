package transport

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	quic "github.com/quic-go/quic-go"
)

func (c *Client) Serve(ctx context.Context) (*SessionInfo, error) {
	if c.disableQUIC {
		return c.serveTCP(ctx)
	}

	quicCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	info, err := c.serveQUIC(quicCtx, ctx)
	if err == nil {
		return info, nil
	}
	if isRouteConflictError(err) || isInvalidTokenError(err) {
		return nil, err
	}

	tcpInfo, tcpErr := c.serveTCP(ctx)
	if tcpErr != nil {
		if isRouteConflictError(tcpErr) || isInvalidTokenError(tcpErr) {
			return nil, tcpErr
		}
		return nil, fmt.Errorf("QUIC failed (%v), TCP fallback failed: %w", err, tcpErr)
	}

	return tcpInfo, nil
}

func (c *Client) serveQUIC(handshakeCtx context.Context, runCtx context.Context) (*SessionInfo, error) {
	conn, err := quic.DialAddr(handshakeCtx, c.serverAddr, c.tlsConfig, c.quicConfig)
	if err != nil {
		return nil, fmt.Errorf("dial QUIC server %q: %w", c.serverAddr, err)
	}

	stream, err := conn.OpenStreamSync(runCtx)
	if err != nil {
		conn.CloseWithError(1, "stream open failed")
		return nil, fmt.Errorf("open control stream: %w", err)
	}

	sess := newSession("quic", conn.RemoteAddr().String(), &quicStreamConn{Conn: conn, Stream: stream})
	if err := sess.sendEnvelope(tunnelEnvelope{Type: "hello", Transport: "quic", RouteID: c.desiredRoute, Token: c.token}); err != nil {
		conn.CloseWithError(1, "hello failed")
		return nil, fmt.Errorf("send QUIC hello: %w", err)
	}

	assigned, err := sess.readEnvelope()
	if err != nil {
		conn.CloseWithError(1, "assignment failed")
		return nil, fmt.Errorf("read QUIC assignment: %w", err)
	}
	if assigned.Type == "error" && assigned.Response != nil {
		conn.CloseWithError(1, "assignment rejected")
		return nil, errors.New(assigned.Response.Error)
	}
	if assigned.Type != "assigned" {
		conn.CloseWithError(1, "invalid assignment")
		return nil, fmt.Errorf("expected assignment envelope")
	}

	go c.serveSession(runCtx, sess)

	return &SessionInfo{
		RemoteAddr: conn.RemoteAddr().String(),
		OpenedAt:   time.Now().UTC(),
		Transport:  "quic",
		PublicURL:  assigned.PublicURL,
	}, nil
}

func (c *Client) serveTCP(ctx context.Context) (*SessionInfo, error) {
	dialer := &net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", c.serverAddr)
	if err != nil {
		return nil, fmt.Errorf("dial TCP server %q: %w", c.serverAddr, err)
	}

	sess := newSession("tcp", conn.RemoteAddr().String(), conn)
	if err := sess.sendEnvelope(tunnelEnvelope{Type: "hello", Transport: "tcp", RouteID: c.desiredRoute, Token: c.token}); err != nil {
		conn.Close()
		return nil, fmt.Errorf("send TCP hello: %w", err)
	}

	assigned, err := sess.readEnvelope()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("read TCP assignment: %w", err)
	}
	if assigned.Type == "error" && assigned.Response != nil {
		conn.Close()
		return nil, errors.New(assigned.Response.Error)
	}
	if assigned.Type != "assigned" {
		conn.Close()
		return nil, fmt.Errorf("expected assignment envelope")
	}

	go c.serveSession(ctx, sess)

	return &SessionInfo{
		RemoteAddr: conn.RemoteAddr().String(),
		OpenedAt:   time.Now().UTC(),
		Transport:  "tcp",
		PublicURL:  assigned.PublicURL,
	}, nil
}

func (c *Client) serveSession(ctx context.Context, sess *session) {
	defer sess.conn.Close()

	go func() {
		<-ctx.Done()
		_ = sess.conn.Close()
	}()

	for {
		envelope, err := sess.readEnvelope()
		if err != nil {
			return
		}

		if envelope.Type != "request" || envelope.Request == nil {
			continue
		}

		response := c.forwardToUpstream(envelope.Request)
		if err := sess.sendEnvelope(tunnelEnvelope{Type: "response", Response: response}); err != nil {
			return
		}
	}
}

func (c *Client) forwardToUpstream(req *tunnelRequest) *tunnelResponse {
	targetURL := c.upstreamAddr + req.Path
	if req.Query != "" {
		targetURL += "?" + req.Query
	}

	httpReq, err := http.NewRequest(req.Method, targetURL, bytes.NewReader(req.Body))
	if err != nil {
		return &tunnelResponse{StatusCode: http.StatusBadGateway, Error: err.Error()}
	}

	for key, values := range req.Header {
		for _, value := range values {
			httpReq.Header.Add(key, value)
		}
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return &tunnelResponse{StatusCode: http.StatusBadGateway, Error: err.Error()}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &tunnelResponse{StatusCode: http.StatusBadGateway, Error: err.Error()}
	}

	return &tunnelResponse{
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
		Body:       body,
	}
}
