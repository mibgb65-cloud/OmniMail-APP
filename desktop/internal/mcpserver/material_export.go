package mcpserver

import (
	"encoding/base64"
	"io"
	"os"

	"omnimail/internal/apperr"
)

// 不支持直接提取文字的资料按字节续读。客户端只需保留内容摘要和偏移。
func materialBytes(result materialResult, source io.ReaderAt, size int64, input materialInput) (materialResult, error) {
	offset := int64(input.Offset)
	if offset > size {
		return materialResult{}, apperr.New(apperr.CodeInvalidInput, "读取位置超出文件大小")
	}
	limit := input.Limit
	if limit == 0 {
		limit = 12000
	}
	buf := make([]byte, min(int64(limit), size-offset))
	if _, err := io.ReadFull(io.NewSectionReader(source, offset, int64(len(buf))), buf); err != nil {
		return materialResult{}, err
	}
	result.Data["kind"], result.Data["encoding"] = "file", "base64"
	result.Data["data"] = base64.StdEncoding.EncodeToString(buf)
	result.Data["offsetUnit"] = "bytes"
	if next := offset + int64(len(buf)); next < size {
		result.Data["hasMore"], result.Data["nextOffset"] = true, next
	}
	return result, nil
}

func readMaterialFile(gctx *GuardContext, name, mediaType string, source *os.File, input materialInput) (materialResult, error) {
	before, err := source.Stat()
	if err != nil || !before.Mode().IsRegular() {
		return materialResult{}, apperr.New(apperr.CodeInvalidInput, "资料需要是可读取的普通文件")
	}
	result, err := readMaterial(gctx, name, mediaType, source, before.Size(), input)
	if err != nil {
		return materialResult{}, err
	}
	after, err := source.Stat()
	if err != nil || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return materialResult{}, apperr.New(apperr.CodeInvalidInput, "资料正在更新，请重试")
	}
	return result, nil
}
