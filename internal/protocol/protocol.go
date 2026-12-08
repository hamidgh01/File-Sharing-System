package protocol

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	MAGIC   = "CFTP" // CustomFTP
	Version = 1
)

type Command uint8

const (
	CmdNA Command = iota // command not applicable -> for response
	CmdStartDL
	CmdPauseDL
	CmdResumeDL
	CmdListFiles
)

func (c Command) String() string {
	switch c {
	case CmdNA:
		return "N/A"
	case CmdStartDL:
		return "START_DOWNLOAD"
	case CmdPauseDL:
		return "PAUSE_DOWNLOAD"
	case CmdResumeDL:
		return "RESUME_DOWNLOAD"
	case CmdListFiles:
		return "LIST_FILES"
	default:
		return "UNKNOWN"
	}
}

type CommandResult uint8

const (
	ResNA CommandResult = iota // command result not applicable -> for request
	Ready
	File
	Done
	ServerError
	ClientError
)

func (cr CommandResult) String() string {
	switch cr {
	case ResNA:
		return "N/A"
	case Ready:
		return "READY"
	case File:
		return "FILE"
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

type Header struct {
	magic          string        // 4 byte [0:4]   --> const = "CFTP"
	version        uint8         // 1 byte [4]
	Cmd            Command       // 1 byte [5]
	CmdResult      CommandResult // 1 byte [6]
	Offset         uint64        // 8 byte [7:15]  --> BigEndian
	Size           uint64        // 8 byte [15:23] --> BigEndian
	fileNameLength uint8         // 1 byte [23]
	messageLength  uint8         // 1 byte [24]
	FileName       string        // N byte [25:25+N]
	Message        string        // M byte [25+N:25+N+M]
}

func NewHeader(
	cmd Command, cmdResult CommandResult, offset, size uint64, fileName, message string,
) Header {
	return Header{
		magic:          MAGIC,
		version:        Version,
		Cmd:            cmd,
		CmdResult:      cmdResult,
		Offset:         offset,
		Size:           size,
		fileNameLength: uint8(len(fileName)),
		messageLength:  uint8(len(message)),
		FileName:       fileName,
		Message:        message,
	}
}

var (
	maxFileNameLength int = 255
	maxMessageLength  int = 255
)

func WriteHeader(w io.Writer, h Header) error {
	fileName := []byte(h.FileName)
	fileNameLen := len(fileName)
	message := []byte(h.Message)
	messageLen := len(message)

	if fileNameLen > maxFileNameLength || messageLen > maxMessageLength {
		return errors.New("protocol field too large")
	}

	var firstFixed25Bytes [25]byte

	copy(firstFixed25Bytes[0:4], MAGIC)
	firstFixed25Bytes[4] = Version
	firstFixed25Bytes[5] = byte(h.Cmd)
	firstFixed25Bytes[6] = byte(h.CmdResult)
	binary.BigEndian.PutUint64(firstFixed25Bytes[7:15], h.Offset)
	binary.BigEndian.PutUint64(firstFixed25Bytes[15:23], h.Size)
	firstFixed25Bytes[23] = uint8(fileNameLen)
	firstFixed25Bytes[24] = uint8(messageLen)

	if _, err := w.Write(firstFixed25Bytes[:]); err != nil {
		return err
	}

	if _, err := w.Write(fileName); err != nil {
		return err
	}

	_, err := w.Write(message)
	return err

}

func ParseHeader(r io.Reader) (Header, error) {
	var firstFixed25Bytes [25]byte
	if _, err := io.ReadFull(r, firstFixed25Bytes[:]); err != nil {
		return Header{}, err
	}

	if string(firstFixed25Bytes[0:4]) != MAGIC {
		return Header{}, errors.New("bad protocol magic")
	}

	if firstFixed25Bytes[4] != Version {
		return Header{}, fmt.Errorf("unsupported protocol version %d", firstFixed25Bytes[4])
	}

	fileNameLen := int(firstFixed25Bytes[23])
	messageLen := int(firstFixed25Bytes[24])
	if fileNameLen > maxFileNameLength || messageLen > maxMessageLength {
		return Header{}, errors.New("protocol field too large")
	}

	fileName := make([]byte, fileNameLen)
	message := make([]byte, messageLen)
	if _, err := io.ReadFull(r, fileName); err != nil {
		return Header{}, err
	}
	if _, err := io.ReadFull(r, message); err != nil {
		return Header{}, err
	}

	h := Header{
		magic:     MAGIC,
		version:   Version,
		Cmd:       Command(firstFixed25Bytes[5]),
		CmdResult: CommandResult(firstFixed25Bytes[6]),
		Offset:    binary.BigEndian.Uint64(firstFixed25Bytes[7:15]),
		Size:      binary.BigEndian.Uint64(firstFixed25Bytes[15:23]),
		FileName:  string(fileName),
		Message:   string(message),
	}
	h.fileNameLength = uint8(len(h.FileName))
	h.messageLength = uint8(len(h.Message))

	return h, nil
}
