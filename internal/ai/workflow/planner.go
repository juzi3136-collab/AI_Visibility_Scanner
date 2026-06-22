package workflow

import "AI_Visibility_Scanner/internal/model"

type Plan struct {
	Steps []model.ScanStep // 扫描步骤列表
}

type Planner struct{} // 生成扫描计划

func NewPlanner() Planner {
	return Planner{}
}

func (Planner) BuildPlan(_ model.ScanRequest) Plan {
	// 当前是固定流水线，后续可根据请求类型裁剪步骤。
	return Plan{
		Steps: []model.ScanStep{
			model.StepValidateURL,
			model.StepFetchRobots,
			model.StepFetchSitemap,
			model.StepDiscoverPages,
			model.StepFetchPages,
			model.StepExtractPages,
			model.StepAnalyzeCrawlability,
			model.StepAnalyzeReadability,
			model.StepAnalyzeContentQuality,
			model.StepOptionalLLMEvaluation,
			model.StepScoring,
			model.StepBuildReport,
		},
	}
}
