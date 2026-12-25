package ai

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"time"
)

type translationPost struct {
	endpoint       string
	contentType    string
	payload        []byte
	indexTranslate bool
}

func runFreeWithFormatRetry(
	ctx context.Context,
	client *http.Client,
	post translationPost,
	parseFn func(string) ([]string, error),
) ([]string, error) {
	for attempt := 0; ; attempt++ {
		reply, delay, err := post.send(ctx, client)
		if err == nil {
			parsed, parseErr := parseFn(reply)
			if parseErr == nil || attempt != 0 || !isSplittableError(parseErr) {
				return parsed, parseErr
			}
			err = parseErr
			delay = translationFormatRetry
		} else if delay == noTranslationRetry && isSplittableError(err) {
			delay = translationFormatRetry
		}
		if attempt != 0 || delay == noTranslationRetry {
			return nil, err
		}
		if waitErr := waitTranslationRetry(ctx, delay); waitErr != nil {
			return nil, translationContextError(waitErr)
		}
	}
}

func (p translationPost) send(ctx context.Context, client *http.Client) (string, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(p.payload))
	if err != nil {
		return "", noTranslationRetry, markFatalEngine(translationServiceFailure("无法发起翻译请求，请稍后重试"))
	}
	req.Header.Set("Content-Type", p.contentType)
	if p.indexTranslate {
		req.Header.Set("User-Agent", "Index-Translate-Client/1.0")
	} else {
		req.Header.Set("User-Agent", "OmniMail/1.0")
	}
	resp, err := client.Do(req)
	if err != nil {
		return freeTranslationNetworkError(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return translationHTTPFailure(resp.StatusCode, resp.Header.Get("Retry-After"))
	}
	const maxResponse = maxBatchJSONBytes
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return freeTranslationNetworkError(ctx, err)
	}
	if len(raw) > maxResponse {
		return "", noTranslationRetry, markSplittable(translationServiceFailure("翻译服务返回的数据过大"))
	}
	if p.indexTranslate {
		return decodeIndexTranslation(raw, resp.Header.Get("Retry-After"))
	}
	return string(raw), noTranslationRetry, nil
}

func freeTranslationNetworkError(ctx context.Context, err error) (string, time.Duration, error) {
	if ctx.Err() != nil {
		return "", noTranslationRetry, translationContextError(ctx.Err())
	}
	var networkErr net.Error
	if errors.As(err, &networkErr) && networkErr.Timeout() {
		return "", translationRetryDelay, markSingleTimeout(translationServiceFailure("翻译请求超时，可适当调大超时时间后重试"))
	}
	return "", noTranslationRetry, markFatalEngine(translationServiceFailure("无法连接翻译服务，请检查网络"))
}

func translationContextError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return markFatalEngine(translationServiceFailure("翻译超过总等待时间，已停止请求"))
	}
	return err
}
