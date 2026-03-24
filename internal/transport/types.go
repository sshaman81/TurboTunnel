package transport

import (
	"crypto/tls"
	"fmt"
	"io"
	mathrand "math/rand"
	"net/http"
	"strings"
	"sync"
	"time"

	quic "github.com/quic-go/quic-go"
	"github.com/redis/go-redis/v9"
	"turbotunnel/internal/auth"
)

func init() {
	mathrand.Seed(time.Now().UnixNano())
}

type Client struct {
	serverAddr   string
	upstreamAddr string
	desiredRoute string
	token        string
	tlsConfig    *tls.Config
	quicConfig   *quic.Config
	disableQUIC  bool
	httpClient   *http.Client
}

type Server struct {
	listenAddr    string
	publicAddr    string
	publicTLSAddr string
	publicBaseURL string
	quicTLSConfig *tls.Config
	httpTLSConfig *tls.Config
	quicConfig    *quic.Config
	redisClient   *redis.Client
	authStore     *auth.Store
	sessionMu     sync.RWMutex
	sessions      map[string]*session
}

type routeStatus struct {
	RouteID    string `json:"route_id"`
	PublicURL  string `json:"public_url"`
	Transport  string `json:"transport"`
	RemoteAddr string `json:"remote_addr"`
	AccountID  string `json:"account_id,omitempty"`
}

type SessionInfo struct {
	RemoteAddr string
	OpenedAt   time.Time
	Transport  string
	PublicURL  string
}

type tunnelRequest struct {
	Method string              `json:"method"`
	Path   string              `json:"path"`
	Query  string              `json:"query"`
	Header map[string][]string `json:"header"`
	Body   []byte              `json:"body"`
}

type tunnelResponse struct {
	StatusCode int                 `json:"status_code"`
	Header     map[string][]string `json:"header"`
	Body       []byte              `json:"body"`
	Error      string              `json:"error,omitempty"`
}

type tunnelEnvelope struct {
	Type      string          `json:"type"`
	Transport string          `json:"transport,omitempty"`
	RouteID   string          `json:"route_id,omitempty"`
	Token     string          `json:"token,omitempty"`
	PublicURL string          `json:"public_url,omitempty"`
	Request   *tunnelRequest  `json:"request,omitempty"`
	Response  *tunnelResponse `json:"response,omitempty"`
}

type session struct {
	id         string
	transport  string
	remoteAddr string
	routeID    string
	publicURL  string
	accountID  string
	token      string
	conn       io.ReadWriteCloser
	reader     *sessionReader
	writer     *sessionWriter
	mu         sync.Mutex
}

func NewClient(serverAddr string, upstreamPort int) *Client {
	return &Client{
		serverAddr:   serverAddr,
		upstreamAddr: fmt.Sprintf("http://127.0.0.1:%d", upstreamPort),
		tlsConfig: &tls.Config{
			InsecureSkipVerify: true,
			NextProtos:         []string{"turbotunnel-quic"},
		},
		quicConfig: &quic.Config{
			EnableDatagrams: true,
			KeepAlivePeriod: 15 * time.Second,
		},
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (c *Client) DisableQUIC() {
	c.disableQUIC = true
}

func (c *Client) SetDesiredRoute(route string) {
	c.desiredRoute = strings.TrimSpace(route)
}

func (c *Client) SetToken(token string) {
	c.token = strings.TrimSpace(token)
}

func NewServer(listenAddr string, publicAddr string, publicTLSAddr string, redisAddr string) (*Server, error) {
	leaf, err := generateSelfSignedCert()
	if err != nil {
		return nil, fmt.Errorf("generate QUIC certificate: %w", err)
	}

	return &Server{
		listenAddr:    listenAddr,
		publicAddr:    publicAddr,
		publicTLSAddr: publicTLSAddr,
		publicBaseURL: normalizePublicBaseURL("https", publicTLSAddr),
		redisClient: redis.NewClient(&redis.Options{
			Addr: redisAddr,
		}),
		authStore: auth.NewStore(redisAddr),
		quicTLSConfig: &tls.Config{
			Certificates: []tls.Certificate{leaf},
			NextProtos:   []string{"turbotunnel-quic"},
		},
		httpTLSConfig: &tls.Config{
			Certificates: []tls.Certificate{leaf},
			NextProtos:   []string{"http/1.1"},
		},
		quicConfig: &quic.Config{
			EnableDatagrams: true,
			KeepAlivePeriod: 15 * time.Second,
		},
		sessions: make(map[string]*session),
	}, nil
}

func (s *Server) CurrentSessionInfo() *SessionInfo {
	s.sessionMu.RLock()
	defer s.sessionMu.RUnlock()

	for _, sess := range s.sessions {
		return &SessionInfo{
			RemoteAddr: sess.remoteAddr,
			OpenedAt:   time.Now().UTC(),
			Transport:  sess.transport,
			PublicURL:  sess.publicURL,
		}
	}

	return nil
}

func (s *Server) routeKey(routeID string) string {
	return "turbotunnel:route:" + routeID
}

func newSession(transport string, remoteAddr string, conn io.ReadWriteCloser) *session {
	return &session{
		id:         randomSessionID(),
		transport:  transport,
		remoteAddr: remoteAddr,
		conn:       conn,
		reader:     newSessionReader(conn),
		writer:     newSessionWriter(conn),
	}
}

func (s *Server) assignRoute(sess *session) {
	if sess.routeID == "" {
		sess.routeID = randomRouteID()
	}
	sess.publicURL = s.publicBaseURL + "/" + sess.routeID
}

func (s *Server) sendAssigned(sess *session) error {
	return sess.sendEnvelope(tunnelEnvelope{
		Type:      "assigned",
		RouteID:   sess.routeID,
		PublicURL: sess.publicURL,
	})
}

func (s *Server) sendSessionError(sess *session, statusCode int, err error) {
	_ = sess.sendEnvelope(tunnelEnvelope{
		Type: "error",
		Response: &tunnelResponse{
			StatusCode: statusCode,
			Error:      err.Error(),
		},
	})
}
