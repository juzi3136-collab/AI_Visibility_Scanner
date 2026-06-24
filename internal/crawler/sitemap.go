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
		// robots.txt 没声明 sitemap 时，尝试官网根路径下的 /sitemap.xml
		sitemapURL := *site
		sitemapURL.Path = "/sitemap.xml"
		sitemapURL.RawQuery = ""
		sitemapURL.Fragment = ""
		candidates = append(candidates, sitemapURL.String())
	}

	candidates = expandSitemapIndexes(ctx, fetcher, candidates) // 如果遇到 sitemapindex，自动展开其中引用的子 sitemap

	result := model.SitemapResult{TotalCount: len(candidates)}
	seenURLs := map[string]bool{}
	for _, candidate := range candidates {
		// sitemap 地址可能来自 robots.txt，先去掉空格并确认它是一个有效 URL
		raw := strings.TrimSpace(candidate)
		item := model.SitemapItemResult{URL: raw}
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Hostname() == "" {
			item.Error = "无效的 sitemap URL"
			result.Items = append(result.Items, item)
			continue
		}

		page := fetcher.Fetch(ctx, parsed)
		item.URL = parsed.String()
		item.StatusCode = page.StatusCode
		if page.Error != "" {
			item.Error = page.Error
		}

		if page.StatusCode >= 200 && page.StatusCode < 300 && strings.TrimSpace(page.Body) != "" {
			item.Exists = true
			item.DiscoveredURLs = parseSitemapURLs(page.Body)
			result.Exists = true
			result.AccessibleCount++
			for _, discoveredURL := range item.DiscoveredURLs {
				discoveredURL = strings.TrimSpace(discoveredURL)
				if discoveredURL == "" || seenURLs[discoveredURL] {
					continue
				}
				seenURLs[discoveredURL] = true
				result.DiscoveredURLs = append(result.DiscoveredURLs, discoveredURL)
			}
		} else if item.Error == "" {
			item.Error = "未找到 sitemap.xml 或 sitemap.xml 不可读"
		}

		result.Items = append(result.Items, item)
	}

	if result.Exists {
		result.Error = ""
		return result
	}

	if result.Error == "" {
		result.Error = "未找到 sitemap.xml 或 sitemap.xml 不可读"
	}
	return result
}

func expandSitemapIndexes(ctx context.Context, fetcher *Fetcher, candidates []string) []string {
	expanded := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		raw := strings.TrimSpace(candidate)
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Hostname() == "" {
			expanded = append(expanded, raw)
			continue
		}

		page := fetcher.Fetch(ctx, parsed)
		if page.Error != "" || page.StatusCode < 200 || page.StatusCode >= 300 || strings.TrimSpace(page.Body) == "" {
			expanded = append(expanded, raw)
			continue
		}

		sitemap := parseSitemap(page.Body)
		if len(sitemap.SitemapURLs) == 0 {
			expanded = append(expanded, raw)
			continue
		}
		for _, sitemapURL := range sitemap.SitemapURLs {
			expanded = append(expanded, resolveURL(parsed, sitemapURL))
		}
	}
	return uniqueStrings(expanded)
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

type parsedSitemap struct {
	PageURLs    []string
	SitemapURLs []string
}

func parseSitemapURLs(body string) []string {
	return parseSitemap(body).PageURLs
}

func parseSitemap(body string) parsedSitemap {
	var parsed sitemapURLSet
	if err := xml.Unmarshal([]byte(body), &parsed); err != nil {
		return parsedSitemap{}
	}
	result := parsedSitemap{
		PageURLs:    make([]string, 0, len(parsed.URLs)),
		SitemapURLs: make([]string, 0, len(parsed.Sitemaps)),
	}

	for _, item := range parsed.URLs {
		if loc := strings.TrimSpace(item.Loc); loc != "" {
			result.PageURLs = append(result.PageURLs, loc)
		}
	}

	for _, item := range parsed.Sitemaps {
		if loc := strings.TrimSpace(item.Loc); loc != "" {
			result.SitemapURLs = append(result.SitemapURLs, loc)
		}
	}
	return result
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	unique := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		unique = append(unique, value)
	}
	return unique
}

func resolveURL(base *url.URL, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	parsed, err := base.Parse(raw)
	if err != nil {
		return raw
	}
	return parsed.String()
}
