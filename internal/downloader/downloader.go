package downloader

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hamidgh01/File-Sharing-System/config"
	store "github.com/hamidgh01/File-Sharing-System/internal/state_store"
)

type cancelChannel chan struct{}

type DownloaderEngine struct {
	downloadDir string
	stateDB     *store.StateStore

	mu               sync.Mutex
	runningDownloads map[int64]cancelChannel
	baseCtx          context.Context

	reportDLProgressEvery time.Duration
}

func NewDownloaderEngine(cfg config.Config, stateStore *store.StateStore) *DownloaderEngine {
	return &DownloaderEngine{
		downloadDir:           cfg.DownloadDir,
		stateDB:               stateStore,
		runningDownloads:      make(map[int64]cancelChannel),
		baseCtx:               context.Background(),
		reportDLProgressEvery: time.Duration(cfg.ReportDownloadProgressEveryMS) * time.Millisecond,
	}
}

func (dlEngine *DownloaderEngine) Lunch() {
	if err := os.MkdirAll(dlEngine.downloadDir, 0755); err != nil {
		fmt.Println("mkdir failed:", err.Error())
		os.Exit(1)
	}

	fmt.Println("Downloader-Engine.\ntype 'help' for commands")
	input := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")

		if !input.Scan() {
			break
		}

		parts := strings.SplitN(input.Text(), " ", 3)
		if parts[0] == "" {
			continue
		}

		switch strings.ToLower(parts[0]) {

		case "clear":
			dlEngine.clear()

		case "help", "h", "?":
			dlEngine.help()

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
			if len(parts) != 2 {
				fmt.Println("usage: ls-files <host:port> (e.g. ls-files 127.0.0.1:9000)")
				continue
			}
			dlEngine.listAccessibleRemoteFiles(parts[1])

		case "download":
			if len(parts) < 3 {
				fmt.Println("usage: download <host:port> <filename> (e.g. download 127.0.0.1:9000 my_video.mp4)")
				continue
			}
			dlEngine.startDownload(parts[1], parts[2])

		case "resume":
			if len(parts) != 2 {
				fmt.Println("usage: resume <id> (e.g. resume 1236)")
				continue
			}
			dlEngine.resumeDownload(parts[1])

		case "stop", "pause":
			if len(parts) != 2 {
				fmt.Println("usage: pause/stop <id> (e.g. pause 631 / stop 7825)")
				continue
			}
			dlEngine.stopDownload(parts[1])

		case "quit", "exit", "q":
			fmt.Println("exited from Downloader Engine")
			return

		default:
			fmt.Printf("unknown command: '%s'. type 'help' for commands\n", parts[0])
		}
	}

	if err := input.Err(); err != nil {
		fmt.Println("scanner error:", err.Error())
	}
}
