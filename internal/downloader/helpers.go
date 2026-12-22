package downloader

import (
	"bufio"
	"fmt"
	"net"

	proto "github.com/hamidgh01/File-Sharing-System/internal/protocol"
)

func connect(addr string) (*net.TCPConn, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to '%s': %w", addr, err)
	}

	tcpConn, _ := conn.(*net.TCPConn)
	return tcpConn, nil
}

func disconnect(tcpConn *net.TCPConn) {
	_ = tcpConn.Close()
}

func sendRequestAndGetResponse(tcpConn *net.TCPConn, frame proto.CFTPFrame) (proto.CFTPFrame, error) {
	reader, writer := bufio.NewReader(tcpConn), bufio.NewWriter(tcpConn)
	// send request
	if err := proto.WriteFrame(writer, frame); err != nil {
		return proto.CFTPFrame{}, fmt.Errorf("failed to send request. error writing frame: %w", err)
	}

	if err := writer.Flush(); err != nil {
		return proto.CFTPFrame{}, fmt.Errorf("failed to send request. error flushing writer: %w", err)
	}

	// receive response
	response, err := proto.ParseFrame(reader)
	if err != nil {
		return response, fmt.Errorf("failed to receive response. error reading/parsing frame: %w", err)
	}

	return response, nil
}
