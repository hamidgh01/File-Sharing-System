package protocol

import (
	"bytes"
	"encoding/gob"
	"fmt"
)

// ToDo:
// define a `FileEntryManager` struct including
// 	- an encoder of type `gob.Encoder` and a decoder (`gob.decoder`)
// 	- a **reuseable** Buffer for byte operations

type FileEntry struct {
	Name string
	Size int64
}

func EncodeFileEntries(entries []FileEntry) ([]byte, error) {
	var buf bytes.Buffer
	encoder := gob.NewEncoder(&buf)

	if err := encoder.Encode(entries); err != nil {
		return nil, fmt.Errorf("failed to encode files entries: %w", err)
	}

	return buf.Bytes(), nil
}

func DecodeToFileEntries(payload []byte) ([]FileEntry, error) {
	var entries []FileEntry

	decoder := gob.NewDecoder(bytes.NewBuffer(payload))
	if err := decoder.Decode(&entries); err != nil {
		return nil, fmt.Errorf("failed to decode payload into files entries: %w", err)
	}

	return entries, nil
}
