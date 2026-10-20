package soap

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// charsetReader decodifica las codificaciones de un byte que podría usar un servicio
// de ARCA (ISO-8859-1, windows-1252) sin dependencias externas: cada byte es el mismo
// punto de código Unicode. UTF-8 no necesita conversión.
func charsetReader(charset string, r io.Reader) (io.Reader, error) {
	switch strings.ToLower(strings.TrimSpace(charset)) {
	case "", "utf-8", "utf8", "us-ascii", "ascii":
		return r, nil
	case "iso-8859-1", "iso8859-1", "latin1", "latin-1", "windows-1252", "cp1252", "iso-8859-15":
		return &latin1Reader{r: r}, nil
	}
	return nil, fmt.Errorf("charset %q no soportado", charset)
}

type latin1Reader struct {
	r    io.Reader
	buf  [512]byte
	rest []byte
}

func (l *latin1Reader) Read(p []byte) (int, error) {
	if len(l.rest) == 0 {
		n, err := l.r.Read(l.buf[:])
		if n == 0 {
			return 0, err
		}
		out := make([]byte, 0, n*2)
		for _, b := range l.buf[:n] {
			out = utf8.AppendRune(out, rune(b))
		}
		l.rest = out
		if err != nil && err != io.EOF {
			return 0, err
		}
	}
	n := copy(p, l.rest)
	l.rest = l.rest[n:]
	return n, nil
}
