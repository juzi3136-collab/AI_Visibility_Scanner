package crawler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"AI_Visibility_Scanner/internal/model"
)

const defaultMaxBodyBytes int64 = 10 * 1024 * 1024

type Fetcher struct {
	Client       *http.Client // HTTP client
	Guard        SSRFGuard    // SSRF 防护
	UserAgent    string       // 请求 UA
	MaxBodyBytes int64        // 响应体最大字节数
}

func NewFetcher() *Fetcher {
	guard := NewSSRFGuard()
	f := &Fetcher{
		Guard:        guard,
		UserAgent:    "AIVisibilityScanner/0.1",
		MaxBodyBytes: defaultMaxBodyBytes,
	}
	f.Client = &http.Client{
		Timeout: 60 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("重定向超过 5 次，已停止请求")
			}
			return guard.Validate(req.Context(), req.URL)
		},
	}
	return f
}

func (f *Fetcher) Fetch(ctx context.Context, target *url.URL) model.FetchedPage {
	// 抓取单个 URL，失败时不 panic，而是把错误写入 FetchedPage。
	result := model.FetchedPage{
		URL:       target.String(),
		FetchedAt: time.Now(),
		Headers:   map[string]string{},
	}

	if err := f.Guard.Validate(ctx, target); err != nil {
		result.Error = err.Error()
		return result
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	req.Header.Set("User-Agent", f.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,text/plain;q=0.8,*/*;q=0.5")

	resp, err := f.Client.Do(req)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	defer resp.Body.Close()

	result.FinalURL = resp.Request.URL.String()
	result.StatusCode = resp.StatusCode
	for key, values := range resp.Header {
		if len(values) > 0 {
			result.Headers[key] = values[0]
		}
	}

	limit := f.MaxBodyBytes // 限制页面大小，防止大响应拖垮扫描。
	if limit <= 0 {
		limit = defaultMaxBodyBytes
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1)) // 多读 1 字节用于判断是否超限。
	if err != nil {
		result.Error = err.Error()
		return result
	}
	if int64(len(body)) > limit {
		result.Error = fmt.Sprintf("响应体超过 %d 字节限制", limit)
		body = body[:limit]
	}
	result.Body = string(body)
	return result
}
