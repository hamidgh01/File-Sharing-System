package downloader

import (
	"bufio"
	"fmt"
	"net"

	proto "github.com/hamidgh01/File-Sharing-System/internal/protocol"
)

func connect(addr string) (*bufio.Reader, *bufio.Writer, net.Conn, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to connect to '%s': %w", addr, err)
	}

	// r, w, c := NewBufferedConn(conn, d.IdleTimeout)
	return bufio.NewReader(conn), bufio.NewWriter(conn), conn, nil
}

func disconnect(conn net.Conn) {
	_ = conn.Close()
}

func sendRequest(w *bufio.Writer, frame proto.CFTPFrame) error {
	if err := proto.WriteFrame(w, frame); err != nil {
		return fmt.Errorf("error writing CFTP frame: %w", err)
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("error flushing writer: %w", err)
	}

	return nil
}

func receiveResponse(r *bufio.Reader) (proto.CFTPFrame, error) {
	response, err := proto.ParseFrame(r)
	if err != nil {
		return response, fmt.Errorf("error parsing CFTP frame: %w", err)
	}

	return response, nil
}
