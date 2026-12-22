package protocol

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	MAGIC   string = "CFTP" // CustomFTP
	Version uint8  = 1

	maxFileNameLength int = 255
)

type RequestCommand uint8

const (
	ReqNA RequestCommand = iota // ReqNA: RequestCommand not applicable
	StartDownloadReq
	PauseDownloadReq
	ResumeDownloadReq
	ListFilesReq
)

func (c RequestCommand) String() string {
	switch c {
	case ReqNA:
		return "N/A"
	case StartDownloadReq:
		return "START_DOWNLOAD"
	case PauseDownloadReq:
		return "PAUSE_DOWNLOAD"
	case ResumeDownloadReq:
		return "RESUME_DOWNLOAD"
	case ListFilesReq:
		return "LIST_FILES"
	default:
		return "UNKNOWN"
	}
}

type ResponseType uint8

const (
	RespNA ResponseType = iota // RespNA: ResponseType not applicable
	Ready
	FilesList
	FileContent
	Done
	ServerError
	ClientError
)

func (cr ResponseType) String() string {
	switch cr {
	case RespNA:
		return "N/A"
	case Ready:
		return "READY"
	case FilesList:
		return "FILES_LIST"
	case FileContent:
		return "FILE_CONTENT"
	case Done:
		return "DONE"
	case ServerError:
		return "SERVER_ERROR"
	case ClientError:
		return "CLIENT_ERROR"
	default:
		return "UNKNOWN"
	}
}

type CFTPFrame struct {
	magic          string         // 4 bytes [0:4]   --> const = "CFTP"
	version        uint8          // 1 byte  [4]
	RequestCmd     RequestCommand // 1 byte  [5]
	ResponseType   ResponseType   // 1 byte  [6]
	fileNameLength uint8          // 1 byte  [7]
	FileSize       uint64         // 8 bytes [8:16]  --> BigEndian
	Offset         uint64         // 8 bytes [16:24] --> BigEndian
	payloadSize    uint64         // 8 bytes [24:32] --> BigEndian
	FileName       string         // x (0-255) bytes (variable length)
	Payload        []byte         // x bytes (variable length)
}

func NewCFTPFrame(
	reqCmd RequestCommand,
	respType ResponseType,
	fileSize uint64,
	offset uint64,
	fileName string,
	payload []byte,
) CFTPFrame {
	return CFTPFrame{
		magic:        MAGIC,
		version:      Version,
		RequestCmd:   reqCmd,
		ResponseType: respType,
		FileSize:     fileSize,
		Offset:       offset,
		FileName:     fileName,
		Payload:      payload,
	}
}

func WriteFrame(w io.Writer, frame CFTPFrame) error {
	var firstFixed32Bytes [32]byte = [32]byte{'C', 'F', 'T', 'P'}
	// copy(firstFixed32Bytes[0:4], MAGIC)

	var fileName []byte
	var fileNameLength uint8

	if frame.FileName != "" {
		fileName = []byte(frame.FileName)

		if len := len(fileName); len > maxFileNameLength {
			return fmt.Errorf("file name length is too large: %d bytes (max: 255))", fileNameLength)
		} else {
			fileNameLength = uint8(len)
		}
	}

	var payloadSize uint64
	if frame.Payload != nil {
		payloadSize = uint64(len(frame.Payload))
	}

	firstFixed32Bytes[4] = Version
	firstFixed32Bytes[5] = byte(frame.RequestCmd)
	firstFixed32Bytes[6] = byte(frame.ResponseType)
	firstFixed32Bytes[7] = byte(fileNameLength)
	binary.BigEndian.PutUint64(firstFixed32Bytes[8:16], frame.FileSize)
	binary.BigEndian.PutUint64(firstFixed32Bytes[16:24], frame.Offset)
	binary.BigEndian.PutUint64(firstFixed32Bytes[24:32], payloadSize)

	if _, err := w.Write(firstFixed32Bytes[:]); err != nil {
		return err
	}

	if fileNameLength != 0 {
		if _, err := w.Write(fileName); err != nil {
			return err
		}
	}

	if frame.Payload == nil {
		return nil
	}

	_, err := w.Write(frame.Payload)
	return err
}

func ParseFrame(r io.Reader) (CFTPFrame, error) {
	var firstFixed32Bytes [32]byte
	if _, err := io.ReadFull(r, firstFixed32Bytes[:]); err != nil {
		return CFTPFrame{}, err
	}

	if string(firstFixed32Bytes[0:4]) != MAGIC {
		return CFTPFrame{}, errors.New("invalid protocol magic")
	}

	if firstFixed32Bytes[4] != Version {
		return CFTPFrame{}, fmt.Errorf("unsupported protocol version %d", firstFixed32Bytes[4])
	}

	fileNameLength := int(firstFixed32Bytes[7])
	if fileNameLength > maxFileNameLength {
		return CFTPFrame{}, fmt.Errorf("file name length is too large: %d bytes (max: 255))", fileNameLength)

	}

	fileName := make([]byte, fileNameLength)
	if _, err := io.ReadFull(r, fileName); err != nil {
		return CFTPFrame{}, err
	}

	payloadSize := binary.BigEndian.Uint64(firstFixed32Bytes[24:32])
	payload := make([]byte, payloadSize)
	if _, err := io.ReadFull(r, payload); err != nil {
		return CFTPFrame{}, err
	}

	return CFTPFrame{
		magic:          MAGIC,
		version:        Version,
		RequestCmd:     RequestCommand(firstFixed32Bytes[5]),
		ResponseType:   ResponseType(firstFixed32Bytes[6]),
		fileNameLength: uint8(fileNameLength),
		FileSize:       binary.BigEndian.Uint64(firstFixed32Bytes[8:16]),
		Offset:         binary.BigEndian.Uint64(firstFixed32Bytes[16:24]),
		payloadSize:    payloadSize,
		FileName:       string(fileName),
		Payload:        payload,
	}, nil
}
