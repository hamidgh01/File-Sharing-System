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

func sendRequest(w *bufio.Writer, h proto.Header) error {
	if err := proto.WriteHeader(w, h); err != nil {
		return fmt.Errorf("error writing CFTP Header: %w", err)
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("error flushing writer: %w", err)
	}

	return nil
}

func receiveResponse(r *bufio.Reader) (proto.Header, error) {
	response, err := proto.ParseHeader(r)
	if err != nil {
		return response, fmt.Errorf("error parsing CFTP Header: %w", err)
	}

	return response, nil
}
