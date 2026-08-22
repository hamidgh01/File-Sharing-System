package downloader

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/hamidgh01/File-Sharing-System/config"
	store "github.com/hamidgh01/File-Sharing-System/internal/state_store"
)

type DownloaderEngine struct {
	downloadDir string
	stateDB     *store.StateStore

	mu sync.Mutex
}

func NewDownloaderEngine(cfg config.Config, stateStore *store.StateStore) *DownloaderEngine {
	return &DownloaderEngine{downloadDir: cfg.DownloadDir, stateDB: stateStore}
}

func (dlEngine *DownloaderEngine) Lunch() {
	if err := os.MkdirAll(dlEngine.downloadDir, 0755); err != nil {
		log.Fatalf("mkdir failed: %s", err.Error())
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

		case "download", "resume":
			fmt.Println("handle (start/resume) downloading files")

		case "stop", "pause":
			fmt.Println("handle stopping/pausing downloads")

		case "quit", "exit", "q":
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
