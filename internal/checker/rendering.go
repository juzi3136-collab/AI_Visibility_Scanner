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
		Recommendation: "请确认运行环境可启动 Chrome/Chromium，目标站点未阻断无头浏览器访问，并检查页面是否存在长连接、慢资源或安全策略导致渲染超时；修复后重新扫描，避免仅凭静态 HTML 大小判断 CSR/SSR。",
	}
}

func analyzeRenderingComparison(comparison model.RenderingComparison) model.ReportItem {
	htmlRetention := formatRetentionText("HTML 保留率", comparison.HTMLRetentionRatio)
	textRetention := formatRetentionText("正文保留率", comparison.TextRetentionRatio)
	score := 88
	result := fmt.Sprintf(
		"禁用 JavaScript 后仍保留主要可读正文，%s，%s。JS 开启 HTML %d 字节、正文 %d 字节；禁用 JS HTML %d 字节、正文 %d 字节。说明页面核心信息可在无脚本环境下直接读取，通常属于 SSR/SSG、传统服务端输出或具备良好预渲染能力的页面，对 AI crawler、搜索引擎抓取和 RAG 语料抽取较友好。",
		textRetention,
		htmlRetention,
		comparison.JSEnabled.HTMLBytes,
		comparison.JSEnabled.TextBytes,
		comparison.JSDisabled.HTMLBytes,
		comparison.JSDisabled.TextBytes,
	)
	recommendation := "继续确保首页和核心落地页的标题、正文摘要、产品/服务说明、导航链接、Meta 信息与 Schema.org 结构化数据在初始 HTML 中可获取；新增交互模块时避免将关键内容完全依赖客户端接口渲染，并定期用禁用 JavaScript 的方式回归验证。"

	if isLikelyCSR(comparison) {
		score = 30
		result = fmt.Sprintf(
			"禁用 JavaScript 后页面可读正文大幅缺失，%s，%s。JS 开启 HTML %d 字节、正文 %d 字节；禁用 JS HTML %d 字节、正文 %d 字节。说明页面核心内容高度依赖 Vue/React 等客户端渲染或前端接口加载，无脚本环境下 AI crawler 可能只能看到应用容器、脚本资源或少量提示文本，难以抽取品牌、产品、FAQ 和正文语义。",
			textRetention,
			htmlRetention,
			comparison.JSEnabled.HTMLBytes,
			comparison.JSEnabled.TextBytes,
			comparison.JSDisabled.HTMLBytes,
			comparison.JSDisabled.TextBytes,
		)
		recommendation = "建议对首页、产品页、解决方案页和 FAQ/文档等核心页面启用 SSR、SSG 或预渲染，将 H1/H2、品牌介绍、产品价值、核心正文和结构化数据直接输出到初始 HTML；客户端渲染可继续用于交互增强，但不应承担关键内容的唯一输出路径。"
	} else if isPartialCSR(comparison) {
		score = 65
		result = fmt.Sprintf(
			"禁用 JavaScript 后仍可读取部分正文，但内容保留不完整，%s，%s。JS 开启 HTML %d 字节、正文 %d 字节；禁用 JS HTML %d 字节、正文 %d 字节。说明页面可能存在局部 CSR、异步接口加载或首屏外内容延迟注入，AI crawler 在无脚本环境下可能遗漏部分产品说明、案例、FAQ 或长正文内容。",
			textRetention,
			htmlRetention,
			comparison.JSEnabled.HTMLBytes,
			comparison.JSEnabled.TextBytes,
			comparison.JSDisabled.HTMLBytes,
			comparison.JSDisabled.TextBytes,
		)
		recommendation = "建议优先梳理首屏和核心转化内容，将品牌定位、产品说明、场景描述、FAQ 摘要和内部链接前置到服务端输出；对必须异步加载的模块提供 noscript、SSR/SSG 或预渲染兜底，并用禁用 JavaScript 抽检确认 AI crawler 能读取主要语义。"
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

func formatRetentionText(label string, ratio float64) string {
	if ratio <= 0 {
		return label + " 0%"
	}
	if ratio > 1 {
		return label + "约 100%"
	}
	return fmt.Sprintf("%s %.0f%%", label, ratio*100)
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
