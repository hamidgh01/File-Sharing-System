package uploader

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	proto "github.com/hamidgh01/File-Sharing-System/internal/protocol"
)

var (
	ErrSendingListOfSharedFiles  = errors.New("failed to send the list of accessible files")
	ErrTransferringRequestedFile = errors.New("can't transfer requested file")
	ErrSendingDoneResponse       = errors.New("failed to send 'Done' response")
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

func (s *UploadServer) startUpload(w *bufio.Writer, fileName string) error {
	fileName, err := safeName(fileName)
	if err != nil {
		s.sendClientError(w, err.Error())
		return nil
	}

	// 1. fetch and validate needed info
	path := filepath.Join(s.sharedFilesDir, fileName)
	info, err := os.Stat(path)
	if err != nil {
		if strings.Contains(err.Error(), "no such file") {
			s.sendClientError(w, fmt.Sprintf("'%s' is not found", fileName))
			return nil
		}

		log.Println("[ERROR] failed to get path info:", err.Error())
		return ErrTransferringRequestedFile
	}

	if !info.Mode().IsRegular() {
		s.sendClientError(w, fmt.Sprintf("'%s' is not a regular file", fileName))
		return nil
	}

	// 2. send frame(Ready, fileSize, fileName)
	fileSize := info.Size()
	err = sendResponse(w, proto.NewCFTPFrame(proto.ReqNA, proto.Ready, uint64(fileSize), 0, fileName, nil))
	if err != nil {
		log.Println("[ERROR] failed to send response.", err.Error())
		return ErrTransferringRequestedFile
	}

	// 3) open file and transfer file bytes
	file, err := os.Open(path)
	if err != nil {
		log.Println("[ERROR] failed to open file:", err.Error())
		return ErrTransferringRequestedFile
	}
	defer file.Close()

	ctx, cancel := context.WithCancel(s.baseCtx)
	done := make(chan error, 1)
	go func() {
		err := sendFileAsDataFrames(ctx, w, file, fileName, uint64(fileSize), 1, s.maxDataFramePayloadSize)
		done <- err
	}()

	select {
	case <-s.shutdownNotification:
		cancel()
		log.Printf("cancelled transferring '%s' (following Shutdown-Notification)\n", fileName)
		return nil
	case err := <-done:
		cancel()
		if err != nil {
			log.Println("[ERROR] failed to transfer file content:", err.Error())
			return ErrTransferringRequestedFile
		}
	}

	err = sendResponse(w, proto.NewCFTPFrame(proto.ReqNA, proto.Done, 0, 0, "", nil))
	if err != nil {
		log.Println("[ERROR] failed to send response.", err.Error())
		return ErrSendingDoneResponse
	}

	log.Println("[INFO] uploading file finished successfully")
	return nil
}

// --------------------------------------------

func safeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		return "", fmt.Errorf("invalid filename: '%s'", name)
	}

	return name, nil
}

func sendFileAsDataFrames(
	ctx context.Context, w *bufio.Writer, file *os.File, fileName string, totalSize, offset uint64, bufSize int,
) error {
	buf := make([]byte, bufSize)

	bufSizeInUint64 := uint64(bufSize)
	remaining := totalSize - (offset - 1)

	for remaining > 0 {
		select {
		case <-ctx.Done():
			// ToDo: sendResponse(ForcePause)
			return nil
		default:
		}

		if remaining < bufSizeInUint64 {
			buf = buf[:remaining]
		}

		n, err := io.ReadFull(file, buf)
		if err != nil {
			return err
		}

		err = sendResponse(w, proto.NewCFTPFrame(proto.ReqNA, proto.FileContent, totalSize, offset, fileName, buf))
		if err != nil {
			return err
		}

		remaining -= uint64(n)
		offset += uint64(n)
	}

	return nil
}
