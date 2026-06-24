package checker

import (
	"fmt"
	"strings"

	"AI_Visibility_Scanner/internal/model"
)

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
	coreTags := []string{"header", "main", "footer"}
	for _, tag := range coreTags {
		if home.SemanticTagCounts[tag] == 0 {
			missing = append(missing, tag)
		}
	}

	presentTags := presentSemanticTags(home.SemanticTagCounts, coreTags)
	structureSummary := fmt.Sprintf(
		"首页检测到 H1 %d 个、H2 %d 个；核心语义标签覆盖情况：已包含 %s，缺失 %s。",
		len(home.H1),
		len(home.H2),
		joinOrNone(presentTags),
		joinOrNone(missing),
	)

	score := 90
	result := structureSummary + " 页面已具备较清晰的语义骨架，AI crawler 可以通过 H1/H2 和 header/main/footer 判断首页主题、主体内容与页脚信息，页面层级对文本切块和主题识别较友好。"
	recommendation := "建议继续保持唯一且明确的 H1，用 H2 承接业务板块、产品服务、案例、FAQ 等核心内容区块，并使用 header/main/footer/section/article 组织页面区域；新增模块时避免只用 div 堆叠视觉布局，确保重要标题和正文能在 HTML 结构中被稳定识别。"
	if len(home.H1) == 0 || len(missing) >= 2 {
		score = 35
		result = structureSummary + " 首页缺少 H1 或多个核心语义标签，页面虽然可能能被用户视觉识别，但对 AI crawler 来说缺少稳定的语义骨架。缺少 H1 会削弱页面主主题识别，缺少 header/main/footer 会让导航、主体内容和站点辅助信息边界不清，影响后续文本切块、摘要生成和实体关系判断。"
		recommendation = "建议优先补充唯一 H1，并让 H1 直接表达品牌或页面核心定位；使用 header 承载 Logo 与主导航，main 包裹页面主体内容，footer 承载联系方式、备案、版权和辅助链接；核心业务模块使用 section/article 分区，并用 H2/H3 表达层级，避免主要内容只依赖无语义 div 或图片呈现。"
	} else if len(missing) > 0 || len(home.H2) == 0 {
		score = 70
		result = structureSummary + " 首页语义结构基本可读，但核心语义标签或二级标题仍不完整。AI crawler 可以识别页面主标题和部分区域，但对业务板块、产品服务、案例内容或 FAQ 的层级理解还不够稳定，容易把导航、正文和辅助信息混在一起处理。"
		recommendation = "建议补齐缺失的核心语义标签，并用 H2/H3 明确表达内容层级：H2 用于业务板块、产品服务、工程案例、新闻资讯、常见问题等一级内容区，H3 用于每个板块下的具体能力、场景或条目；同时使用 section/article 包裹独立内容块，让 AI crawler 更容易按主题切分页面并建立页面大纲。"
	}

	return model.ReportItem{
		ID:             "semantic_html_structure",
		Name:           "语义化 HTML 标签分析",
		Score:          score,
		Result:         result,
		Recommendation: recommendation,
	}
}

func presentSemanticTags(counts map[string]int, coreTags []string) []string {
	var present []string
	for _, tag := range coreTags {
		if counts[tag] > 0 {
			present = append(present, tag)
		}
	}
	return present
}

func joinOrNone(values []string) string {
	if len(values) == 0 {
		return "无"
	}
	return strings.Join(values, "、")
}
