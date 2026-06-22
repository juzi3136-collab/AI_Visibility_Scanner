package crawler

import (
	"fmt"
	"net/url"
	"strings"
)

func NormalizeWebsiteURL(raw string) (*url.URL, error) {
	// 支持用户只传域名，默认补 https://
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("网站地址 website_url 不能为空")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("解析 URL 失败：%w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("仅支持 http 和 https 地址")
	}
	if parsed.Hostname() == "" {
		return nil, fmt.Errorf("URL 主机不能为空")
	}
	parsed.Fragment = ""
	return parsed, nil
}
