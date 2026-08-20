package uploader

import (
	"bufio"
	"log"
	"os"
	"syscall"

	proto "github.com/hamidgh01/File-Sharing-System/internal/protocol"
)

func (s *UploadServer) sendClientError(w *bufio.Writer, msg string) {
	sendErrorReport(w, proto.ClientError, msg)
}

func (s *UploadServer) sendServerError(w *bufio.Writer, err error) {
	sendErrorReport(w, proto.ServerError, err.Error())
}

func sendErrorReport(w *bufio.Writer, cmdRes proto.CommandResult, msg string) {
	err := proto.Send(w, proto.NewCFTPHeader(proto.CmdNA, cmdRes, 0, 0, "", msg))
	if err != nil {
		forceCloseAllConnectionsAndShutdown(err)
		return
	}

	err = w.Flush()
	if err != nil {
		forceCloseAllConnectionsAndShutdown(err)
		return
	}

	switch cmdRes {
	case proto.ClientError:
		log.Println("[INFO] client error sent successfully")
	case proto.ServerError:
		log.Println("[INFO] server error sent successfully")
	}
}

func forceCloseAllConnectionsAndShutdown(err error) {
	log.Println(
		"[CRITICAL] force close all connections and shutdown upload server due to fundamental system error:",
		err.Error(),
	)

	syscall.Kill(os.Getpid(), syscall.SIGTERM)
}
