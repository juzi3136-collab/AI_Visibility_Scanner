package crawler

import (
	"net/url"
	"regexp"
	"strings"
)

var hrefPattern = regexp.MustCompile(`(?i)<a\s+[^>]*href=["']([^"']+)["']`)

// 常见官网路径仅作为扫描器兜底探测入口，不代表 AI crawler 的标准发现行为。
var commonPaths = []string{
	"/",
	"/about",
	"/about-us",
	"/product",
	"/products",
	"/service",
	"/services",
	"/solutions",
	"/pricing",
	"/faq",
	"/contact",
	"/blog",
	"/news",
	"/resources",
	"/docs",
	"/customers",
	"/case-studies",
}

func DiscoverPages(site *url.URL, sitemapPageURLs []string, homepageHTML string, maxPages int) []string {
	// 优先合并 crawler 可自然发现的页面：官网首页、sitemap 页面和首页链接。
	// 常见路径只在真实来源不足时兜底补样本，避免高估 AI crawler 的自然发现能力。
	if maxPages <= 0 {
		maxPages = 30
	}

	seen := map[string]bool{}
	var urls []string
	add := func(raw string) {
		// 去重、去 query/fragment，避免重复抓取同一页面。
		if len(urls) >= maxPages {
			return
		}
		parsed, err := site.Parse(strings.TrimSpace(raw))
		if err != nil || parsed.Hostname() == "" {
			return
		}
		if !strings.EqualFold(parsed.Hostname(), site.Hostname()) {
			return
		}
		parsed.Fragment = ""
		parsed.RawQuery = ""
		key := parsed.String()
		if !seen[key] {
			seen[key] = true
			urls = append(urls, key)
		}
	}

	add(site.String())
	for _, item := range sitemapPageURLs {
		add(item) // sitemap 中解析出的页面 URL 通常是最稳定的页面来源。
	}
	for _, match := range hrefPattern.FindAllStringSubmatch(homepageHTML, -1) {
		if len(match) > 1 {
			add(match[1]) // 首页链接补充导航入口。
		}
	}

	if shouldProbeCommonPaths(urls, maxPages) {
		for _, path := range commonPaths {
			add(path) // 扫描器兜底探测，避免 sitemap 和首页链接不足时只扫首页。
		}
	}

	return urls
}

func shouldProbeCommonPaths(discoveredURLs []string, maxPages int) bool {
	if len(discoveredURLs) >= maxPages {
		return false
	}
	return len(discoveredURLs) < 3
}
