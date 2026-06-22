package checker

import (
	"AI_Visibility_Scanner/internal/model"
)

func AnalyzeRendering(extracts []model.PageExtract) model.ReportItem {
	if len(extracts) == 0 {
		return model.ReportItem{
			ID:             "csr_ssr_detection",
			Name:           "客户端渲染 CSR vs 服务端渲染 SSR 检测",
			Score:          0,
			Result:         "没有可用页面，无法判断 CSR/SSR。",
			Recommendation: "确认首页可访问后重新扫描。",
		}
	}

	homepage := extracts[0]
	textRatio := 0.0
	if homepage.HTMLBytes > 0 {
		textRatio = float64(homepage.TextBytes) / float64(homepage.HTMLBytes)
	}

	renderMode := "likely_ssr"
	if homepage.WordCount < 80 || (homepage.ScriptCount >= 25 && textRatio < 0.02) {
		renderMode = "likely_csr"
	} else if homepage.WordCount < 180 || textRatio < 0.03 {
		renderMode = "partial_ssr"
	}

	score := 88
	result := "静态 HTML 中可见文本量较充足，倾向 SSR/SSG，对 AI crawler 较友好。"
	recommendation := "保持关键正文、标题和结构化数据在首屏 HTML 中直接可见。"
	if renderMode == "likely_csr" {
		score = 30
		result = "静态 HTML 文本量偏低且脚本占比较高，倾向 CSR，AI crawler 可能难以读取正文。"
		recommendation = "为核心页面启用 SSR/SSG 或预渲染，确保禁用 JS 时仍能看到主要内容。"
	} else if renderMode == "partial_ssr" {
		score = 65
		result = "静态 HTML 有部分内容，但文本占比偏低，存在局部 CSR 风险。"
		recommendation = "提高服务端输出的正文、H1/H2、摘要和产品信息比例。"
	}

	return model.ReportItem{
		ID:             "csr_ssr_detection",
		Name:           "客户端渲染 CSR vs 服务端渲染 SSR 检测",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	}
}

func RenderingMode(extract model.PageExtract) string {
	// 给报告页面分析复用的渲染模式判断。
	textRatio := 0.0
	if extract.HTMLBytes > 0 {
		textRatio = float64(extract.TextBytes) / float64(extract.HTMLBytes)
	}
	if extract.WordCount < 80 || (extract.ScriptCount >= 25 && textRatio < 0.02) {
		return "likely_csr"
	}
	if extract.WordCount < 180 || textRatio < 0.03 {
		return "partial_ssr"
	}
	return "likely_ssr"
}
