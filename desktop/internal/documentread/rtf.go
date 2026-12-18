package documentread

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"io"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/simplifiedchinese"
)

type rtfState struct {
	skip bool
	uc   int
}

func readRTF(src io.Reader, sink *textPage) error {
	reader := bufio.NewReader(src)
	state := rtfState{uc: 1}
	var stack []rtfState
	var plain bytes.Buffer
	codepage, fallback := 1252, 0
	flush := func() error {
		if plain.Len() == 0 {
			return nil
		}
		data := plain.Bytes()
		var decoded []byte
		var err error
		if codepage == 936 || codepage == 54936 {
			decoded, err = simplifiedchinese.GB18030.NewDecoder().Bytes(data)
		} else {
			decoded, err = charmap.Windows1252.NewDecoder().Bytes(data)
		}
		plain.Reset()
		if err != nil {
			return err
		}
		return sink.append(string(decoded))
	}
	for {
		ch, err := reader.ReadByte()
		if err == io.EOF {
			return flush()
		}
		if err != nil {
			return err
		}
		if ch == '{' {
			if err := flush(); err != nil {
				return err
			}
			stack = append(stack, state)
			continue
		}
		if ch == '}' {
			if err := flush(); err != nil {
				return err
			}
			if len(stack) > 0 {
				state = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
			}
			continue
		}
		if ch == '\r' || ch == '\n' {
			continue
		}
		if ch != '\\' {
			if !state.skip {
				if fallback > 0 {
					fallback--
				} else {
					plain.WriteByte(ch)
				}
			}
			continue
		}
		next, err := reader.ReadByte()
		if err != nil {
			return err
		}
		if next == 0x27 {
			pair := make([]byte, 2)
			if _, err := io.ReadFull(reader, pair); err != nil {
				return err
			}
			value, err := hex.DecodeString(string(pair))
			if err != nil {
				return err
			}
			if !state.skip {
				if fallback > 0 {
					fallback--
				} else {
					plain.Write(value)
				}
			}
			continue
		}
		if err := flush(); err != nil {
			return err
		}
		if next == '*' {
			state.skip = true
			continue
		}
		if next == '\\' || next == '{' || next == '}' {
			if !state.skip {
				if fallback > 0 {
					fallback--
				} else {
					plain.WriteByte(next)
				}
			}
			continue
		}
		if next < 'a' || next > 'z' {
			if next == '~' && !state.skip {
				if err := sink.append(" "); err != nil {
					return err
				}
			}
			continue
		}
		var word strings.Builder
		word.WriteByte(next)
		for {
			b, e := reader.Peek(1)
			if e != nil || b[0] < 'a' || b[0] > 'z' {
				break
			}
			v, _ := reader.ReadByte()
			word.WriteByte(v)
		}
		var number strings.Builder
		for {
			b, e := reader.Peek(1)
			if e != nil || ((b[0] < '0' || b[0] > '9') && b[0] != '-') {
				break
			}
			v, _ := reader.ReadByte()
			number.WriteByte(v)
		}
		if b, e := reader.Peek(1); e == nil && b[0] == ' ' {
			_, _ = reader.ReadByte()
		}
		value, _ := strconv.Atoi(number.String())
		name := word.String()
		switch name {
		case "fonttbl", "colortbl", "stylesheet", "info", "pict", "object", "header", "footer":
			state.skip = true
		case "ansicpg":
			codepage = value
		case "uc":
			if value >= 0 && value <= 16 {
				state.uc = value
			}
		case "bin":
			if value < 0 {
				return io.ErrUnexpectedEOF
			}
			if _, err := io.CopyN(io.Discard, reader, int64(value)); err != nil {
				return err
			}
		}
		if state.skip {
			continue
		}
		switch name {
		case "u":
			if err := sink.append(string(rune(uint16(value)))); err != nil {
				return err
			}
			fallback = state.uc
		case "par", "line":
			if err := sink.append("\n"); err != nil {
				return err
			}
		case "tab":
			if err := sink.append("\t"); err != nil {
				return err
			}
		}
	}
}
