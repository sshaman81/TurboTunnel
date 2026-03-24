package transport

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"

	quic "github.com/quic-go/quic-go"
)

type sessionReader struct {
	reader *bufio.Reader
}

type sessionWriter struct {
	writer *bufio.Writer
}

func newSessionReader(source io.Reader) *sessionReader {
	return &sessionReader{reader: bufio.NewReader(source)}
}

func newSessionWriter(target io.Writer) *sessionWriter {
	return &sessionWriter{writer: bufio.NewWriter(target)}
}

func (s *session) sendEnvelope(envelope tunnelEnvelope) error {
	data, err := json.Marshal(envelope)
	if err != nil {
		return err
	}

	return s.writer.WriteLine(data)
}

func (s *session) readEnvelope() (tunnelEnvelope, error) {
	line, err := s.reader.ReadLine()
	if err != nil {
		return tunnelEnvelope{}, err
	}

	var envelope tunnelEnvelope
	if err := json.Unmarshal(bytes.TrimSpace(line), &envelope); err != nil {
		return tunnelEnvelope{}, err
	}
	return envelope, nil
}

func (r *sessionReader) ReadLine() ([]byte, error) {
	return r.reader.ReadBytes('\n')
}

func (w *sessionWriter) WriteLine(data []byte) error {
	if _, err := w.writer.Write(data); err != nil {
		return err
	}
	if err := w.writer.WriteByte('\n'); err != nil {
		return err
	}
	return w.writer.Flush()
}

type quicStreamConn struct {
	Conn   *quic.Conn
	Stream *quic.Stream
}

func (q *quicStreamConn) Read(p []byte) (int, error) {
	return (*q.Stream).Read(p)
}

func (q *quicStreamConn) Write(p []byte) (int, error) {
	return (*q.Stream).Write(p)
}

func (q *quicStreamConn) Close() error {
	_ = (*q.Stream).Close()
	return q.Conn.CloseWithError(0, "session closed")
}
