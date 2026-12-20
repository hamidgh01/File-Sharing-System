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

	var files []proto.FileEntry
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

		files = append(files, proto.FileEntry{Name: e.Name(), Size: info.Size()})
	}

	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	payload, err := proto.EncodeFileEntries(files)
	if err != nil {
		log.Println("[ERROR]", err.Error())
		return ErrSendingListOfSharedFiles
	}

	response := proto.NewCFTPFrame(proto.ReqNA, proto.FilesList, 0, 0, "", payload)
	if err := sendResponse(w, response); err != nil {
		log.Println("[ERROR] failed to send response.", err.Error())
		return ErrSendingListOfSharedFiles
	}

	log.Println("[INFO] list of shared file sent successfully")
	return nil
}
