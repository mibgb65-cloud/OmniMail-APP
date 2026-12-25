package enterprise

import (
	"bytes"
	"compress/flate"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
)

func eaError(reply string) error {
	if reply == "-2" {
		return ErrEAAuth
	}
	return ErrEAService
}

func eaDecode(payload []byte, digest string) (Snapshot, error) {
	zipper := flate.NewReader(bytes.NewReader(payload))
	defer zipper.Close()
	xmlBytes, err := io.ReadAll(io.LimitReader(zipper, MaxBytes+1))
	if err != nil {
		return Snapshot{}, ErrEAService
	}
	if len(xmlBytes) > MaxBytes {
		return Snapshot{}, ErrLimit
	}
	sum := md5.Sum(xmlBytes)
	if hex.EncodeToString(sum[:]) != digest {
		return Snapshot{}, ErrEAService
	}
	// 协议下发的 XML 为 GB18030 字节，统一转换为 UTF-8。
	value, err := decode(xmlBytes)
	if err != nil {
		return Snapshot{}, ErrEAService
	}
	c := collector{seen: map[string]bool{}}
	if err = c.vendorXML(value); err != nil {
		if errors.Is(err, ErrLimit) {
			return Snapshot{}, err
		}
		return Snapshot{}, ErrEAService
	}
	if len(c.Members) == 0 {
		return Snapshot{}, ErrEAService
	}
	return c.Snapshot, nil
}
