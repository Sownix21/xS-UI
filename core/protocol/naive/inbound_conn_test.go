package naive

import (
	"bytes"
	"io"
	"testing"
)

// A short read can interrupt the header, payload or padding. Resume from
// the same stream without returning padding or consuming the next payload.
func TestResumePaddedRead(t *testing.T) {
	var p paddingConn
	reader := bytes.NewBuffer([]byte{0})
	buf := make([]byte, 8)
	if n, err := p.readWithPadding(reader, nil); n != 0 || err != nil || reader.Len() != 1 {
		t.Fatalf("empty read consumed input: %d, %v", n, err)
	}
	if n, err := p.readWithPadding(reader, buf); n != 0 || err != io.ErrUnexpectedEOF {
		t.Fatalf("incomplete header: %d, %v", n, err)
	}
	reader.Write([]byte{2, 3, 'a'})
	read := func(want string) {
		t.Helper()
		n, err := p.readWithPadding(reader, buf)
		if err != nil || string(buf[:n]) != want {
			t.Fatalf("got %q, %v, want %q", buf[:n], err, want)
		}
	}
	read("a")
	reader.WriteString("bxx")
	read("b")
	if n, err := p.readWithPadding(reader, buf); n != 0 || err == nil {
		t.Fatalf("incomplete padding: %d, %v", n, err)
	}
	reader.WriteByte('x')
	for i := 1; i < paddingCount-1; i++ {
		reader.Write([]byte{0, 0, 1, 'x'})
	}
	reader.Write([]byte{0, 1, 2, 'c', 'x', 'x', 'd'})
	read("c")
	if p.readerReplaceable() {
		t.Fatal("reader released with trailing padding")
	}
	read("d")
	if !p.readerReplaceable() {
		t.Fatal("reader still wrapping the unpadded stream")
	}
}
