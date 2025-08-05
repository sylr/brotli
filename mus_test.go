package brotli

import (
	"bytes"
	"compress/gzip"
	"os"
	"testing"
)

func TestGetBookMUSBrotli(t *testing.T) {
	bs := make([]byte, 0)

	f, err := os.OpenFile("testdata/issue60.gz", os.O_RDONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	gzr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	} else {
		defer gzr.Close()
	}

	if _, err := gzr.Read(bs); err != nil {
		t.Fatal(err)
	}

	brbuf := bytes.NewBuffer(nil)
	w := NewWriter(brbuf)
	if _, err := w.Write(bs); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	obuf := bytes.NewBuffer(nil)
	r := NewReader(obuf)
	if _, err := r.Read(brbuf.Bytes()); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(obuf.Bytes(), bs) {
		t.Fatalf("expected %d bytes, got %d bytes", len(bs), len(obuf.Bytes()))
	}
}
