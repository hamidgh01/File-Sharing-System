package protocol

import (
	"bytes"
	"testing"
)

func Test_CFTPFrameRoundTrip(t *testing.T) {
	frame1 := NewCFTPFrame(StartDownloadReq, RespNA, 10000000, 0, "video.mp4", nil)
	frame2 := NewCFTPFrame(ReqNA, FileContent, 0, 0, "", []byte{'a', 'b', 'c', 'd', 'e'})
	frame3 := NewCFTPFrame(ReqNA, Done, 0, 0, "", nil)

	assertRoundTripCorrectness(t, frame1)
	assertRoundTripCorrectness(t, frame2)
	assertRoundTripCorrectness(t, frame3)
}

func assertRoundTripCorrectness(t *testing.T, frame CFTPFrame) {
	t.Helper()

	var b bytes.Buffer

	if err := WriteFrame(&b, frame); err != nil {
		t.Fatal("error writing frame:", err)
	}

	out, err := ParseFrame(&b)
	if err != nil {
		t.Fatal("error parsing frame:", err)
	}

	assertEqual(t, "check RequestCmd", out.RequestCmd, frame.RequestCmd)
	assertEqual(t, "check ResponseType", out.ResponseType, frame.ResponseType)
	assertEqual(t, "check FileSize", out.FileSize, frame.FileSize)
	assertEqual(t, "check Offset", out.Offset, frame.Offset)
	assertEqual(t, "check FileName", out.FileName, frame.FileName)
	// NOTE: `fileNameLength` and `payloadSize` is calculated in WriteFrame()
}

func assertEqual[T comparable](t *testing.T, name string, got T, wanted T) {
	t.Helper()

	if got != wanted {
		t.Fatalf("%s | wanted: %+v \n got: %+v ", name, wanted, got)
	}
}
