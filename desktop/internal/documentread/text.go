package documentread

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func readText(src io.Reader, ext string, sink *textPage) error {
	r := bufio.NewReader(src)
	prefix, _ := r.Peek(4096)
	if bytes.HasPrefix(prefix, []byte{0xff, 0xfe}) || bytes.HasPrefix(prefix, []byte{0xfe, 0xff}) {
		return readUTF16(r, sink)
	}
	var decoded io.Reader = r
	if !validUTF8Prefix(prefix) {
		decoded = transform.NewReader(r, simplifiedchinese.GB18030.NewDecoder())
	}
	if ext == ".html" || ext == ".htm" {
		return readHTML(decoded, sink)
	}
	reader := bufio.NewReader(decoded)
	first := true
	for {
		var block strings.Builder
		finished := false
		for range 1024 {
			r, _, err := reader.ReadRune()
			if err == io.EOF {
				finished = true
				break
			}
			if err != nil {
				return err
			}
			if !first || r != '\ufeff' {
				block.WriteRune(r)
			}
			first = false
		}
		if err := sink.append(block.String()); err != nil {
			return err
		}
		if finished {
			return nil
		}
	}
}

func validUTF8Prefix(data []byte) bool {
	for len(data) > 0 {
		r, size := utf8.DecodeRune(data)
		if r == utf8.RuneError && size == 1 {
			return !utf8.FullRune(data)
		}
		data = data[size:]
	}
	return true
}

func readUTF16(src io.Reader, sink *textPage) error {
	reader := bufio.NewReader(src)
	bom := make([]byte, 2)
	if _, err := io.ReadFull(reader, bom); err != nil {
		return err
	}
	little := bom[0] == 0xff
	var high uint16
	for {
		var pair [2]byte
		_, err := io.ReadFull(reader, pair[:])
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		value := uint16(pair[0])<<8 | uint16(pair[1])
		if little {
			value = uint16(pair[1])<<8 | uint16(pair[0])
		}
		if high != 0 {
			if err := sink.append(string(utf16.DecodeRune(rune(high), rune(value)))); err != nil {
				return err
			}
			high = 0
			continue
		}
		if value >= 0xd800 && value <= 0xdbff {
			high = value
			continue
		}
		if err := sink.append(string(rune(value))); err != nil {
			return err
		}
	}
}

func readHTML(src io.Reader, sink *textPage) error {
	tokenizer := html.NewTokenizer(src)
	hidden := 0
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			if tokenizer.Err() == io.EOF {
				return nil
			}
			return tokenizer.Err()
		case html.StartTagToken:
			name, _ := tokenizer.TagName()
			tag := string(name)
			if tag == "script" || tag == "style" {
				hidden++
			}
			if hidden == 0 && (tag == "br" || tag == "p" || tag == "tr" || tag == "div") {
				if err := sink.append("\n"); err != nil {
					return err
				}
			}
		case html.EndTagToken:
			name, _ := tokenizer.TagName()
			if (string(name) == "script" || string(name) == "style") && hidden > 0 {
				hidden--
			}
		case html.TextToken:
			if hidden == 0 {
				if err := sink.append(string(tokenizer.Text())); err != nil {
					return err
				}
			}
		}
	}
}
