package uploader

import (
	"bufio"
	"errors"
	"log"
	"os"
	"sort"
	"strings"

	proto "github.com/hamidgh01/File-Sharing-System/internal/protocol"
)

var (
	ErrSendingListOfSharedFiles = errors.New("failed to send the list of accessible files")
)

func (s *UploadServer) listSharedFiles(w *bufio.Writer) error {
	entries, err := os.ReadDir(s.sharedFilesDir)
	if err != nil {
		log.Println("[ERROR] failed to read `sharedFilesDir`:", err.Error())
		return ErrSendingListOfSharedFiles
	}

	type item struct {
		name string
		size int64
	}

	var files []item
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}

		info, err := e.Info()
		if err != nil {
			continue
		}

		if !info.Mode().IsRegular() {
			continue
		}

		files = append(files, item{e.Name(), info.Size()})
	}

	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	for _, f := range files {
		if err := proto.Send(w, proto.NewCFTPHeader(proto.CmdNA, proto.File, 0, uint64(f.size), f.name, "")); err != nil {
			log.Println("[ERROR] failed to send CFTP Header (CmdResult=CmdFile):", err.Error())
			return ErrSendingListOfSharedFiles
		}
	}

	if err := proto.Send(w, proto.NewCFTPHeader(proto.CmdNA, proto.Done, 0, 0, "", "")); err != nil {
		log.Println("[ERROR] failed to send CFTP Header (CmdResult=CmdDone):", err.Error())
		return ErrSendingListOfSharedFiles
	}

	if err := w.Flush(); err != nil {
		log.Println("[ERROR] failed to flush writer (for listing shared files):", err.Error())
		return ErrSendingListOfSharedFiles
	}

	log.Println("[INFO] list of shared file sent successfully")
	return nil
}
