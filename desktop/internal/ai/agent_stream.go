package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"unicode/utf8"

	"omnimail/internal/config"
)

// 兼容服务可能忽略 stream 或返回错误的 Content-Type。按正文识别 JSON 和 SSE，
// 总量按读取字节核算，只在流正常结束后把工具交给执行器。
func readAgentResponse(ctx context.Context, body io.Reader, provider string, onText func(string) error, parse func([]byte) (AgentResponse, error)) (AgentResponse, error) {
	limited := &io.LimitedReader{R: body, N: (2 << 20) + 1}
	reader := bufio.NewReader(limited)
	for {
		first, _, err := reader.ReadRune()
		if err == io.EOF {
			return AgentResponse{}, ErrAgentProtocol
		}
		if err != nil {
			return AgentResponse{}, mapNetworkError(err)
		}
		if first == '\ufeff' || first == ' ' || first == '\t' || first == '\r' || first == '\n' {
			continue
		}
		if err = reader.UnreadRune(); err != nil {
			return AgentResponse{}, err
		}
		if first == '{' {
			data, err := io.ReadAll(reader)
			if err != nil {
				return AgentResponse{}, mapNetworkError(err)
			}
			if limited.N <= 0 || !utf8.Valid(data) {
				return AgentResponse{}, ErrAgentProtocol
			}
			return parse(data)
		}
		break
	}
	s := agentStream{onText: onText}
	consume := s.openEvent
	switch provider {
	case "claude":
		consume = s.claudeEvent
	case "gemini":
		consume = s.geminiEvent
	}
	sc := bufio.NewScanner(reader)
	sc.Split(agentEventLines())
	sc.Buffer(make([]byte, 16<<10), 2<<20)
	var data []byte
	emit := func() error {
		if len(data) == 0 {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		event := bytes.TrimSpace(data)
		data = nil
		if !utf8.Valid(event) || s.done {
			return ErrAgentProtocol
		}
		return consume(event)
	}
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			if err := emit(); err != nil {
				return AgentResponse{}, err
			}
			if s.done {
				break
			}
			continue
		}
		if !bytes.HasPrefix(line, []byte("data:")) {
			continue
		}
		if len(data) > 0 && json.Valid(data) {
			if err := emit(); err != nil {
				return AgentResponse{}, err
			}
		}
		if len(data) > 0 {
			data = append(data, '\n')
		}
		data = append(data, bytes.TrimSpace(line[5:])...)
	}
	if err := sc.Err(); err != nil {
		return AgentResponse{}, mapNetworkError(err)
	}
	if err := emit(); err != nil {
		return AgentResponse{}, err
	}
	if err := ctx.Err(); err != nil {
		return AgentResponse{}, err
	}
	if limited.N <= 0 {
		return AgentResponse{}, ErrAgentProtocol
	}
	if !s.done && (!s.stopped || provider == "claude" || len(s.openCalls) > 0) || s.block != "" {
		return AgentResponse{}, &ProviderError{RunStatus: "unavailable", Message: "回复中断，请重试。"}
	}
	s.out.Text = s.text.String()
	return s.out, nil
}

// SSE 允许 LF、CR 和 CRLF。即使 CR 与 LF 跨网络分片也只按一行处理。
func agentEventLines() bufio.SplitFunc {
	var afterCR bool
	return func(data []byte, atEOF bool) (int, []byte, error) {
		if len(data) == 0 {
			return 0, nil, nil
		}
		start := 0
		if afterCR && data[0] == '\n' {
			start = 1
		}
		afterCR = false
		if n := bytes.IndexAny(data[start:], "\r\n"); n >= 0 {
			end := start + n
			afterCR = data[end] == '\r'
			return end + 1, data[start:end], nil
		}
		if atEOF && len(data) > start {
			return len(data), data[start:], nil
		}
		return start, nil, nil
	}
}

type agentStream struct {
	out                    AgentResponse
	onText                 func(string) error
	text                   strings.Builder
	chars                  int
	stopped, done, started bool
	block                  string
	parts                  int
	args                   strings.Builder
	openCalls              map[int]*openCall
	reasoning              *strings.Builder
}

func (s *agentStream) write(text string) error {
	if text == "" {
		return nil
	}
	s.chars += utf8.RuneCountInString(text)
	if s.chars > 32000 || !config.ValidAiText(text, 32000) {
		return ErrAgentProtocol
	}
	s.text.WriteString(text)
	if s.onText != nil && len(s.out.Calls) == 0 && len(s.openCalls) == 0 {
		return s.onText(s.text.String())
	}
	return nil
}
