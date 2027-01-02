package outlook

import (
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	pst "github.com/msilvoso/go-pst/v6/pkg"
	"golang.org/x/net/html/charset"
)

type fields struct {
	msg             *pst.Message
	codepage        int
	left            int64
	err             error
	depth           int
	attachmentsLeft *int
	embeddedKeys    map[int]string
}

var errSize = errors.New("PST 单封邮件或附件超过导入上限")

func (p *fields) reader(id uint16) (pst.PropertyReader, error) {
	return p.msg.PropertyContext.GetPropertyReader(id, p.msg.LocalDescriptors)
}

func (p *fields) number(id uint16) int32 {
	r, err := p.reader(id)
	if err != nil {
		return 0
	}
	v, _ := r.GetInteger32()
	return v
}

func (p *fields) text(id uint16) string {
	r, err := p.reader(id)
	if err != nil || p.err != nil {
		return ""
	}
	value, err := decodeString(&r, p.codepage, p.left)
	if err != nil {
		p.err = err
		return ""
	}
	p.left -= int64(len(value))
	return strings.TrimRight(value, "\x00")
}

func decodeString(r *pst.PropertyReader, cp int, limit int64) (string, error) {
	if r.Size() < 0 || r.Size() > limit {
		return "", errSize
	}
	if r.Property.Type == pst.PropertyTypeString {
		value, err := r.GetString()
		if err != nil {
			return "", errDamaged
		}
		return value, nil
	}
	b, err := io.ReadAll(io.NewSectionReader(r, 0, r.Size()))
	if err != nil || int64(len(b)) != r.Size() {
		return "", errDamaged
	}
	if cp == 65001 || cp == 0 && utf8.Valid(b) {
		return strings.ToValidUTF8(string(b), "�"), nil
	}
	encoding, _ := charset.Lookup(pst.CodePageIdentifierToEncoding[cp])
	if encoding == nil {
		encoding, _, _ = charset.DetermineEncoding(b, "")
	}
	decoded, err := encoding.NewDecoder().Bytes(b)
	if err != nil {
		return "", errDamaged
	}
	return string(decoded), nil
}

// PidTagHtml 经常以 PT_BINARY 存储，需按 PidTagInternetCodepage 解码。
func (p *fields) html() string {
	r, err := p.reader(0x1013)
	if err != nil || p.err != nil {
		return ""
	}
	cp := int(p.number(0x3fde))
	value, err := decodeString(&r, cp, p.left)
	if err != nil {
		p.err = err
		return ""
	}
	p.left -= int64(len(value))
	return strings.TrimRight(value, "\x00")
}

func (p *fields) richText() (string, error) {
	r, err := p.reader(0x1009)
	if err != nil {
		return "", nil
	}
	var header [16]byte
	if _, err := r.ReadAt(header[:], 0); err != nil {
		return "", errDamaged
	}
	if r.Size() > p.left || int64(binary.LittleEndian.Uint32(header[4:8])) > p.left {
		return "", errSize
	}
	size := int64(binary.LittleEndian.Uint32(header[4:8]))
	if size > 50<<20 || r.Size() < 16 {
		return "", errSize
	}
	p.left -= size
	if string(header[8:12]) == "MELA" {
		if size > r.Size()-16 {
			return "", errDamaged
		}
		b := make([]byte, size)
		if _, err = r.ReadAt(b, 16); err != nil {
			return "", errDamaged
		}
		return string(b), nil
	}
	data, err := p.msg.GetBodyRTF()
	if err != nil {
		return "", errors.New("PST 富文本正文解码失败")
	}
	return data, nil
}
