package downloader

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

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
			"%-8d %-30s %-22s %6.1f%%  (%s / %s)  [%s]\n",
			st.ID,
			st.FileName,
			st.HostAddr,
			percent,
			humanReadable(st.Downloaded),
			humanReadable(st.TotalSize),
			st.Status,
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

		id, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			fmt.Printf("'%s' can't be an id. please enter a valid integer as id\n", args[1])
			return
		}
		err = dlEngine.stateDB.Delete(id)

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

func (dlEngine *DownloaderEngine) listAccessibleRemoteFiles(addr string) {
	tcpConn, err := connect(addr)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer disconnect(tcpConn)

	tcpConn.SetDeadline(time.Now().Add(10 * time.Second)) // ToDo: needs `--wait-for` flag
	// ToDo: also implement retry mechanism (needs `--max-retries` flag)

	request := proto.NewCFTPFrame(proto.ListFilesReq, proto.RespNA, 0, 0, "", nil)
	response, err := sendRequestAndGetResponse(tcpConn, request)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	switch response.ResponseType {
	case proto.FilesList:
	case proto.ClientError:
		fmt.Printf("there is a client error: %s \n", response.Payload)
		return
	case proto.ServerError:
		fmt.Printf("server failed to respond. message: %s \n", response.Payload)
		return
	default:
		fmt.Printf("unexpected response type: %s \n", response.ResponseType)
		return
	}

	files, err := proto.DecodeToFileEntries(response.Payload)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	for _, file := range files {
		fmt.Printf("%-50s %s\n", file.Name, humanReadable(file.Size))
	}
}

func (dlEngine *DownloaderEngine) startDownload(hostAddr, fileName string) {
	stateExist, downloadState, err := dlEngine.stateDB.GetIfExist(fileName, hostAddr)
	if err != nil {
		fmt.Println("database error:", err.Error())
		return
	}

	if stateExist {
		switch downloadState.Status {
		case store.StatusCompleted:
			if sure := askForSure(fmt.Sprintf(
				"'%s' from '%s' is completely downloaded before. do you want to download same file again? [y,N] ",
				fileName, hostAddr,
			)); !sure {
				return
			}
		case store.StatusDownloading:
			fmt.Printf(
				"'%s' from '%s' is downloading now.\nGuide: enter 'ls -d' to see downloading files\n",
				fileName, hostAddr,
			)
			return
		case store.StatusPaused:
			fmt.Printf(
				"part of '%s' from '%s' has already been downloaded (and it is paused now).\n",
				fileName, hostAddr,
			)
			fmt.Println("Guide: enter 'ls -p' to see paused downloads")
			fmt.Printf("Guide: enter 'resume %d' to resume downloading the file\n", downloadState.ID)
			return
		}
	}

	tcpConn, err := connect(hostAddr)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer disconnect(tcpConn)

	DownloadRequest := proto.NewCFTPFrame(proto.StartDownloadReq, proto.RespNA, 0, 0, fileName, nil)
	response, err := sendRequestAndGetResponse(tcpConn, DownloadRequest)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	switch response.ResponseType {
	case proto.Ready:
	case proto.ClientError:
		fmt.Printf("there is a client error: %s \n", response.Payload)
		return
	case proto.ServerError:
		fmt.Printf("server failed to respond. message: %s \n", response.Payload)
		return
	default:
		fmt.Printf("unexpected response type: %s \n", response.ResponseType)
		return
	}

	safeFileName := response.FileName
	totalFileSize := response.FileSize

	partName := filepath.Join(dlEngine.downloadDir, safeFileName+".part")
	finalName := filepath.Join(dlEngine.downloadDir, safeFileName)

	filePart, err := os.OpenFile(partName, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("error opening file (path: '%s'): %s \n", partName, err.Error())
		return
	}
	defer filePart.Close()

	stateID, err := dlEngine.stateDB.Upsert(store.DownloadState{
		FileName:   safeFileName,
		HostAddr:   hostAddr,
		TotalSize:  totalFileSize,
		Downloaded: 0,
		Status:     store.StatusDownloading,
	})
	if err != nil {
		fmt.Printf("failed to start downloading '%s'.\ndb error: %s \n", safeFileName, err.Error())
		return
	}

	recorder := &ProgressRecorder{
		w:           filePart,
		fileName:    safeFileName,
		total:       totalFileSize,
		downloaded:  0,
		reportEvery: dlEngine.reportDLProgressEvery,
	}
	ctx, cancel := context.WithCancel(dlEngine.baseCtx)
	done := make(chan error, 1)
	go func() {
		err := receiveDataFrames(ctx, tcpConn, recorder)
		done <- err
	}()

	cancelChan := make(cancelChannel)
	dlEngine.mu.Lock()
	dlEngine.runningDownloads[stateID] = cancelChan
	dlEngine.mu.Unlock()

	syncFileAndPersistState := func(downloaded uint64) {
		filePart.Sync()
		dlEngine.stateDB.Upsert(store.DownloadState{
			FileName:   safeFileName,
			HostAddr:   hostAddr,
			TotalSize:  totalFileSize,
			Downloaded: downloaded,
			Status:     store.StatusPaused,
		})

		fmt.Printf(
			"paused downloading '%s'\ntotal size: %s / downloaded: %s\n",
			safeFileName, humanReadable(totalFileSize), humanReadable(downloaded),
		)
	}

	select {
	case err := <-done:
		cancel()
		tcpConn.Close()
		if err != nil {
			fmt.Printf("error downloading file: %s \n", err.Error())
			syncFileAndPersistState(recorder.downloaded)
			return
		}

	case <-cancelChan:
		cancel()
		tcpConn.Close()
		syncFileAndPersistState(recorder.downloaded)
		return
	}

	filePart.Sync()
	downloadedInfo, _ := filePart.Stat()

	if downloadedInfo.Size() != int64(totalFileSize) {
		fmt.Println("⚠️⚠️⚠️ there's a BUG in the downloader-engine.")
		fmt.Printf("downloading process of '%s' is completed with 'nil' error! but there are some inconsistencies:\n", partName)
		fmt.Println("   total size          : ", totalFileSize)
		fmt.Println("   recorder.downloaded : ", recorder.downloaded)
		fmt.Println("   FileInfo.Size()     : ", downloadedInfo.Size())

		fmt.Println("\ndownload status will be set to paused, with current file size.")
		syncFileAndPersistState(uint64(downloadedInfo.Size()))
		return
	}

	os.Rename(partName, finalName)
	fmt.Printf("download completed: '%s' (%s) \n", finalName, humanReadable(totalFileSize))
	dlEngine.stateDB.Upsert(store.DownloadState{
		FileName:   safeFileName,
		HostAddr:   hostAddr,
		TotalSize:  totalFileSize,
		Downloaded: uint64(downloadedInfo.Size()),
		Status:     store.StatusCompleted,
	})
	// ToDo: dlEngine.stateDB.update using stateID (make status completed)
}

func (dlEngine *DownloaderEngine) resumeDownload(id string) {
	// to implement
}

func (dlEngine *DownloaderEngine) stopDownload(id string) {
	// to implement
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

type number interface {
	int | uint | int32 | uint32 | int64 | uint64
}

const (
	KB = 1 << 10
	MB = 1 << 20
	GB = 1 << 30
)

func humanReadable[N number](fileSize N) string {
	switch {
	case fileSize <= KB:
		return fmt.Sprintf("%d Bytes", fileSize)
	case fileSize <= MB:
		return fmt.Sprintf("%.2f KB", float64(fileSize)/(1<<10))
	case fileSize <= GB:
		return fmt.Sprintf("%.2f MB", float64(fileSize)/(1<<20))
	default: // fileSize >= GB
		return fmt.Sprintf("%.2f GB", float64(fileSize)/(1<<30))
	}
}
