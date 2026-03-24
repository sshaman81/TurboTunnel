package tui

import (
	"fmt"
	"io"
	"time"

	"turbotunnel/internal/transport"
)

type StatusView struct {
	out io.Writer
}

func NewStatusView(out io.Writer) *StatusView {
	return &StatusView{out: out}
}

func (v *StatusView) RenderConnected(session *transport.SessionInfo, port int, serverAddr string) error {
	_, err := fmt.Fprintf(
		v.out,
		"TurboTunnel Live\n\nStatus: connected\nTransport: %s\nLocal Port: %d\nServer: %s\nRemote: %s\nPublic URL: %s\nStarted: %s\n\nPress Ctrl+C to stop.\n",
		session.Transport,
		port,
		serverAddr,
		session.RemoteAddr,
		session.PublicURL,
		session.OpenedAt.Local().Format(time.RFC3339),
	)
	return err
}

func (v *StatusView) RenderHeartbeat(session *transport.SessionInfo, elapsed time.Duration) error {
	_, err := fmt.Fprintf(
		v.out,
		"[live] transport=%s public_url=%s uptime=%s\n",
		session.Transport,
		session.PublicURL,
		elapsed.Truncate(time.Second).String(),
	)
	return err
}

func (v *StatusView) RenderShutdown() error {
	_, err := fmt.Fprintln(v.out, "\nTunnel stopped.")
	return err
}
