package crawler

import (
	"encoding/json"
	"strings"
	"unicode"

	"AI_Visibility_Scanner/internal/model"

	"golang.org/x/net/html"
)

var semanticTags = []string{"header", "main", "nav", "section", "article", "footer"}

// htmlAccumulator 保存一次 DOM 遍历期间逐步收集到的页面信号。
// extract 是最终要返回给后续 checker/evaluator 的结构化结果；
// microdataSeen 和 rdfaSeen 用来避免同一个结构化类型被重复加入切片；
// textBuilder 逐步拼接可见文本，遍历结束后统一清洗成 BodyText。
type htmlAccumulator struct {
	extract       model.PageExtract
	microdataSeen map[string]bool
	rdfaSeen      map[string]bool
	textBuilder   strings.Builder
}

// ExtractPage 把一次页面抓取结果转换成 PageExtract 结构体。
func ExtractPage(page model.FetchedPage) model.PageExtract {
	extract := parseHTMLExtract(page.Body)
	extract.URL = page.URL
	return extract
}

func parseHTMLExtract(body string) model.PageExtract {
	extract := emptyPageExtract() //把原始 HTML 解析成节点树
	if strings.TrimSpace(body) == "" {
		return extract
	}

	// html.Parse 接收 io.Reader；strings.NewReader 把 body 字符串包装成 reader。
	// 返回的 doc 是 DocumentNode 根节点，后续通过 FirstChild/NextSibling 递归遍历整棵 HTML 树。
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return extract
	}

	acc := newHTMLAccumulator()
	acc.walk(doc, false)
	// 正文文本在遍历时只做追加，结束后统一压缩空白，避免每个文本节点都重复清洗。
	acc.extract.BodyText = cleanText(acc.textBuilder.String())
	acc.extract.SchemaTypes = schemaTypesFromJSONLD(acc.extract.JSONLDBlocks)
	acc.extract.FAQPairs = faqPairsFromJSONLD(acc.extract.JSONLDBlocks)
	acc.extract.FAQPairs = append(acc.extract.FAQPairs, faqPairsFromDetails(doc)...)
	acc.extract.FAQPairs = uniqueFAQPairs(markFAQVisibility(acc.extract.FAQPairs, acc.extract.BodyText))
	acc.extract.QAEvidenceSnippets = qaEvidenceSnippets(acc.extract.FAQPairs)
	return acc.extract
}

// emptyPageExtract 初始化默认结果，保证 SemanticTagCounts 对关注的语义标签都有稳定的 key。
func emptyPageExtract() model.PageExtract {
	counts := make(map[string]int, len(semanticTags))
	for _, tag := range semanticTags {
		counts[tag] = 0
	}
	return model.PageExtract{
		SemanticTagCounts: counts,
	}
}

// newHTMLAccumulator 创建一次页面解析过程的累加器。
func newHTMLAccumulator() *htmlAccumulator {
	return &htmlAccumulator{
		extract:       emptyPageExtract(),
		microdataSeen: map[string]bool{},
		rdfaSeen:      map[string]bool{},
	}
}

// walk 深度优先遍历 HTML 节点树。
// hidden 表示当前节点是否处在 script/style/noscript/template 等不可见文本区域内；
// 该状态会传给子节点，确保这些子树里的 JS/CSS/模板文本不会进入 BodyText。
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
		// x/net/html 已经处理 HTML 实体，TextNode.Data 中的 &nbsp; 等会变成对应字符。
		acc.textBuilder.WriteByte(' ')
		acc.textBuilder.WriteString(n.Data)
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		acc.walk(c, hidden)
	}
}

// collectElement 处理元素节点上的结构化信号，例如 title/meta/heading/JSON-LD/语义标签/微数据。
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

	// 语义标签计数供 semantic_html checker 计算页面结构化程度。
	for _, semanticTag := range semanticTags {
		if tag == semanticTag {
			acc.extract.SemanticTagCounts[semanticTag]++
			break
		}
	}

	// Microdata 使用 itemtype；RDFa 主要从 typeof/vocab 提取。各自独立去重。
	acc.addUnique(attrs["itemtype"], acc.microdataSeen, &acc.extract.MicrodataTypes)
	acc.addUnique(attrs["typeof"], acc.rdfaSeen, &acc.extract.RDFaTypes)
	acc.addUnique(attrs["vocab"], acc.rdfaSeen, &acc.extract.RDFaTypes)
}

// collectMeta 只收集当前报告链路需要的 name=description/keywords。
// 如果页面存在多个同名 meta，保留第一个，贴近浏览器和 SEO 工具常见处理方式。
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

// addUnique 把非空 value 加入结果切片，并用 seen map 保持稳定顺序下的去重。
func (acc *htmlAccumulator) addUnique(value string, seen map[string]bool, values *[]string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	if !seen[value] {
		seen[value] = true
		*values = append(*values, value)
	}
}

// nodeAttrs 把 html.Node.Attr 转成小写 key 的 map，方便按 HTML 属性名读取。
func nodeAttrs(n *html.Node) map[string]string {
	attrs := make(map[string]string, len(n.Attr))
	for _, attr := range n.Attr {
		attrs[strings.ToLower(attr.Key)] = attr.Val
	}
	return attrs
}

// nodeText 抽取某个节点子树下的可见文本，适合 title/h1/h2 这类可能包含内联标签的内容。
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

// nodeRawText 抽取节点子树里的原始文本，不做 cleanText。
// JSON-LD script 内部可能依赖换行和引号结构，保留原样再交给 JSON parser 处理。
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

// isJSONLDScript 判断 script 是否为 application/ld+json。
// 兼容带 charset 等参数的 type，例如 application/ld+json; charset=utf-8。
func isJSONLDScript(attrs map[string]string) bool {
	contentType := strings.ToLower(strings.TrimSpace(attrs["type"]))
	if idx := strings.Index(contentType, ";"); idx >= 0 {
		contentType = strings.TrimSpace(contentType[:idx])
	}
	return contentType == "application/ld+json"
}

// skipsVisibleText 判断某类元素的子树是否不应进入可见正文。
func skipsVisibleText(tag string) bool {
	switch tag {
	case "script", "style", "noscript", "template":
		return true
	default:
		return false
	}
}

// visibleText 从 HTML 中提取可读文本，供渲染对比链路统计正文保留率。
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

// schemaTypesFromJSONLD 从所有 JSON-LD 块中递归提取 @type。
// 相比正则，JSON 解析可以支持 @graph、数组类型和嵌套对象。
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

// collectSchemaTypes 遍历任意 JSON 值，遇到对象里的 @type 时交给 addSchemaType 处理。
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

// addSchemaType 支持 "@type": "Product" 和 "@type": ["Product", "FAQPage"] 两种常见写法。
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

func faqPairsFromJSONLD(blocks []string) []model.FAQPair {
	var pairs []model.FAQPair
	for _, block := range blocks {
		var data any
		if err := json.Unmarshal([]byte(block), &data); err != nil {
			continue
		}
		collectJSONLDFAQPairs(data, &pairs)
	}
	return uniqueFAQPairs(pairs)
}

func collectJSONLDFAQPairs(data any, pairs *[]model.FAQPair) {
	switch value := data.(type) {
	case map[string]any:
		if jsonLDTypeMatches(value["@type"], "Question") {
			if pair, ok := faqPairFromJSONLDQuestion(value); ok {
				*pairs = append(*pairs, pair)
			}
		}
		for _, item := range value {
			collectJSONLDFAQPairs(item, pairs)
		}
	case []any:
		for _, item := range value {
			collectJSONLDFAQPairs(item, pairs)
		}
	}
}

func faqPairFromJSONLDQuestion(question map[string]any) (model.FAQPair, bool) {
	name := cleanText(jsonLDString(question["name"]))
	answer := cleanText(jsonLDAnswerText(question["acceptedAnswer"]))
	if name == "" || answer == "" {
		return model.FAQPair{}, false
	}
	return model.FAQPair{
		Question: name,
		Answer:   answer,
		Source:   "jsonld",
	}, true
}

func jsonLDAnswerText(data any) string {
	switch value := data.(type) {
	case map[string]any:
		if text := jsonLDString(value["text"]); text != "" {
			return text
		}
		return jsonLDString(value["name"])
	case []any:
		var values []string
		for _, item := range value {
			if text := jsonLDAnswerText(item); strings.TrimSpace(text) != "" {
				values = append(values, text)
			}
		}
		return strings.Join(values, " ")
	case string:
		return value
	default:
		return ""
	}
}

func jsonLDString(data any) string {
	switch value := data.(type) {
	case string:
		return value
	case []any:
		var values []string
		for _, item := range value {
			if text := jsonLDString(item); strings.TrimSpace(text) != "" {
				values = append(values, text)
			}
		}
		return strings.Join(values, " ")
	default:
		return ""
	}
}

func jsonLDTypeMatches(data any, target string) bool {
	switch value := data.(type) {
	case string:
		return schemaTypeName(value) == target
	case []any:
		for _, item := range value {
			if jsonLDTypeMatches(item, target) {
				return true
			}
		}
	}
	return false
}

func schemaTypeName(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "schema:")
	value = strings.TrimSuffix(value, "/")
	if idx := strings.LastIndex(value, "/"); idx >= 0 {
		value = value[idx+1:]
	}
	if idx := strings.LastIndex(value, "#"); idx >= 0 {
		value = value[idx+1:]
	}
	return strings.TrimSpace(value)
}

func faqPairsFromDetails(doc *html.Node) []model.FAQPair {
	var pairs []model.FAQPair
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node == nil {
			return
		}
		if node.Type == html.ElementNode && strings.EqualFold(node.Data, "details") {
			if pair, ok := faqPairFromDetailsNode(node); ok {
				pairs = append(pairs, pair)
			}
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return uniqueFAQPairs(pairs)
}

func faqPairFromDetailsNode(details *html.Node) (model.FAQPair, bool) {
	var summary *html.Node
	for c := details.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && strings.EqualFold(c.Data, "summary") {
			summary = c
			break
		}
	}
	if summary == nil {
		return model.FAQPair{}, false
	}
	question := nodeText(summary, true)
	answer := detailsAnswerText(details, summary)
	if question == "" || answer == "" {
		return model.FAQPair{}, false
	}
	return model.FAQPair{
		Question: question,
		Answer:   answer,
		Source:   "details",
	}, true
}

func detailsAnswerText(details *html.Node, summary *html.Node) string {
	var parts []string
	for c := details.FirstChild; c != nil; c = c.NextSibling {
		if c == summary {
			continue
		}
		if text := nodeText(c, true); text != "" {
			parts = append(parts, text)
		}
	}
	return cleanText(strings.Join(parts, " "))
}

func markFAQVisibility(pairs []model.FAQPair, bodyText string) []model.FAQPair {
	body := normalizeEvidenceText(bodyText)
	for i := range pairs {
		question := normalizeEvidenceText(pairs[i].Question)
		answer := normalizeEvidenceText(answerVisibilitySample(pairs[i].Answer))
		pairs[i].VisibleInBody = question != "" && answer != "" &&
			strings.Contains(body, question) &&
			strings.Contains(body, answer)
	}
	return pairs
}

func answerVisibilitySample(answer string) string {
	runes := []rune(answer)
	if len(runes) > 80 {
		return string(runes[:80])
	}
	return answer
}

func normalizeEvidenceText(text string) string {
	var builder strings.Builder
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

func uniqueFAQPairs(pairs []model.FAQPair) []model.FAQPair {
	seen := map[string]bool{}
	results := make([]model.FAQPair, 0, len(pairs))
	for _, pair := range pairs {
		pair.Question = cleanText(pair.Question)
		pair.Answer = cleanText(pair.Answer)
		pair.Source = strings.TrimSpace(pair.Source)
		if pair.Question == "" || pair.Answer == "" {
			continue
		}
		key := strings.ToLower(pair.Source) + "\x00" + normalizeEvidenceText(pair.Question) + "\x00" + normalizeEvidenceText(pair.Answer)
		if seen[key] {
			continue
		}
		seen[key] = true
		results = append(results, pair)
	}
	return results
}

func qaEvidenceSnippets(pairs []model.FAQPair) []string {
	const maxSnippets = 5
	snippets := make([]string, 0, minInt(len(pairs), maxSnippets))
	for _, pair := range pairs {
		snippet := cleanText(pair.Question + " " + pair.Answer)
		if snippet == "" {
			continue
		}
		snippets = append(snippets, truncateRunes(snippet, 260))
		if len(snippets) >= maxSnippets {
			break
		}
	}
	return snippets
}

func truncateRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}
