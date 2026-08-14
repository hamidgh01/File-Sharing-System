package protocol

import (
	"bytes"
	"testing"
)

func Test_CFTPHeaderRoundTrip(t *testing.T) {
	h1 := NewCFTPHeader(CmdListFiles, CmdResNA, 0, 10000000, "video.mp4", "")
	h2 := NewCFTPHeader(CmdNA, CmdOK, 0, 0, "", "some message...")

	assertRoundTripCorrectness(t, h1)
	assertRoundTripCorrectness(t, h2)
}

func assertRoundTripCorrectness(t *testing.T, h Header) {
	var b bytes.Buffer

	if err := Send(&b, h); err != nil {
		t.Fatal("error while sending:", err)
	}

	out, err := Recv(&b)
	if err != nil {
		t.Fatal("error while receiving:", err)
	}

	if out != h {
		t.Fatalf("wanted: %+v \n got: %+v ", h, out)
	}
}
