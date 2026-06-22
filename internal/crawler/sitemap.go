package crawler

import (
	"context"
	"encoding/xml"
	"net/url"
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

func FetchSitemap(ctx context.Context, fetcher *Fetcher, site *url.URL, robots model.RobotsResult) model.SitemapResult {
	// 优先使用 robots.txt 声明的 sitemap，否则尝试 /sitemap.xml。
	candidates := robots.Sitemaps
	if len(candidates) == 0 {
		sitemapURL := *site
		sitemapURL.Path = "/sitemap.xml"
		sitemapURL.RawQuery = ""
		sitemapURL.Fragment = ""
		candidates = append(candidates, sitemapURL.String())
	}

	for _, candidate := range candidates {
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
	}

	return model.SitemapResult{
		URL:    firstString(candidates),
		Exists: false,
		Error:  "未找到 sitemap.xml 或 sitemap.xml 不可读",
	}
}

type sitemapURLSet struct {
	URLs []struct {
		Loc string `xml:"loc"`
	} `xml:"url"`
	Sitemaps []struct {
		Loc string `xml:"loc"`
	} `xml:"sitemap"`
}

func parseSitemapURLs(body string) []string {
	// 同时支持 urlset 和 sitemapindex。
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
