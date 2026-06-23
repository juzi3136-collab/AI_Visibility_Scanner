package checker

import (
	"fmt"

	"AI_Visibility_Scanner/internal/model"
)

func AnalyzeRendering(comparison model.RenderingComparison) model.ReportItem {
	if comparisonHasData(comparison) {
		return analyzeRenderingComparison(comparison)
	}

	result := "浏览器 JS 开/关对比未完成，无法判断 CSR/SSR。"
	if comparison.Error != "" {
		result = result + " 失败原因：" + comparison.Error
	}
	return model.ReportItem{
		ID:             "csr_ssr_detection",
		Name:           "客户端渲染 CSR vs 服务端渲染 SSR 检测",
		Score:          0,
		Result:         result,
		Recommendation: "确认服务器环境可启动 Chrome/Chromium，或检查目标站点是否阻断无头浏览器访问后重新扫描。",
	}
}

func analyzeRenderingComparison(comparison model.RenderingComparison) model.ReportItem {
	score := 88
	result := fmt.Sprintf(
		"禁用 JS 后仍保留主要 HTML 内容，JS 开启 HTML %d 字节，禁用 JS HTML %d 字节，HTML 保留率 %.0f%%，正文保留率 %.0f%%，对 AI crawler 较友好。",
		comparison.JSEnabled.HTMLBytes,
		comparison.JSDisabled.HTMLBytes,
		comparison.HTMLRetentionRatio*100,
		comparison.TextRetentionRatio*100,
	)
	recommendation := "保持核心正文、标题和结构化数据在禁用 JS 时仍可读取。"

	if isLikelyCSR(comparison) {
		score = 30
		result = fmt.Sprintf(
			"禁用 JS 后页面正文几乎为空，JS 开启 HTML %d 字节、正文 %d 字节，禁用 JS HTML %d 字节、正文 %d 字节，倾向 Vue/React 等纯客户端动态渲染。",
			comparison.JSEnabled.HTMLBytes,
			comparison.JSEnabled.TextBytes,
			comparison.JSDisabled.HTMLBytes,
			comparison.JSDisabled.TextBytes,
		)
		recommendation = "为核心页面启用 SSR、SSG 或预渲染，确保禁用 JS 时仍能返回主要正文、H1/H2、产品信息和结构化数据。"
	} else if isPartialCSR(comparison) {
		score = 65
		result = fmt.Sprintf(
			"禁用 JS 后只保留部分页面内容，JS 开启 HTML %d 字节，禁用 JS HTML %d 字节，HTML 保留率 %.0f%%，正文保留率 %.0f%%，存在局部 CSR 风险。",
			comparison.JSEnabled.HTMLBytes,
			comparison.JSDisabled.HTMLBytes,
			comparison.HTMLRetentionRatio*100,
			comparison.TextRetentionRatio*100,
		)
		recommendation = "提高服务端首屏 HTML 输出比例，将品牌介绍、产品说明和核心导航放入 SSR/SSG 或预渲染结果。"
	}

	return model.ReportItem{
		ID:             "csr_ssr_detection",
		Name:           "客户端渲染 CSR vs 服务端渲染 SSR 检测",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	}
}

func comparisonHasData(comparison model.RenderingComparison) bool {
	return comparison.JSEnabled.HTMLBytes > 0 && comparison.JSDisabled.HTMLBytes > 0
}

func isLikelyCSR(comparison model.RenderingComparison) bool {
	enabledText := comparison.JSEnabled.TextBytes
	disabledText := comparison.JSDisabled.TextBytes
	return enabledText >= 200 &&
		(comparison.JSDisabled.WordCount < 30 || disabledText < 200) &&
		comparison.TextRetentionRatio < 0.15
}

func isPartialCSR(comparison model.RenderingComparison) bool {
	return comparison.JSEnabled.TextBytes >= 500 &&
		(comparison.TextRetentionRatio < 0.5 || comparison.HTMLRetentionRatio < 0.6)
}
