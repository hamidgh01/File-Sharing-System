package downloader

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"time"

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

func receiveDataFrames(ctx context.Context, tcpConn *net.TCPConn, recorder *ProgressRecorder) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		frame, err := proto.ParseFrame(tcpConn)
		if err != nil {
			return fmt.Errorf("failed to receive response. error reading/parsing frame: %w", err)
		}

		switch frame.ResponseType {

		case proto.FileContent:
			if frame.Offset != recorder.downloaded+1 {
				// ToDo: maybe should send error to uploader
				return fmt.Errorf("invalid offset!!! expected: %d / got: %d", recorder.downloaded+1, frame.Offset)
			}
			if _, err := recorder.Write(frame.Payload); err != nil {
				return err
			}

		case proto.Done:
			return nil

		// case proto.ForcePause:
		// ToDo: implement later (used when uploader performs graceful shutdown)

		case proto.ClientError:
			fmt.Printf("there is a client error: %s \n", frame.Payload)
			return nil
		case proto.ServerError:
			fmt.Printf("server failed to respond. message: %s \n", frame.Payload)
			return nil
		default:
			fmt.Printf("unexpected response type: %s \n", frame.ResponseType)
			return nil
		}
	}
}

type ProgressRecorder struct {
	w io.Writer

	fileName   string
	total      uint64
	downloaded uint64

	reportEvery time.Duration // in Milliseconds
	lastReport  time.Time
}

func (p *ProgressRecorder) Write(b []byte) (int, error) {
	n, err := p.w.Write(b)
	p.downloaded += uint64(n)

	now := time.Now()
	if p.reportEvery <= 0 {
	} else if p.lastReport.IsZero() || now.Sub(p.lastReport) >= p.reportEvery {
		if p.total > 0 {
			fmt.Printf("downloading '%s': %.1f%% \n", p.fileName, float64(p.downloaded)*100/float64(p.total))
		}

		p.lastReport = now
	}

	return n, err
}
