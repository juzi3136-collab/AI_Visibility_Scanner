package evaluator

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

type SemanticDiagnosticsInput struct {
	Domain       string
	CompanyName  string
	Diagnostics  []model.DiagnosticResult
	PageExtracts []model.PageExtract
	LLM          JSONCompleter
	LLMModel     string
}

type semanticDiagnosticsResponse struct {
	TDKAlignment             semanticDiagnosticItem `json:"tdk_alignment"`
	BrandProductCooccurrence semanticDiagnosticItem `json:"brand_product_cooccurrence"`
}

type semanticDiagnosticItem struct {
	Status         string   `json:"status"`
	Severity       string   `json:"severity"`
	Score          int      `json:"score"`
	Description    string   `json:"description"`
	Recommendation string   `json:"recommendation"`
	Evidence       []string `json:"evidence"`
	BrandTerms     []string `json:"brand_terms,omitempty"`
	ProductTerms   []string `json:"product_terms,omitempty"`
}

func AnalyzeSemanticDiagnosticsWithLLM(ctx context.Context, input SemanticDiagnosticsInput) ([]model.DiagnosticResult, error) {
	if input.LLM == nil {
		return nil, fmt.Errorf("LLM 客户端为空")
	}

	payload := semanticPayload(input)
	payloadJSON, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, err
	}

	content, err := input.LLM.CompleteJSON(ctx, semanticSystemPrompt(), semanticUserPrompt(string(payloadJSON)))
	if err != nil {
		return nil, err
	}

	var parsed semanticDiagnosticsResponse
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil, fmt.Errorf("LLM 语义诊断 JSON 格式无效：%w；原始内容=%s", err, content)
	}
	if err := validateSemanticItem("tdk_alignment", parsed.TDKAlignment); err != nil {
		return nil, err
	}
	if err := validateSemanticItem("brand_product_cooccurrence", parsed.BrandProductCooccurrence); err != nil {
		return nil, err
	}

	results := []model.DiagnosticResult{
		mergeSemanticDiagnostic(input, "tdk_alignment", parsed.TDKAlignment, content),
		mergeSemanticDiagnostic(input, "brand_product_cooccurrence", parsed.BrandProductCooccurrence, content),
	}
	return results, nil
}

func validateSemanticItem(id string, item semanticDiagnosticItem) error {
	if strings.TrimSpace(item.Status) == "" {
		return fmt.Errorf("LLM 未返回 %s.status", id)
	}
	if strings.TrimSpace(item.Description) == "" {
		return fmt.Errorf("LLM 未返回 %s.description", id)
	}
	if item.Score < 0 || item.Score > 100 {
		return fmt.Errorf("LLM 返回的 %s.score 超出 0-100 范围", id)
	}
	return nil
}

func semanticSystemPrompt() string {
	return `你是一个网站 AI 可见性语义诊断助手。你只判断两个需要语义理解的诊断项：TDK匹配度、品牌词与产品词共现率。只能使用用户提供的 structured_results，不允许编造外部事实。必须输出严格 JSON object，不要输出 Markdown。`
}

func semanticUserPrompt(payloadJSON string) string {
	return fmt.Sprintf(`请基于 structured_results 判断两个诊断项：

1. tdk_alignment：判断首页 title、description、keywords 是否符合公司/品牌定位，是否能让 AI 正确理解网站主体。
2. brand_product_cooccurrence：抽取品牌词和产品/服务词，判断它们是否在正文中形成清晰实体绑定。

字段说明：
- website.domain：网站域名。
- website.company_name：用户传入公司/品牌名，可能为空。
- tdk_signal：代码抽取的首页 TDK 事实。
- cooccurrence_signal：代码统计的初步共现事实。
- page_samples：页面标题、H1/H2、正文样本，用于辅助语义判断。

要求：
- status 只能是 "pass"、"warning"、"fail"。
- severity 只能是 "low"、"medium"、"high"。
- score 必须是 0 到 100 的整数。
- 所有自然语言字段使用中文。
- evidence 必须引用 structured_results 中能看到的字段。
- 如果证据不足，给 warning 或 fail，不要强行给高分。

输出 JSON schema：
{
  "tdk_alignment": {
    "status": "pass|warning|fail",
    "severity": "low|medium|high",
    "score": 0,
    "description": "诊断说明",
    "recommendation": "优化建议",
    "evidence": ["证据"]
  },
  "brand_product_cooccurrence": {
    "status": "pass|warning|fail",
    "severity": "low|medium|high",
    "score": 0,
    "description": "诊断说明",
    "recommendation": "优化建议",
    "evidence": ["证据"],
    "brand_terms": ["LLM识别出的品牌词"],
    "product_terms": ["LLM识别出的产品/服务词"]
  }
}

structured_results:
%s`, payloadJSON)
}

func semanticPayload(input SemanticDiagnosticsInput) map[string]any {
	return map[string]any{
		"website": map[string]any{
			"domain":       input.Domain,
			"company_name": input.CompanyName,
		},
		"tdk_signal":          diagnosticDataByID(input.Diagnostics, "tdk_alignment"),
		"cooccurrence_signal": diagnosticDataByID(input.Diagnostics, "brand_product_cooccurrence"),
		"page_samples":        semanticPageSamples(input.PageExtracts),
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

func mergeSemanticDiagnostic(input SemanticDiagnosticsInput, id string, item semanticDiagnosticItem, rawResponse string) model.DiagnosticResult {
	base := diagnosticByID(input.Diagnostics, id)
	score := clampScore(item.Score)
	if score == 0 {
		score = fallbackScore(item.Status)
	}
	status := model.DiagnosticStatus(normalizeStatus(item.Status))
	severity := normalizeSeverity(item.Severity)
	if strings.TrimSpace(item.Description) == "" {
		item.Description = base.Description
	}
	if strings.TrimSpace(item.Recommendation) == "" {
		item.Recommendation = base.Recommendation
	}

	data := copyData(base.Data)
	data["judgement_source"] = "llm"
	data["llm_model"] = input.LLMModel
	data["llm_raw_response"] = rawResponse
	if len(item.BrandTerms) > 0 {
		data["llm_brand_terms"] = item.BrandTerms
	}
	if len(item.ProductTerms) > 0 {
		data["llm_product_terms"] = item.ProductTerms
	}

	evidence := make([]model.Evidence, 0, len(item.Evidence))
	for _, snippet := range item.Evidence {
		snippet = strings.TrimSpace(snippet)
		if snippet != "" {
			evidence = append(evidence, model.Evidence{Snippet: snippet})
		}
	}

	base.Status = status
	base.Severity = severity
	base.Score = &score
	base.Description = item.Description
	base.Recommendation = item.Recommendation
	base.Evidence = evidence
	base.Data = data
	return base
}

func diagnosticByID(diagnostics []model.DiagnosticResult, id string) model.DiagnosticResult {
	for _, diagnostic := range diagnostics {
		if diagnostic.ID == id {
			return diagnostic
		}
	}
	return model.DiagnosticResult{
		ID:       id,
		Status:   model.DiagnosticSkipped,
		Severity: "info",
		Data:     map[string]any{},
	}
}

func diagnosticDataByID(diagnostics []model.DiagnosticResult, id string) map[string]any {
	return copyData(diagnosticByID(diagnostics, id).Data)
}

func copyData(data map[string]any) map[string]any {
	copied := map[string]any{}
	for key, value := range data {
		copied[key] = value
	}
	return copied
}

func fallbackScore(status string) int {
	switch normalizeStatus(status) {
	case "pass":
		return 85
	case "fail":
		return 35
	default:
		return 65
	}
}
