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

// 把一次页面抓取结果转换成 PageExtract结构体
func ExtractPage(page model.FetchedPage) model.PageExtract {
	// 从 HTML 中抽取后续 checker 需要的页面信号。
	body := page.Body
	plainText := visibleText(body) //提取正文
	return model.PageExtract{
		URL:               page.URL,
		Title:             firstMatchText(titlePattern, body),
		MetaDescription:   metaContent(body, "description"),
		MetaKeywords:      metaContent(body, "keywords"),
		H1:                allHeadingText(h1Pattern, body),
		H2:                allHeadingText(h2Pattern, body),
		BodyText:          plainText,
		SemanticTagCounts: semanticTagCounts(body),
		JSONLDBlocks:      jsonLDBlocks(body),
		SchemaTypes:       schemaTypes(body),
		MicrodataTypes:    microdataTypes(body),
		RDFaTypes:         rdfaTypes(body),
	}
}

// 提取第一个匹配文本，返回单个字符串
func firstMatchText(pattern *regexp.Regexp, body string) string {
	// FindStringSubmatch 只找第一个匹配结果，返回切片中 match[0] 是完整匹配，match[1] 开始才是正则括号捕获到的内容。
	matches := pattern.FindStringSubmatch(body)
	if len(matches) < 2 {
		return ""
	}
	return cleanText(matches[1])
}

// 提取页面里所有匹配的标题文本
func allHeadingText(pattern *regexp.Regexp, body string) []string {
	var values []string
	// FindAllStringSubmatch 会返回“所有匹配结果”，每个匹配结果又是一个 []string：
	// match[0] 是完整标签片段，例如 <h2>产品服务</h2>；
	// match[1] 是第一个括号捕获组，例如 产品服务；
	// 第二个参数 -1 表示不限制匹配数量，找到多少返回多少。
	for _, match := range pattern.FindAllStringSubmatch(body, -1) {
		if len(match) > 1 {
			if text := cleanText(match[1]); text != "" {
				values = append(values, text)
			}
		}
	}
	return values
}

// 提取指定 name 的 meta content，返回单个字符串，例如 description 或 keywords 的 content 内容；没有匹配时返回空字符串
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

// parseAttrs 把 HTML 标签里的属性字符串解析成 map。
// 产出数据：map[属性名]属性值，例如 name=description、content=xxx；属性名统一转成小写。
func parseAttrs(raw string) map[string]string {
	attrs := map[string]string{}
	// attrPattern 有两个捕获组，所以正常匹配时：
	// match[0] 是完整属性片段，例如 content="官网介绍"；
	// match[1] 是属性名，例如 content；
	// match[2] 是属性值，例如 官网介绍。
	for _, match := range attrPattern.FindAllStringSubmatch(raw, -1) {
		if len(match) == 3 {
			attrs[strings.ToLower(match[1])] = html.UnescapeString(match[2])
		}
	}
	return attrs
}

// visibleText 从 HTML 中提取可读文本。
// 产出数据：去掉 script/style/HTML 标签后的文本，用于 QA 密度、品牌共现和 LLM 语义复核。
// 注意：这里是轻量文本抽取，不等同于浏览器真实 innerText，也不会识别 display:none。
func visibleText(body string) string {
	// 去掉 script/style/tag 后保留可见文本。
	withoutScripts := scriptBlockPattern.ReplaceAllString(body, " ")
	withoutStyles := styleBlockPattern.ReplaceAllString(withoutScripts, " ")
	withoutTags := tagPattern.ReplaceAllString(withoutStyles, " ")
	return cleanText(withoutTags)
}

// cleanText 清洗文本。
// 产出数据：解码 HTML 实体、去掉残留标签、压缩多余空白后的单行文本。
func cleanText(raw string) string {
	text := html.UnescapeString(tagPattern.ReplaceAllString(raw, " "))
	return strings.Join(strings.Fields(text), " ")
}

// 统计文本中的词/数字片段数量，相对参考，不是严格中文分词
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

// 统计某个 HTML 标签出现次数，整数，例如 script 数量、div 数量或 header/main/footer 数量。
func countTag(body, tag string) int {
	pattern := regexp.MustCompile(`(?i)<\s*` + regexp.QuoteMeta(tag) + `(\s|>|/)`)
	return len(pattern.FindAllString(body, -1))
}

// semanticTagCounts 统计常见语义化标签数量。
// 产出数据：map[tag]数量，例如 header/main/nav/section/article/footer 的出现次数，供语义化 HTML 报告使用。
func semanticTagCounts(body string) map[string]int {
	// 统计常见语义化标签数量。
	tags := []string{"header", "main", "nav", "section", "article", "footer"}
	counts := map[string]int{}
	for _, tag := range tags {
		counts[tag] = countTag(body, tag)
	}
	return counts
}

// jsonLDBlocks 提取所有 JSON-LD 原始内容块。
// 产出数据：字符串数组，每个元素是一个 <script type="application/ld+json"> 内部的 JSON 文本。
func jsonLDBlocks(body string) []string {
	// 提取 JSON-LD 原始块。
	var blocks []string
	// 这里使用 FindAllStringSubmatch 是因为一个页面可能有多个 JSON-LD script。
	// match[1] 对应 jsonLDPattern 中 (.*?) 捕获到的 JSON-LD 原文。
	for _, match := range jsonLDPattern.FindAllStringSubmatch(body, -1) {
		if len(match) > 1 {
			blocks = append(blocks, strings.TrimSpace(match[1]))
		}
	}
	return blocks
}

// schemaTypes 从 JSON-LD 中提取 Schema.org @type。
// 产出数据：去重后的类型数组，例如 Organization、Product、FAQPage，供 Schema.org 报告判断类型覆盖。
func schemaTypes(body string) []string {
	// 从 JSON-LD 中提取 @type。
	seen := map[string]bool{}
	var values []string
	typePattern := regexp.MustCompile(`(?is)"@type"\s*:\s*(?:"([^"]+)"|\[([^\]]+)\])`)
	stringPattern := regexp.MustCompile(`"([^"]+)"`)
	for _, block := range jsonLDBlocks(body) {
		// typePattern 支持两类 @type：
		// "@type": "Organization" 会落到 match[1]；
		// "@type": ["Organization", "WebSite"] 会落到 match[2]，再继续拆数组里的字符串。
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

// microdataTypes 提取 Microdata 的 itemtype。
// 产出数据：去重后的 itemtype 数组，例如 https://schema.org/Product。
func microdataTypes(body string) []string {
	// 提取 Microdata itemtype。
	return uniqueMatches(itemTypePattern, body)
}

// rdfaTypes 提取 RDFa 的 typeof/vocab。
// 产出数据：去重后的 RDFa 类型或词汇表数组。
func rdfaTypes(body string) []string {
	// 提取 RDFa typeof/vocab。
	return uniqueMatches(rdfaTypePattern, body)
}

// uniqueMatches 提取某个正则第一个捕获组的所有唯一值。
// 产出数据：去重后的字符串数组；Microdata、RDFa 等类型抽取会复用它。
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
