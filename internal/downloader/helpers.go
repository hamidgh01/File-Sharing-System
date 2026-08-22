package downloader

import (
	"bufio"
	"fmt"
	"net"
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
