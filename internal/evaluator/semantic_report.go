package evaluator

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"AI_Visibility_Scanner/internal/model"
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
	BrandProductCooccurrence semanticReportItem `json:"brand_product_cooccurrence"`
}

type semanticReportItem struct {
	Score          int    `json:"score"`
	Result         string `json:"result"`
	Recommendation string `json:"recommendation"`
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
	if err := validateSemanticItem("brand_product_cooccurrence", parsed.BrandProductCooccurrence); err != nil {
		return nil, err
	}

	return []model.ReportItem{
		mergeSemanticReport(input, "tdk_alignment", "TDK 匹配度", parsed.TDKAlignment),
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
	return `你是一个网站 AI 可见性语义报告助手。你只判断两个需要语义理解的报告项：TDK匹配度、品牌词与产品词共现率。只能使用用户提供的 structured_results，不允许编造外部事实。必须输出严格 JSON object，不要输出 Markdown。`
}

func semanticUserPrompt(payloadJSON string) string {
	return fmt.Sprintf(`请基于 structured_results 更新两个报告项：

1. tdk_alignment：判断首页 title、description、keywords 是否符合公司/品牌定位，是否能让 AI 正确理解网站主体。
2. brand_product_cooccurrence：抽取品牌词和产品/服务词，判断它们是否在正文中形成清晰实体绑定。

要求：
- score 必须是 0 到 100 的整数。
- result 和 recommendation 使用中文。
- 只能基于 structured_results 中能看到的信息判断。
- 如果证据不足，不要强行给高分。

输出 JSON schema：
{
  "tdk_alignment": {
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

func semanticPayload(input SemanticReportInput) map[string]any {
	return map[string]any{
		"website": map[string]any{
			"domain":       input.Domain,
			"company_name": input.CompanyName,
		},
		"base_reports":        input.BaseReports,
		"tdk_signal":          semanticTDKSignal(input),
		"cooccurrence_signal": semanticCooccurrenceSignal(input),
		"page_samples":        semanticPageSamples(input.PageExtracts),
	}
}

func semanticTDKSignal(input SemanticReportInput) map[string]any {
	if len(input.PageExtracts) == 0 {
		return map[string]any{"page_available": false}
	}
	home := input.PageExtracts[0]
	return map[string]any{
		"page_available":       true,
		"url":                  home.URL,
		"title":                home.Title,
		"description":          home.MetaDescription,
		"keywords":             home.MetaKeywords,
		"title_length":         utf8.RuneCountInString(home.Title),
		"description_length":   utf8.RuneCountInString(home.MetaDescription),
		"title_contains_brand": titleContainsBrand(home.Title, input.CompanyName),
	}
}

func semanticCooccurrenceSignal(input SemanticReportInput) map[string]any {
	return map[string]any{
		"pages_scanned": len(input.PageExtracts),
		"company_name":  input.CompanyName,
		"base_report":   reportByID(input.BaseReports, "brand_product_cooccurrence"),
	}
}

func semanticPageSamples(extracts []model.PageExtract) []map[string]any {
	results := make([]map[string]any, 0, minInt(len(extracts), 5))
	for _, extract := range extracts {
		results = append(results, map[string]any{
			"url":              extract.URL,
			"title":            extract.Title,
			"meta_description": extract.MetaDescription,
			"h1":               firstStrings(extract.H1, 3),
			"h2":               firstStrings(extract.H2, 5),
			"body_text_sample": truncateString(extract.BodyText, 900),
		})
		if len(results) >= 5 {
			break
		}
	}
	return results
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
