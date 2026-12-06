package downloader

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	proto "github.com/hamidgh01/File-Sharing-System/internal/protocol"
	store "github.com/hamidgh01/File-Sharing-System/internal/state_store"
)

var describeUtils = `Manage Downloader Engine:
  help, h, ?          help for available utils of Downloader Engine
  clear               clear the screen
  exit, quit, q       exit from Downloader Engine

Manage Downloads:
  ls                  list downloads with their status
    -a --all  (all downloads) (default)
    -p --paused  (just paused downloads)
    -c --completed  (just completed downloads)
    -d --downloading  (just currently downloading downloads)
  rm                  remove downloads from downloads list (1 required flag)
    -a --all  (all downloads)
    -p --paused  (just paused downloads)
    -c --completed  (just completed downloads)
    --id <id>  (a specific file (by id))

Remote Commands:
  ls-files <host:port>              ask an upload server to list its files to download
  download <host:port> <filename>   start downloading a file from upload server
  stop/pause <id>                   stop/pause downloading a file
  resume <id>                       resume downloading a paused download
`

func (dlEngine *DownloaderEngine) help() {
	fmt.Println(describeUtils)
}

func (dlEngine *DownloaderEngine) clear() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}

	cmd.Stdout = os.Stdout
	_ = cmd.Run()
}

func (dlEngine *DownloaderEngine) listDownloads(flag string) {
	var dlStates []store.DownloadState
	var err error

	switch flag {
	case "-p", "--paused":
		dlStates, err = dlEngine.stateDB.GetList(store.StatusPaused)
	case "-c", "--completed":
		dlStates, err = dlEngine.stateDB.GetList(store.StatusCompleted)
	case "-d", "--downloading":
		dlStates, err = dlEngine.stateDB.GetList(store.StatusDownloading)
	default: // "" , "-a" , "--all" , "other wrong inputs"
		dlStates, err = dlEngine.stateDB.GetList()
	}

	if err != nil {
		fmt.Println("error:", err)
		return
	}

	for _, st := range dlStates {
		percent := 0.0
		if st.TotalSize > 0 {
			percent = float64(st.Downloaded) * 100 / float64(st.TotalSize)
		}
		fmt.Printf(
			"%-8d %-30s %-22s %6.1f%%  (%d/%d)  [%s]\n",
			st.ID, st.FileName, st.HostAddr, percent, st.Downloaded, st.TotalSize, st.Status,
		)
	}
}

func (dlEngine *DownloaderEngine) removeDownloads(args []string) {
	var err error

	switch args[0] {

	case "-p", "--paused":
		err = dlEngine.stateDB.DeleteGroup(store.StatusPaused)

	case "-c", "--completed":
		err = dlEngine.stateDB.DeleteGroup(store.StatusCompleted)

	case "-a", "--all":
		if sure := askForSure(
			"Dangerous!!! are you sure you want to delete every thing, (including currently downloading files)? [y,N] ",
		); !sure {
			fmt.Println("Skipped removing all")
			return
		}
		err = dlEngine.stateDB.DeleteGroup()

	case "--id":
		if len(args) < 2 {
			fmt.Println("missing id. usage: rm --id <id> (e.g. rm --id 123)")
			return
		}

		var idInt int
		idInt, err = strconv.Atoi(args[1])
		if err != nil {
			fmt.Printf("'%s' can't be an id. please enter a valid integer as id\n", args[1])
			return
		}
		err = dlEngine.stateDB.Delete(idInt)

	default:
		fmt.Printf("wrong usage. invalid flag for rm: %s \ntype 'help' for more details\n", args[0])
		return
	}

	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("Done")
	}
}

type RemoteFile struct {
	Name string
	Size int64
}

func (dlEngine *DownloaderEngine) listAccessibleRemoteFiles(addr string) {
	reader, writer, conn, err := connect(addr)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer disconnect(conn)

	reqH := proto.NewCFTPHeader(proto.CmdListFiles, proto.ResNA, 0, 0, "", "")
	if err := proto.Send(writer, reqH); err != nil {
		fmt.Printf("error sending CFTP Header: %s \n", err.Error())
		return
	}

	if err := writer.Flush(); err != nil {
		fmt.Printf("error flushing writer: %s \n", err.Error())
		return
	}

	var output []RemoteFile
	for {
		respH, err := proto.Recv(reader)
		if err != nil {
			fmt.Printf("error receiving CFTP Header: %s \n", err.Error())
			return
		}

		switch respH.CmdResult {
		case proto.File:
			output = append(output, RemoteFile{Name: respH.FileName, Size: int64(respH.Size)})
			continue
		case proto.ClientError:
			fmt.Printf("there is a client error: %s \n", respH.Message)
			return
		case proto.ServerError:
			fmt.Printf("server failed to respond. message: %s \n", respH.Message)
			return
		case proto.Done:
		default:
			fmt.Printf("unexpected response cmdResult=%d \n", respH.CmdResult)
			return
		}

		break
	}

	for _, file := range output {
		fmt.Printf("%-40s %d bytes\n", file.Name, file.Size)
	}
}

// --------------------------------------------

func askForSure(question string) bool {
	fmt.Print(question)

	var sure string
	fmt.Scanln(&sure)

	if strings.ToLower(sure) == "yes" || strings.ToLower(sure) == "y" {
		return true
	}

	return false
}
