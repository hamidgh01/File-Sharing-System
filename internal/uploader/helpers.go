package uploader

import (
	"bufio"
	"fmt"
	"io"

	proto "github.com/hamidgh01/File-Sharing-System/internal/protocol"
)

func sendResponse(w *bufio.Writer, h proto.Header) error {
	if err := proto.WriteHeader(w, h); err != nil {
		return fmt.Errorf("error writing CFTP Header (CmdResult=%s): %w", h.CmdResult, err)
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("error flushing writer (CmdResult=%s): %w", h.CmdResult, err)
	}

	return nil
}

func receiveRequest(r *bufio.Reader) (proto.Header, error) {
	request, err := proto.ParseHeader(r)
	switch err {
	case nil:
		return request, nil
	case io.EOF:
		return request, err
	default:
		return request, fmt.Errorf("error parsing CFTP Header: %w", err)
	}
}
