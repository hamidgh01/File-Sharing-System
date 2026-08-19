package uploader

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/hamidgh01/File-Sharing-System/config"
	proto "github.com/hamidgh01/File-Sharing-System/internal/protocol"
)

type UploadServer struct {
	host            string
	port            int
	transferBufSize int // per packet
	sharedFilesDir  string

	listener net.Listener
	wg       sync.WaitGroup

	// it is used to close `listener` when shutdown signal received
	shutdownNotification chan struct{}
}

func NewUploadServer(host string, port int, cfg config.Config) *UploadServer {
	return &UploadServer{
		host:                 host,
		port:                 port,
		transferBufSize:      cfg.TransferBufSizeKB << 10, // kilobyte to byte
		sharedFilesDir:       cfg.SharedFilesDir,
		shutdownNotification: make(chan struct{}),
	}
}

func (s *UploadServer) ListenAndServe() {
	if err := os.MkdirAll(s.sharedFilesDir, 0755); err != nil {
		log.Fatalf("mkdir failed: %s", err.Error())
	}

	addr := fmt.Sprintf("%s:%d", s.host, s.port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listener failed to start: %s", err.Error())
	}

	s.listener = ln
	ln = nil
	log.Printf("upload server listening on: %s", addr)

	// connection accept loop
	go func() {
		for {
			select {
			case <-s.shutdownNotification:
				return
			default:
			}

			conn, err := s.listener.Accept()
			if err != nil {
				if strings.Contains(err.Error(), "use of closed network connection") {
					return
				}

				log.Println("[Error]", err.Error())
				continue
			}

			log.Println("accepted connection from:", conn.RemoteAddr().String())
			s.wg.Add(1)
			go s.handleConn(conn)
		}
	}()

	// Wait for shutdown signal
	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGINT, syscall.SIGTERM)

	<-shutdownSignal
	log.Println("shutdown signal received")

	s.shutdown()
}

func (s *UploadServer) shutdown() {

	// it causes the listener stops accepting new connections
	close(s.shutdownNotification)
	_ = s.listener.Close()

	// send force pause download and close connection signal for inflight connections.
	// to do this, I should a list or queue to keep live connections and ...

	// Wait for all connections to close
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Println("all connections closed")
		log.Println("server shutdown gracefully!")
	case <-time.After(10 * time.Second):
		log.Println("shutdown timeout reached, forcing exit...")
		log.Println("server shutdown!")
	}
}

func (s *UploadServer) handleConn(conn net.Conn) {

	defer func() {
		conn.Close()
		s.wg.Done()
		log.Printf("closed connection from: '%s'\n", conn.RemoteAddr().String())
	}()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	for {
		// 1. read and parse CFTP request Header
		requestH, err := proto.Recv(reader)
		if err != nil {
			if err == io.EOF {
				return
			}

			log.Println("failed to receive/parse CFTP Header:", err.Error())
			return
		}

		var operationErr error

		// 2. respond to received CFTP request properly
		switch requestH.Cmd {
		case proto.CmdStartDL:
			fmt.Println("----> handle starting download <----")
		case proto.CmdPauseDL:
			fmt.Println("----> handle pausing download <----")
		case proto.CmdResumeDL:
			fmt.Println("----> handle resuming download <----")
		case proto.CmdListFiles:
			operationErr = s.listSharedFiles(writer)
		default:
			fmt.Println("----> send: cmd not supported <----")
		}

		if operationErr != nil {
			writer.Reset(conn)
			if err := s.sendFailureReport(writer, operationErr); err != nil {
				log.Println(
					"[CRITICAL] force close all connections and shutdown upload server due to fundamental system error:",
					err.Error(),
				)

				syscall.Kill(os.Getegid(), syscall.SIGTERM)
				return
			}

		}
	}
}
