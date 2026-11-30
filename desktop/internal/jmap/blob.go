package jmap

import (
	"context"
	"io"
	"net/http"

	"omnimail/internal/apperr"
)

func (c *Client) UploadBlob(ctx context.Context, accountID, contentType string, r io.Reader) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	endpoint, err := c.endpoint(c.Session.UploadURL, map[string]string{"accountId": accountID})
	if err != nil {
		return "", err
	}
	res, err := request(ctx, c.http, http.MethodPost, endpoint, contentType, "application/json", &c.config, r)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var value struct {
		AccountID string `json:"accountId"`
		BlobID    string `json:"blobId"`
	}
	if err := decodeJSON(res, 1<<20, &value); err != nil {
		return "", err
	}
	if value.BlobID == "" || value.AccountID != accountID {
		return "", errInvalidResponse
	}
	return value.BlobID, nil
}

// DownloadBlob 的截止时间由调用者控制，以便下载较大附件时仍可流式读取。
func (c *Client) DownloadBlob(ctx context.Context, accountID, blobID, name, mimeType string) (io.ReadCloser, int64, error) {
	if accountID == "" || blobID == "" {
		return nil, 0, apperr.New(apperr.CodeInvalidInput, "附件缺少 JMAP Blob 标识")
	}
	endpoint, err := c.endpoint(c.Session.DownloadURL, map[string]string{
		"accountId": accountID, "blobId": blobID, "name": name, "type": mimeType,
	})
	if err != nil {
		return nil, 0, err
	}
	res, err := request(ctx, c.http, http.MethodGet, endpoint, "", "*/*", &c.config, nil)
	if err != nil {
		return nil, 0, err
	}
	if err := statusError(res.StatusCode); err != nil {
		res.Body.Close()
		return nil, 0, err
	}
	return res.Body, res.ContentLength, nil
}
