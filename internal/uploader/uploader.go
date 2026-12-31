package uploader

import (
	"bufio"
	"context"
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
	host                    string
	port                    int
	maxDataFramePayloadSize int
	sharedFilesDir          string

	baseCtx         context.Context
	listener        net.Listener
	connManager     *ConnectionManager
	connIdleTimeout time.Duration
	wg              sync.WaitGroup

	shutdownNotification     chan struct{}
	gracefulShutdownDeadline time.Duration
}

func NewUploadServer(host string, port int, cfg config.Config) *UploadServer {
	return &UploadServer{
		host:                     host,
		port:                     port,
		maxDataFramePayloadSize:  cfg.MaximumDataFramePayloadSizeKB << 10, // kilobyte to byte
		sharedFilesDir:           cfg.SharedFilesDir,
		baseCtx:                  context.Background(),
		connManager:              NewConnectionManager(),
		connIdleTimeout:          time.Duration(cfg.ConnectionIdleTimeoutSeconds) * time.Second,
		shutdownNotification:     make(chan struct{}),
		gracefulShutdownDeadline: time.Duration(cfg.GracefulShutdownDeadlineSeconds) * time.Second,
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

			tcpConn, ok := conn.(*net.TCPConn)
			if !ok {
				log.Panicln("accepted non-tcp connection")
			}

			log.Println("accepted connection from:", conn.RemoteAddr().String())
			s.wg.Add(1)
			go s.handleConn(tcpConn)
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
	case <-time.After(s.gracefulShutdownDeadline):
		log.Println("shutdown timeout reached, forcing exit...")
		log.Println("server shutdown!")
	}
}

func (s *UploadServer) handleConn(conn *net.TCPConn) {
	client := s.connManager.Register(conn)

	// final cleanups
	defer func() {
		s.connManager.Unregister(client.ID)
		conn.Close()
		s.wg.Done()
		log.Printf("closed connection from: '%s'\n", conn.RemoteAddr().String())
	}()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	for {
		select {
		case <-s.shutdownNotification:
			return
		default:
		}

		// ReadDeadline here, acts as idle deadline...
		// it will be removed after first successful Read()
		conn.SetReadDeadline(time.Now().Add(s.connIdleTimeout))

		// 1. read and parse CFTP request Header
		request, err := receiveRequest(reader)
		if err != nil {
			if err != io.EOF {
				log.Println("failed to receive request.", err.Error())
			}

			return
		}

		// idle mode passed -> remove deadline
		conn.SetReadDeadline(time.Time{})

		var operationErr error

		// 2. respond to received CFTP request properly
		switch request.RequestCmd {
		case proto.StartDownloadReq:
			log.Printf("[INFO] '%s' requested: start downloading '%s' \n", client.Address, request.FileName)
			operationErr = s.startUpload(writer, request.FileName)
		case proto.PauseDownloadReq:
			fmt.Println("----> handle pausing download <----")
		case proto.ResumeDownloadReq:
			fmt.Println("----> handle resuming download <----")
		case proto.ListFilesReq:
			log.Printf("[INFO] '%s' requested: list of shared files \n", client.Address)
			operationErr = s.listSharedFiles(writer)
		default:
			s.sendClientError(
				writer,
				fmt.Sprintf("requested command is not supported (RequestCmd=%s)", request.RequestCmd),
			)
		}

		if operationErr != nil {
			writer.Reset(conn)
			s.sendServerError(writer, operationErr)
		}
	}
}
