package evaluator

import (
	"AI_Visibility_Scanner/internal/model"
)

func PendingDimensionScores() map[string]model.DimensionScore {
	return map[string]model.DimensionScore{
		string(model.CategoryCrawlabilityAndAIProtocols): {
			Score:  0,
			Weight: 35,
			Level:  "pending",
		},
		string(model.CategoryAIReadabilityAndStructure): {
			Score:  0,
			Weight: 35,
			Level:  "pending",
		},
		string(model.CategoryContentQualityAndEntity): {
			Score:  0,
			Weight: 30,
			Level:  "pending",
		},
	}
}

func OverallScore(scores map[string]model.DimensionScore) int {
	// 总分按维度权重加权，pending 维度不参与计算。
	totalWeight := 0
	total := 0
	for _, score := range scores {
		if score.Level == "pending" {
			continue
		}
		total += score.Score * score.Weight
		totalWeight += score.Weight
	}
	if totalWeight == 0 {
		return 0
	}
	return total / totalWeight
}

func Grade(score int) string {
	// 将百分制分数映射到等级。
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	default:
		return "F"
	}
}

func VisibilityLevel(score int) string {
	// 将总分映射到可见性水平。
	switch {
	case score >= 80:
		return "high"
	case score >= 60:
		return "medium"
	default:
		return "low"
	}
}
