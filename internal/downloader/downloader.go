package downloader

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"

	"github.com/hamidgh01/File-Sharing-System/config"
	store "github.com/hamidgh01/File-Sharing-System/internal/state_store"
)

type DownloaderEngine struct {
	downloadDir string
	stateDB     *store.StateStore

	mu     sync.Mutex
	conn   net.Conn
	reader *bufio.Reader
	writer *bufio.Writer
}

func NewDownloaderEngine(cfg config.Config, stateStore *store.StateStore) *DownloaderEngine {
	return &DownloaderEngine{downloadDir: cfg.DownloadDir, stateDB: stateStore}
}

func (dlEngine *DownloaderEngine) Lunch() {
	fmt.Println("Downloader-Engine.\ntype 'help' for commands")
	input := bufio.NewScanner(os.Stdin)

	for {
		if dlEngine.connected() {
			fmt.Printf("%s> ", dlEngine.conn.RemoteAddr().String())
		} else {
			fmt.Print("> ")
		}

		if !input.Scan() {
			break
		}

		parts := strings.SplitN(input.Text(), " ", 3)
		if parts[0] == "" {
			continue
		}

		switch strings.ToLower(parts[0]) {

		case "help", "h", "?":
			dlEngine.help()

		case "connect":
			if len(parts) != 2 {
				fmt.Println("usage: connect <host:port> (e.g. connect 127.0.0.1:9000)")
				continue
			}
			dlEngine.connect(parts[1])

		case "disconnect":
			dlEngine.disconnect()

		case "ls":
			if len(parts) == 1 {
				dlEngine.listDownloads("")
			} else {
				dlEngine.listDownloads(parts[1])
			}

		case "rm":
			if len(parts) < 2 {
				fmt.Println("1 flag is required. type 'help' for more details")
				continue
			}
			dlEngine.removeDownloads(parts[1:])

		case "ls-files":
			err := dlEngine.listAccessibleRemoteFiles()
			if err != nil {
				fmt.Println(err.Error())
			}

		case "download", "resume":
			fmt.Println("handle (start/resume) downloading files")

		case "stop", "pause":
			fmt.Println("handle stopping/pausing downloads")

		case "quit", "exit", "q":
			if dlEngine.connected() {
				dlEngine.disconnect()
			}

			log.Println("exited from Downloader Engine")
			return

		default:
			fmt.Printf("unknown command: '%s'. type 'help' for commands\n", parts[0])
		}
	}

	if err := input.Err(); err != nil {
		log.Println("scanner error:", err.Error())
	}
}

func (dlEngine *DownloaderEngine) connect(addr string) {
	if dlEngine.connected() {
		fmt.Println("Error: already connected to", dlEngine.conn.RemoteAddr().String())
		return
	}

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Println("Error: failed to connect. reason:", err)
		return
	}

	dlEngine.conn = conn
	dlEngine.reader = bufio.NewReader(conn)
	dlEngine.writer = bufio.NewWriter(conn)

	fmt.Println("connected to", addr)
}

func (dlEngine *DownloaderEngine) disconnect() {
	if dlEngine.connected() {
		dlEngine.conn.Close()
		fmt.Println("disconnected from", dlEngine.conn.RemoteAddr().String())
	} else {
		fmt.Println("already disconnected")
	}

	dlEngine.conn, dlEngine.reader, dlEngine.writer = nil, nil, nil
}

func (dlEngine *DownloaderEngine) connected() bool {
	dlEngine.mu.Lock()
	defer dlEngine.mu.Unlock()

	return dlEngine.conn != nil
}
