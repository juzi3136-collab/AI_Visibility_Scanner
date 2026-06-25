package crawler

import (
	"encoding/json"
	"strings"
	"unicode"

	"AI_Visibility_Scanner/internal/model"

	"golang.org/x/net/html"
)

var semanticTags = []string{"header", "main", "nav", "section", "article", "footer"}

type htmlAccumulator struct {
	extract     model.PageExtract
	seen        map[string]map[string]bool
	textBuilder strings.Builder
}

// ExtractPage 把一次页面抓取结果转换成 PageExtract 结构体。
func ExtractPage(page model.FetchedPage) model.PageExtract {
	extract := parseHTMLExtract(page.Body)
	extract.URL = page.URL
	return extract
}

// 11
func parseHTMLExtract(body string) model.PageExtract {
	extract := emptyPageExtract()
	if strings.TrimSpace(body) == "" {
		return extract
	}
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return extract
	}

	acc := newHTMLAccumulator()
	acc.walk(doc, false)
	acc.extract.BodyText = cleanText(acc.textBuilder.String())
	acc.extract.SchemaTypes = schemaTypesFromJSONLD(acc.extract.JSONLDBlocks)
	return acc.extract
}

func emptyPageExtract() model.PageExtract {
	counts := make(map[string]int, len(semanticTags))
	for _, tag := range semanticTags {
		counts[tag] = 0
	}
	return model.PageExtract{
		SemanticTagCounts: counts,
	}
}

func newHTMLAccumulator() *htmlAccumulator {
	return &htmlAccumulator{
		extract: emptyPageExtract(),
		seen: map[string]map[string]bool{
			"microdata": {},
			"rdfa":      {},
		},
	}
}

func (acc *htmlAccumulator) walk(n *html.Node, hidden bool) {
	if n == nil {
		return
	}

	if n.Type == html.ElementNode {
		tag := strings.ToLower(n.Data)
		attrs := nodeAttrs(n)
		hidden = hidden || skipsVisibleText(tag)

		acc.collectElement(tag, attrs, n)
	}

	if n.Type == html.TextNode && !hidden {
		acc.textBuilder.WriteByte(' ')
		acc.textBuilder.WriteString(n.Data)
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		acc.walk(c, hidden)
	}
}

func (acc *htmlAccumulator) collectElement(tag string, attrs map[string]string, n *html.Node) {
	switch tag {
	case "title":
		if acc.extract.Title == "" {
			acc.extract.Title = nodeText(n, true)
		}
	case "meta":
		acc.collectMeta(attrs)
	case "h1":
		if text := nodeText(n, true); text != "" {
			acc.extract.H1 = append(acc.extract.H1, text)
		}
	case "h2":
		if text := nodeText(n, true); text != "" {
			acc.extract.H2 = append(acc.extract.H2, text)
		}
	case "script":
		if isJSONLDScript(attrs) {
			if block := strings.TrimSpace(nodeRawText(n)); block != "" {
				acc.extract.JSONLDBlocks = append(acc.extract.JSONLDBlocks, block)
			}
		}
	}

	for _, semanticTag := range semanticTags {
		if tag == semanticTag {
			acc.extract.SemanticTagCounts[semanticTag]++
			break
		}
	}

	acc.addUnique("microdata", attrs["itemtype"], &acc.extract.MicrodataTypes)
	acc.addUnique("rdfa", attrs["typeof"], &acc.extract.RDFaTypes)
	acc.addUnique("rdfa", attrs["vocab"], &acc.extract.RDFaTypes)
}

func (acc *htmlAccumulator) collectMeta(attrs map[string]string) {
	name := strings.ToLower(strings.TrimSpace(attrs["name"]))
	switch name {
	case "description":
		if acc.extract.MetaDescription == "" {
			acc.extract.MetaDescription = strings.TrimSpace(attrs["content"])
		}
	case "keywords":
		if acc.extract.MetaKeywords == "" {
			acc.extract.MetaKeywords = strings.TrimSpace(attrs["content"])
		}
	}
}

func (acc *htmlAccumulator) addUnique(bucket, value string, values *[]string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	if !acc.seen[bucket][value] {
		acc.seen[bucket][value] = true
		*values = append(*values, value)
	}
}

func nodeAttrs(n *html.Node) map[string]string {
	attrs := make(map[string]string, len(n.Attr))
	for _, attr := range n.Attr {
		attrs[strings.ToLower(attr.Key)] = attr.Val
	}
	return attrs
}

func nodeText(n *html.Node, skipHidden bool) string {
	var builder strings.Builder
	var walk func(*html.Node, bool)
	walk = func(node *html.Node, hidden bool) {
		if node == nil {
			return
		}
		if node.Type == html.ElementNode && skipHidden {
			hidden = hidden || skipsVisibleText(strings.ToLower(node.Data))
		}
		if node.Type == html.TextNode && !hidden {
			builder.WriteByte(' ')
			builder.WriteString(node.Data)
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c, hidden)
		}
	}
	walk(n, false)
	return cleanText(builder.String())
}

func nodeRawText(n *html.Node) string {
	var builder strings.Builder
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node == nil {
			return
		}
		if node.Type == html.TextNode {
			builder.WriteString(node.Data)
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return builder.String()
}

func isJSONLDScript(attrs map[string]string) bool {
	contentType := strings.ToLower(strings.TrimSpace(attrs["type"]))
	if idx := strings.Index(contentType, ";"); idx >= 0 {
		contentType = strings.TrimSpace(contentType[:idx])
	}
	return contentType == "application/ld+json"
}

func skipsVisibleText(tag string) bool {
	switch tag {
	case "script", "style", "noscript", "template":
		return true
	default:
		return false
	}
}

// visibleText 从 HTML 中提取可读文本。
func visibleText(body string) string {
	return parseHTMLExtract(body).BodyText
}

// cleanText 清洗文本，压缩多余空白后的单行文本。
func cleanText(raw string) string {
	return strings.Join(strings.Fields(raw), " ")
}

// countWords 统计文本中的词/数字片段数量，相对参考，不是严格中文分词。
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

func schemaTypesFromJSONLD(blocks []string) []string {
	seen := map[string]bool{}
	var values []string
	for _, block := range blocks {
		var data any
		if err := json.Unmarshal([]byte(block), &data); err != nil {
			continue
		}
		collectSchemaTypes(data, seen, &values)
	}
	return values
}

func collectSchemaTypes(data any, seen map[string]bool, values *[]string) {
	switch value := data.(type) {
	case map[string]any:
		for key, item := range value {
			if key == "@type" {
				addSchemaType(item, seen, values)
				continue
			}
			collectSchemaTypes(item, seen, values)
		}
	case []any:
		for _, item := range value {
			collectSchemaTypes(item, seen, values)
		}
	}
}

func addSchemaType(data any, seen map[string]bool, values *[]string) {
	switch value := data.(type) {
	case string:
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] {
			seen[value] = true
			*values = append(*values, value)
		}
	case []any:
		for _, item := range value {
			addSchemaType(item, seen, values)
		}
	}
}
