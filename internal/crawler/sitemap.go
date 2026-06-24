package crawler

import (
	"context"
	"encoding/xml"
	"net/url"
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

func FetchSitemap(ctx context.Context, fetcher *Fetcher, site *url.URL, robots model.RobotsResult) model.SitemapResult {
	// 这里只负责读取 sitemap 文件，这里不抓取这些 URL 对应的页面正文，由流程后续抓取。
	candidates := robots.Sitemaps

	if len(candidates) == 0 {
		// robots.txt 没声明 sitemap 时，按约定尝试官网根路径下的 /sitemap.xml。
		sitemapURL := *site
		sitemapURL.Path = "/sitemap.xml"
		sitemapURL.RawQuery = ""
		sitemapURL.Fragment = ""
		candidates = append(candidates, sitemapURL.String())
	}

	var lastResult model.SitemapResult
	for _, candidate := range candidates {
		// sitemap 地址可能来自 robots.txt，先去掉空格并确认它是一个有效 URL
		parsed, err := url.Parse(strings.TrimSpace(candidate))
		if err != nil || parsed.Hostname() == "" {
			continue
		}
		page := fetcher.Fetch(ctx, parsed)
		result := model.SitemapResult{
			URL:        parsed.String(),
			StatusCode: page.StatusCode,
		}
		if page.Error != "" {
			result.Error = page.Error
		}

		if page.StatusCode >= 200 && page.StatusCode < 300 && strings.TrimSpace(page.Body) != "" {
			result.Exists = true
			result.DiscoveredURLs = parseSitemapURLs(page.Body)
			return result
		}
		lastResult = result
	}

	if lastResult.URL != "" {
		if lastResult.Error == "" {
			lastResult.Error = "未找到 sitemap.xml 或 sitemap.xml 不可读"
		}
		return lastResult
	}

	return model.SitemapResult{
		URL:    firstString(candidates),
		Exists: false,
		Error:  "未找到 sitemap.xml 或 sitemap.xml 不可读",
	}
}

// sitemapURLSet 同时兼容两种 sitemap XML：
// 1. urlset：直接列出页面 URL。
// 2. sitemapindex：列出其他 sitemap 文件 URL。
type sitemapURLSet struct {
	URLs []struct {
		Loc string `xml:"loc"`
	} `xml:"url"`
	Sitemaps []struct {
		Loc string `xml:"loc"`
	} `xml:"sitemap"`
}

func parseSitemapURLs(body string) []string {
	var parsed sitemapURLSet
	if err := xml.Unmarshal([]byte(body), &parsed); err != nil {
		return nil
	}
	urls := make([]string, 0, len(parsed.URLs)+len(parsed.Sitemaps))

	for _, item := range parsed.URLs {
		if loc := strings.TrimSpace(item.Loc); loc != "" {
			urls = append(urls, loc)
		}
	}

	for _, item := range parsed.Sitemaps {
		if loc := strings.TrimSpace(item.Loc); loc != "" {
			urls = append(urls, loc)
		}
	}
	return urls
}

func firstString(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}
