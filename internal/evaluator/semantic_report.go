package evaluator

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"AI_Visibility_Scanner/internal/model"
)

const (
	semanticPageSampleLimit = 5
	qaEvidencePageLimit     = 5
	headingSampleLimit      = 5
	schemaTypeSampleLimit   = 8
	bodyTextSampleLimit     = 900
	qaTextSampleLimit       = 2200
)

type SemanticReportInput struct {
	Domain       string
	CompanyName  string
	BaseReports  []model.ReportItem
	PageExtracts []model.PageExtract
	LLM          JSONCompleter
}

type semanticReportResponse struct {
	TDKAlignment             semanticReportItem `json:"tdk_alignment"`
	QAFormatDensity          semanticReportItem `json:"qa_format_density"`
	BrandProductCooccurrence semanticReportItem `json:"brand_product_cooccurrence"`
}

type semanticReportItem struct {
	Score          int    `json:"score"`
	Result         string `json:"result"`
	Recommendation string `json:"recommendation"`
}

type semanticPayloadData struct {
	Website              semanticWebsite              `json:"website"`
	BaseReports          []model.ReportItem           `json:"base_reports"`
	HomepageTDK          semanticTDKEvidence          `json:"homepage_tdk"`
	QAEvidence           semanticQAEvidence           `json:"qa_evidence"`
	CooccurrenceEvidence semanticCooccurrenceEvidence `json:"cooccurrence_evidence"`
	PageSamples          []semanticPageSample         `json:"page_samples"`
}

type semanticWebsite struct {
	Domain      string `json:"domain"`
	CompanyName string `json:"company_name"`
}

type semanticTDKEvidence struct {
	PageAvailable            bool   `json:"page_available"`
	URL                      string `json:"url,omitempty"`
	Title                    string `json:"title,omitempty"`
	MetaDescription          string `json:"meta_description,omitempty"`
	MetaKeywords             string `json:"meta_keywords,omitempty"`
	TitleLength              int    `json:"title_length"`
	MetaDescriptionLength    int    `json:"meta_description_length"`
	TitleContainsCompanyName bool   `json:"title_contains_company_name"`
}

type semanticQAEvidence struct {
	PagesScanned      int                      `json:"pages_scanned"`
	JudgementNote     string                   `json:"judgement_note"`
	FAQSchemaDetected bool                     `json:"faq_schema_detected"`
	FAQRelatedPages   []semanticQAPageEvidence `json:"faq_related_pages"`
}

type semanticQAPageEvidence struct {
	URL                   string   `json:"url"`
	Title                 string   `json:"title,omitempty"`
	H1                    []string `json:"h1,omitempty"`
	H2                    []string `json:"h2,omitempty"`
	SchemaTypes           []string `json:"schema_types,omitempty"`
	MicrodataTypes        []string `json:"microdata_types,omitempty"`
	RDFaTypes             []string `json:"rdfa_types,omitempty"`
	VisibleBodyTextSample string   `json:"visible_body_text_sample,omitempty"`
}

type semanticCooccurrenceEvidence struct {
	PagesScanned int              `json:"pages_scanned"`
	CompanyName  string           `json:"company_name"`
	BaseReport   model.ReportItem `json:"base_report"`
}

type semanticPageSample struct {
	URL                   string   `json:"url"`
	Title                 string   `json:"title,omitempty"`
	MetaDescription       string   `json:"meta_description,omitempty"`
	H1                    []string `json:"h1,omitempty"`
	H2                    []string `json:"h2,omitempty"`
	SchemaTypes           []string `json:"schema_types,omitempty"`
	MicrodataTypes        []string `json:"microdata_types,omitempty"`
	RDFaTypes             []string `json:"rdfa_types,omitempty"`
	VisibleBodyTextSample string   `json:"visible_body_text_sample,omitempty"`
}

func AnalyzeSemanticReportsWithLLM(ctx context.Context, input SemanticReportInput) ([]model.ReportItem, error) {
	if input.LLM == nil {
		return nil, fmt.Errorf("LLM 客户端为空")
	}

	payloadJSON, err := json.MarshalIndent(semanticPayload(input), "", "  ")
	if err != nil {
		return nil, err
	}

	content, err := input.LLM.CompleteJSON(ctx, semanticSystemPrompt(), semanticUserPrompt(string(payloadJSON)))
	if err != nil {
		return nil, err
	}

	var parsed semanticReportResponse
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil, fmt.Errorf("LLM 语义报告 JSON 格式无效：%w；原始内容=%s", err, content)
	}
	if err := validateSemanticItem("tdk_alignment", parsed.TDKAlignment); err != nil {
		return nil, err
	}
	if err := validateSemanticItem("qa_format_density", parsed.QAFormatDensity); err != nil {
		return nil, err
	}
	if err := validateSemanticItem("brand_product_cooccurrence", parsed.BrandProductCooccurrence); err != nil {
		return nil, err
	}

	return []model.ReportItem{
		mergeSemanticReport(input, "tdk_alignment", "TDK 匹配度", parsed.TDKAlignment),
		mergeSemanticReport(input, "qa_format_density", "QA 格式密度", parsed.QAFormatDensity),
		mergeSemanticReport(input, "brand_product_cooccurrence", "品牌词与产品词共现率", parsed.BrandProductCooccurrence),
	}, nil
}

func validateSemanticItem(id string, item semanticReportItem) error {
	if item.Score < 0 || item.Score > 100 {
		return fmt.Errorf("LLM 返回的 %s.score 超出 0-100 范围", id)
	}
	if strings.TrimSpace(item.Result) == "" {
		return fmt.Errorf("LLM 未返回 %s.result", id)
	}
	return nil
}

func semanticSystemPrompt() string {
	return `你是一个网站 AI 可见性语义报告助手。你只判断三个需要语义理解的报告项：TDK匹配度、QA格式密度、品牌词与产品词共现率。只能使用用户提供的 structured_results，不允许编造外部事实。必须输出严格 JSON object，不要输出 Markdown。`
}

func semanticUserPrompt(payloadJSON string) string {
	return fmt.Sprintf(`请基于 structured_results 更新三个报告项：

1. tdk_alignment：判断首页 title、description、keywords 是否符合公司/品牌定位，是否能让 AI 正确理解网站主体。
2. qa_format_density：判断页面是否存在真实 FAQ/问答内容，问题与答案是否成对出现，是否覆盖用户常见搜索问题，FAQPage Schema 是否与可见问答内容一致。
3. brand_product_cooccurrence：抽取品牌词和产品/服务词，判断它们是否在正文中形成清晰实体绑定。

要求：
- score 必须是 0 到 100 的整数。
- result 和 recommendation 使用中文。
- 只能基于 structured_results 中能看到的信息判断。
- 如果证据不足，不要强行给高分。
- QA 判断不能只凭 URL 或单个 FAQ 关键词给高分；需要结合正文样本、标题、Schema 类型和问答语义判断。

输出 JSON schema：
{
  "tdk_alignment": {
    "score": 0,
    "result": "诊断结果",
    "recommendation": "优化建议"
  },
  "qa_format_density": {
    "score": 0,
    "result": "诊断结果",
    "recommendation": "优化建议"
  },
  "brand_product_cooccurrence": {
    "score": 0,
    "result": "诊断结果",
    "recommendation": "优化建议"
  }
}

structured_results:
%s`, payloadJSON)
}

func semanticPayload(input SemanticReportInput) semanticPayloadData {
	return semanticPayloadData{
		Website:              semanticWebsite{Domain: input.Domain, CompanyName: input.CompanyName},
		BaseReports:          input.BaseReports,
		HomepageTDK:          semanticTDKEvidenceFor(input),
		QAEvidence:           semanticQAEvidenceFor(input),
		CooccurrenceEvidence: semanticCooccurrenceEvidenceFor(input),
		PageSamples:          semanticPageSamples(input.PageExtracts),
	}
}

func semanticTDKEvidenceFor(input SemanticReportInput) semanticTDKEvidence {
	if len(input.PageExtracts) == 0 {
		return semanticTDKEvidence{PageAvailable: false}
	}
	home := input.PageExtracts[0]
	return semanticTDKEvidence{
		PageAvailable:            true,
		URL:                      home.URL,
		Title:                    home.Title,
		MetaDescription:          home.MetaDescription,
		MetaKeywords:             home.MetaKeywords,
		TitleLength:              utf8.RuneCountInString(home.Title),
		MetaDescriptionLength:    utf8.RuneCountInString(home.MetaDescription),
		TitleContainsCompanyName: titleContainsBrand(home.Title, input.CompanyName),
	}
}

func semanticQAEvidenceFor(input SemanticReportInput) semanticQAEvidence {
	evidence := semanticQAEvidence{
		PagesScanned:  len(input.PageExtracts),
		JudgementNote: "QA 格式密度由 LLM 基于标题、Schema 类型、疑似 FAQ 页面正文样本和通用页面样本直接判断；本地不做规则评分。",
	}
	for _, extract := range input.PageExtracts {
		if hasFAQSchemaType(extract) {
			evidence.FAQSchemaDetected = true
		}
		if !isFAQRelatedPage(extract) {
			continue
		}
		evidence.FAQRelatedPages = append(evidence.FAQRelatedPages, semanticQAPageEvidence{
			URL:                   extract.URL,
			Title:                 extract.Title,
			H1:                    firstStrings(extract.H1, headingSampleLimit),
			H2:                    firstStrings(extract.H2, headingSampleLimit),
			SchemaTypes:           firstStrings(extract.SchemaTypes, schemaTypeSampleLimit),
			MicrodataTypes:        firstStrings(extract.MicrodataTypes, schemaTypeSampleLimit),
			RDFaTypes:             firstStrings(extract.RDFaTypes, schemaTypeSampleLimit),
			VisibleBodyTextSample: truncateString(extract.BodyText, qaTextSampleLimit),
		})
		if len(evidence.FAQRelatedPages) >= qaEvidencePageLimit {
			break
		}
	}
	return evidence
}

func semanticCooccurrenceEvidenceFor(input SemanticReportInput) semanticCooccurrenceEvidence {
	return semanticCooccurrenceEvidence{
		PagesScanned: len(input.PageExtracts),
		CompanyName:  input.CompanyName,
		BaseReport:   reportByID(input.BaseReports, "brand_product_cooccurrence"),
	}
}

func semanticPageSamples(extracts []model.PageExtract) []semanticPageSample {
	prioritized := prioritizeSemanticSamples(extracts)
	results := make([]semanticPageSample, 0, minInt(len(prioritized), semanticPageSampleLimit))
	for _, extract := range prioritized {
		results = append(results, semanticPageSample{
			URL:                   extract.URL,
			Title:                 extract.Title,
			MetaDescription:       extract.MetaDescription,
			H1:                    firstStrings(extract.H1, 3),
			H2:                    firstStrings(extract.H2, headingSampleLimit),
			SchemaTypes:           firstStrings(extract.SchemaTypes, schemaTypeSampleLimit),
			MicrodataTypes:        firstStrings(extract.MicrodataTypes, schemaTypeSampleLimit),
			RDFaTypes:             firstStrings(extract.RDFaTypes, schemaTypeSampleLimit),
			VisibleBodyTextSample: truncateString(extract.BodyText, bodyTextSampleLimit),
		})
		if len(results) >= semanticPageSampleLimit {
			break
		}
	}
	return results
}

func prioritizeSemanticSamples(extracts []model.PageExtract) []model.PageExtract {
	if len(extracts) == 0 {
		return nil
	}
	results := make([]model.PageExtract, 0, len(extracts))
	used := map[int]bool{}
	add := func(index int) {
		if index < 0 || index >= len(extracts) || used[index] {
			return
		}
		used[index] = true
		results = append(results, extracts[index])
	}

	add(0)
	for i, extract := range extracts {
		if isFAQRelatedPage(extract) {
			add(i)
		}
	}
	for i := range extracts {
		add(i)
	}
	return results
}

func isFAQRelatedPage(extract model.PageExtract) bool {
	if hasFAQSchemaType(extract) {
		return true
	}
	text := strings.Join([]string{
		extract.URL,
		extract.Title,
		strings.Join(extract.H1, " "),
		strings.Join(extract.H2, " "),
		extract.BodyText,
	}, " ")
	return containsAnyFold(text, []string{
		"faq",
		"frequently asked",
		"help",
		"support",
		"question",
		"answer",
		"常见问题",
		"问答",
		"帮助",
		"问题",
	})
}

func hasFAQSchemaType(extract model.PageExtract) bool {
	return hasSchemaType(extract.SchemaTypes, "FAQPage") ||
		hasSchemaType(extract.MicrodataTypes, "FAQPage") ||
		hasSchemaType(extract.RDFaTypes, "FAQPage")
}

func hasSchemaType(values []string, target string) bool {
	for _, value := range values {
		if strings.EqualFold(normalizeSemanticSchemaType(value), target) {
			return true
		}
	}
	return false
}

func normalizeSemanticSchemaType(value string) string {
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

func containsAnyFold(text string, needles []string) bool {
	text = strings.ToLower(text)
	for _, needle := range needles {
		if strings.Contains(text, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func mergeSemanticReport(input SemanticReportInput, id string, fallbackName string, item semanticReportItem) model.ReportItem {
	base := reportByID(input.BaseReports, id)
	name := strings.TrimSpace(base.Name)
	if name == "" {
		name = fallbackName
	}
	recommendation := strings.TrimSpace(item.Recommendation)
	if recommendation == "" {
		recommendation = base.Recommendation
	}
	return model.ReportItem{
		ID:             id,
		Name:           name,
		Score:          clampScore(item.Score),
		Result:         strings.TrimSpace(item.Result),
		Recommendation: recommendation,
	}
}

func reportByID(reports []model.ReportItem, id string) model.ReportItem {
	for _, report := range reports {
		if report.ID == id {
			return report
		}
	}
	return model.ReportItem{ID: id}
}

func titleContainsBrand(title string, companyName string) bool {
	companyName = strings.TrimSpace(companyName)
	if companyName == "" {
		return true
	}
	return strings.Contains(strings.ToLower(title), strings.ToLower(companyName))
}
