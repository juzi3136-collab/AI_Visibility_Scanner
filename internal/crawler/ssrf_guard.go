package crawler

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
)

type SSRFGuard struct {
	Resolver *net.Resolver // DNS 解析器
}

func NewSSRFGuard() SSRFGuard {
	return SSRFGuard{Resolver: net.DefaultResolver}
}

func (g SSRFGuard) Validate(ctx context.Context, target *url.URL) error {
	// 只允许 http/https 公网地址，避免 SSRF 打到内网。
	if target == nil {
		return fmt.Errorf("URL 为空")
	}
	if target.Scheme != "http" && target.Scheme != "https" {
		return fmt.Errorf("已拦截不支持的 URL 协议：%q", target.Scheme)
	}

	host := strings.ToLower(target.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return fmt.Errorf("已拦截 localhost 主机")
	}

	ips, err := g.Resolver.LookupIPAddr(ctx, host)
	if err != nil {
		return fmt.Errorf("解析主机失败：%w", err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("主机未解析到任何 IP")
	}

	for _, resolved := range ips {
		if !isPublicIP(resolved.IP) {
			return fmt.Errorf("已拦截非公网 IP：%s", resolved.IP.String())
		}
	}
	return nil
}

func isPublicIP(ip net.IP) bool {
	// 排除回环、私网、链路本地、多播等非公网地址。
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalMulticast() || ip.IsLinkLocalUnicast() {
		return false
	}
	if ip.IsPrivate() {
		return false
	}
	return true
}
