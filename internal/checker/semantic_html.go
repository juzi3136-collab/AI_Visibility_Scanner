package checker

import "AI_Visibility_Scanner/internal/model"

func AnalyzeSemanticHTML(extracts []model.PageExtract) model.ReportItem {
	if len(extracts) == 0 {
		return model.ReportItem{
			ID:             "semantic_html_structure",
			Name:           "语义化 HTML 标签分析",
			Score:          0,
			Result:         "没有可用页面，无法分析语义化 HTML。",
			Recommendation: "确认首页可访问后重新扫描。",
		}
	}

	home := extracts[0]
	missing := []string{}
	for _, tag := range []string{"header", "main", "footer"} {
		if home.SemanticTagCounts[tag] == 0 {
			missing = append(missing, tag)
		}
	}

	score := 90
	result := "首页包含核心语义标签和标题结构。"
	recommendation := "继续保持 header/main/footer、H1/H2 和内容区块语义清晰。"
	if len(home.H1) == 0 || len(missing) >= 2 {
		score = 35
		result = "首页缺少 H1 或多个核心语义标签，AI 理解页面层级会受影响。"
		recommendation = "补充唯一 H1，并使用 header/main/footer/section/article 组织页面结构。"
	} else if len(missing) > 0 || len(home.H2) == 0 {
		score = 70
		result = "首页语义结构基本可读，但核心标签或二级标题不完整。"
		recommendation = "补齐缺失的核心语义标签，并用 H2/H3 表达内容层级。"
	}

	return model.ReportItem{
		ID:             "semantic_html_structure",
		Name:           "语义化 HTML 标签分析",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	}
}
