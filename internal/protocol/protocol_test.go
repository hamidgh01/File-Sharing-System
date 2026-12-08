package protocol

import (
	"bytes"
	"testing"
)

func Test_CFTPHeaderRoundTrip(t *testing.T) {
	h1 := NewHeader(CmdStartDL, ResNA, 0, 10000000, "video.mp4", "")
	h2 := NewHeader(CmdNA, Done, 0, 0, "", "some message...")

	assertRoundTripCorrectness(t, h1)
	assertRoundTripCorrectness(t, h2)
}

func assertRoundTripCorrectness(t *testing.T, h Header) {
	t.Helper()

	var b bytes.Buffer

	if err := WriteHeader(&b, h); err != nil {
		t.Fatal("error while sending:", err)
	}

	out, err := ParseHeader(&b)
	if err != nil {
		t.Fatal("error while receiving:", err)
	}

	if out != h {
		t.Fatalf("wanted: %+v \n got: %+v ", h, out)
	}
}
