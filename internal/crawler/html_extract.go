package crawler

import (
	"html"
	"regexp"
	"strings"
	"unicode"

	"AI_Visibility_Scanner/internal/model"
)

var (
	titlePattern       = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	metaPattern        = regexp.MustCompile(`(?is)<meta\s+([^>]+)>`)
	attrPattern        = regexp.MustCompile(`(?is)([a-zA-Z_:.-]+)\s*=\s*["']([^"']*)["']`)
	h1Pattern          = regexp.MustCompile(`(?is)<h1[^>]*>(.*?)</h1>`)
	h2Pattern          = regexp.MustCompile(`(?is)<h2[^>]*>(.*?)</h2>`)
	scriptBlockPattern = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	styleBlockPattern  = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	tagPattern         = regexp.MustCompile(`(?is)<[^>]+>`)
	jsonLDPattern      = regexp.MustCompile(`(?is)<script[^>]+type=["']application/ld\+json["'][^>]*>(.*?)</script>`)
	itemTypePattern    = regexp.MustCompile(`(?is)itemtype\s*=\s*["']([^"']+)["']`)
	rdfaTypePattern    = regexp.MustCompile(`(?is)(?:typeof|vocab)\s*=\s*["']([^"']+)["']`)
)

func ExtractPage(page model.FetchedPage) model.PageExtract {
	// 从 HTML 中抽取后续 checker 需要的页面信号。
	body := page.Body
	plainText := visibleText(body) // CSR/SSR、QA 密度、共现率都会复用正文。
	return model.PageExtract{
		URL:               page.URL,
		FinalURL:          page.FinalURL,
		Title:             firstMatchText(titlePattern, body),
		MetaDescription:   metaContent(body, "description"),
		MetaKeywords:      metaContent(body, "keywords"),
		H1:                allHeadingText(h1Pattern, body),
		H2:                allHeadingText(h2Pattern, body),
		BodyText:          plainText,
		WordCount:         countWords(plainText),
		HTMLBytes:         len([]byte(body)),
		TextBytes:         len([]byte(plainText)),
		ScriptCount:       countTag(body, "script"),
		DivCount:          countTag(body, "div"),
		SemanticTagCounts: semanticTagCounts(body),
		JSONLDBlocks:      jsonLDBlocks(body),
		SchemaTypes:       schemaTypes(body),
		MicrodataTypes:    microdataTypes(body),
		RDFaTypes:         rdfaTypes(body),
		Links:             extractLinks(body),
		OpenGraphTags:     openGraphTags(body),
	}
}

func firstMatchText(pattern *regexp.Regexp, body string) string {
	matches := pattern.FindStringSubmatch(body)
	if len(matches) < 2 {
		return ""
	}
	return cleanText(matches[1])
}

func allHeadingText(pattern *regexp.Regexp, body string) []string {
	var values []string
	for _, match := range pattern.FindAllStringSubmatch(body, -1) {
		if len(match) > 1 {
			if text := cleanText(match[1]); text != "" {
				values = append(values, text)
			}
		}
	}
	return values
}

func metaContent(body string, targetName string) string {
	// 提取指定 name 的 meta content。
	for _, match := range metaPattern.FindAllStringSubmatch(body, -1) {
		if len(match) < 2 {
			continue
		}
		attrs := parseAttrs(match[1])
		if strings.EqualFold(attrs["name"], targetName) {
			return strings.TrimSpace(attrs["content"])
		}
	}
	return ""
}

func openGraphTags(body string) map[string]string {
	// 提取 og:* 标签，辅助判断页面展示信息。
	tags := map[string]string{}
	for _, match := range metaPattern.FindAllStringSubmatch(body, -1) {
		if len(match) < 2 {
			continue
		}
		attrs := parseAttrs(match[1])
		property := attrs["property"]
		if strings.HasPrefix(strings.ToLower(property), "og:") {
			tags[property] = strings.TrimSpace(attrs["content"])
		}
	}
	return tags
}

func parseAttrs(raw string) map[string]string {
	attrs := map[string]string{}
	for _, match := range attrPattern.FindAllStringSubmatch(raw, -1) {
		if len(match) == 3 {
			attrs[strings.ToLower(match[1])] = html.UnescapeString(match[2])
		}
	}
	return attrs
}

func visibleText(body string) string {
	// 去掉 script/style/tag 后保留可见文本。
	withoutScripts := scriptBlockPattern.ReplaceAllString(body, " ")
	withoutStyles := styleBlockPattern.ReplaceAllString(withoutScripts, " ")
	withoutTags := tagPattern.ReplaceAllString(withoutStyles, " ")
	return cleanText(withoutTags)
}

func cleanText(raw string) string {
	text := html.UnescapeString(tagPattern.ReplaceAllString(raw, " "))
	return strings.Join(strings.Fields(text), " ")
}

func countWords(text string) int {
	inWord := false
	count := 0
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				count++
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	return count
}

func countTag(body, tag string) int {
	pattern := regexp.MustCompile(`(?i)<\s*` + regexp.QuoteMeta(tag) + `(\s|>|/)`)
	return len(pattern.FindAllString(body, -1))
}

func semanticTagCounts(body string) map[string]int {
	// 统计常见语义化标签数量。
	tags := []string{"header", "main", "nav", "section", "article", "footer"}
	counts := map[string]int{}
	for _, tag := range tags {
		counts[tag] = countTag(body, tag)
	}
	return counts
}

func jsonLDBlocks(body string) []string {
	// 提取 JSON-LD 原始块。
	var blocks []string
	for _, match := range jsonLDPattern.FindAllStringSubmatch(body, -1) {
		if len(match) > 1 {
			blocks = append(blocks, strings.TrimSpace(match[1]))
		}
	}
	return blocks
}

func schemaTypes(body string) []string {
	// 从 JSON-LD 中提取 @type。
	seen := map[string]bool{}
	var values []string
	typePattern := regexp.MustCompile(`(?is)"@type"\s*:\s*(?:"([^"]+)"|\[([^\]]+)\])`)
	stringPattern := regexp.MustCompile(`"([^"]+)"`)
	for _, block := range jsonLDBlocks(body) {
		for _, match := range typePattern.FindAllStringSubmatch(block, -1) {
			candidates := []string{}
			if len(match) > 1 && match[1] != "" {
				candidates = append(candidates, match[1])
			}
			if len(match) > 2 && match[2] != "" {
				for _, item := range stringPattern.FindAllStringSubmatch(match[2], -1) {
					if len(item) > 1 {
						candidates = append(candidates, item[1])
					}
				}
			}
			for _, candidate := range candidates {
				candidate = strings.TrimSpace(candidate)
				if candidate != "" && !seen[candidate] {
					seen[candidate] = true
					values = append(values, candidate)
				}
			}
		}
	}
	return values
}

func microdataTypes(body string) []string {
	// 提取 Microdata itemtype。
	return uniqueMatches(itemTypePattern, body)
}

func rdfaTypes(body string) []string {
	// 提取 RDFa typeof/vocab。
	return uniqueMatches(rdfaTypePattern, body)
}

func uniqueMatches(pattern *regexp.Regexp, body string) []string {
	seen := map[string]bool{}
	var values []string
	for _, match := range pattern.FindAllStringSubmatch(body, -1) {
		if len(match) < 2 {
			continue
		}
		value := strings.TrimSpace(match[1])
		if value != "" && !seen[value] {
			seen[value] = true
			values = append(values, value)
		}
	}
	return values
}

func extractLinks(body string) []string {
	var links []string
	for _, match := range regexp.MustCompile(`(?is)<a\s+[^>]*href=["']([^"']+)["']`).FindAllStringSubmatch(body, -1) {
		if len(match) > 1 {
			links = append(links, strings.TrimSpace(html.UnescapeString(match[1])))
		}
	}
	return links
}
