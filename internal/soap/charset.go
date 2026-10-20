package soap

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// charsetReader decodifica las codificaciones de un byte que podría usar un servicio
// de ARCA sin dependencias externas. UTF-8 no necesita conversión.
func charsetReader(charset string, r io.Reader) (io.Reader, error) {
	switch strings.ToLower(strings.TrimSpace(charset)) {
	case "", "utf-8", "utf8", "us-ascii", "ascii":
		return r, nil
	case "iso-8859-1", "iso8859-1", "latin1", "latin-1":
		return &byteReader{r: r, table: nil}, nil
	case "windows-1252", "cp1252":
		return &byteReader{r: r, table: cp1252}, nil
	case "iso-8859-15", "iso8859-15", "latin9", "latin-9":
		return &byteReader{r: r, table: latin9}, nil
	}
	return nil, fmt.Errorf("charset %q no soportado", charset)
}

// cp1252 son los bytes de windows-1252 que no coinciden con latin1 (0x80–0x9F).
var cp1252 = map[byte]rune{
	0x80: '€', 0x82: '‚', 0x83: 'ƒ', 0x84: '„', 0x85: '…', 0x86: '†', 0x87: '‡', 0x88: 'ˆ',
	0x89: '‰', 0x8A: 'Š', 0x8B: '‹', 0x8C: 'Œ', 0x8E: 'Ž', 0x91: '‘', 0x92: '’', 0x93: '“',
	0x94: '”', 0x95: '•', 0x96: '–', 0x97: '—', 0x98: '˜', 0x99: '™', 0x9A: 'š', 0x9B: '›',
	0x9C: 'œ', 0x9E: 'ž', 0x9F: 'Ÿ',
}

// latin9 son los bytes de ISO-8859-15 que difieren de latin1.
var latin9 = map[byte]rune{
	0xA4: '€', 0xA6: 'Š', 0xA8: 'š', 0xB4: 'Ž', 0xB8: 'ž', 0xBC: 'Œ', 0xBD: 'œ', 0xBE: 'Ÿ',
}

// byteReader convierte una codificación de un byte a UTF-8: cada byte es su punto de
// código Unicode (latin1), salvo los de table.
type byteReader struct {
	r     io.Reader
	table map[byte]rune
	buf   [512]byte
	rest  []byte
}

func (l *byteReader) Read(p []byte) (int, error) {
	if len(l.rest) == 0 {
		n, err := l.r.Read(l.buf[:])
		if n == 0 {
			return 0, err
		}
		out := make([]byte, 0, n*2)
		for _, b := range l.buf[:n] {
			if r, ok := l.table[b]; ok {
				out = utf8.AppendRune(out, r)
			} else {
				out = utf8.AppendRune(out, rune(b))
			}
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
