package crawler

import (
	"net/url"
	"regexp"
	"strings"
)

var hrefPattern = regexp.MustCompile(`(?i)<a\s+[^>]*href=["']([^"']+)["']`)

// 常见官网路径，作为 sitemap 和首页链接之外的兜底发现入口。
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

func DiscoverPages(site *url.URL, sitemapURLs []string, homepageHTML string, maxPages int) []string {
	// 合并 sitemap、首页链接和常见路径，只保留同域名 URL。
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
	for _, item := range sitemapURLs {
		add(item) // sitemap 通常是最稳定的页面来源。
	}
	for _, match := range hrefPattern.FindAllStringSubmatch(homepageHTML, -1) {
		if len(match) > 1 {
			add(match[1]) // 首页链接补充导航入口。
		}
	}
	for _, path := range commonPaths {
		add(path) // 常见路径兜底，避免 sitemap 缺失时只扫首页。
	}

	return urls
}
