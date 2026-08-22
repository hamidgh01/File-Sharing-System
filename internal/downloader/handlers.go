package downloader

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	proto "github.com/hamidgh01/File-Sharing-System/internal/protocol"
	store "github.com/hamidgh01/File-Sharing-System/internal/state_store"
)

var describeUtils = `help, h, ?              help for available utils of Downloader Engine
connect <host:port>     connect to an upload server (e.g. connect 127.0.0.1:9000)
disconnect              disconnect from current connected upload server
ls                      list downloads with their status
  -a --all              all downloads (default)
  -p --paused           just paused (half downloaded) downloads
  -c --completed        just completed downloads
  -d --downloading      just currently downloading downloads
rm                      remove downloads from downloads list (1 required flag)
  -a --all              all downloads
  -p --paused           just paused (half downloaded) downloads
  -c --completed        just completed downloads
  -f --file <filename>  a specific file
ls-files <host:port>    ask an upload server to list its files to download
download <filename>     start downloading a file from upload server
stop/pause <filename>   stop/pause downloading a file
resume <filename>       resume downloading a paused download
clear                   clear the screen
exit, quit, q           exit from Downloader Engine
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
			"%-20s %6.1f%%  (%d/%d)  [%s]\n",
			st.FileName, percent, st.Downloaded, st.TotalSize, st.Status,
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
		var sure string
		fmt.Print("Dangerous!!! are you sure you want to delete every thing, (including currently downloading files)? [y,N] ")
		fmt.Scanln(&sure)

		if strings.ToLower(sure) == "yes" || strings.ToLower(sure) == "y" {
			err = dlEngine.stateDB.DeleteGroup()
		} else {
			fmt.Println("Skipped removing all")
		}

	case "-f", "--file":
		if len(args) < 2 {
			fmt.Println("missing filename (e.g. rm -f myfile.ext / rm --file myfile.ext)")
			return
		}
		err = dlEngine.stateDB.Delete(args[1])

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
