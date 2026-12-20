package uploader

import (
	"bufio"
	"fmt"
	"io"

	proto "github.com/hamidgh01/File-Sharing-System/internal/protocol"
)

func sendResponse(w *bufio.Writer, frame proto.CFTPFrame) error {
	if err := proto.WriteFrame(w, frame); err != nil {
		return fmt.Errorf("error writing CFTP frame (ResponseType=%s): %w", frame.ResponseType, err)
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("error flushing frame (ResponseType=%s): %w", frame.ResponseType, err)
	}

	return nil
}

func receiveRequest(r *bufio.Reader) (proto.CFTPFrame, error) {
	request, err := proto.ParseFrame(r)
	switch err {
	case nil:
		return request, nil
	case io.EOF:
		return request, err
	default:
		return request, fmt.Errorf("error parsing CFTP frame: %w", err)
	}
}
