package checker

import (
	"strings"
	"testing"
	"time"

	"AI_Visibility_Scanner/internal/model"
)

func TestAnalyzeContentHubScoresRecentSitemapUpdatesHigh(t *testing.T) {
	report := AnalyzeContentHub(nil, model.SitemapResult{
		URLRecords: []model.SitemapURLRecord{
			{
				URL:     "https://example.com/articles/current-guide/",
				LastMod: time.Now().AddDate(0, 0, -7).Format("2006-01-02"),
			},
		},
	}, []string{"https://example.com/articles/"})

	if report.Score < 68 {
		t.Fatalf("expected recent content hub update to keep passing score, got %d", report.Score)
	}
	if !strings.Contains(report.Result, "15 天内有更新") {
		t.Fatalf("expected recent update message, got %q", report.Result)
	}
}

func TestAnalyzeContentHubScoresOneMonthAsPassing(t *testing.T) {
	report := AnalyzeContentHub(nil, model.SitemapResult{
		URLRecords: []model.SitemapURLRecord{
			{
				URL:     "https://example.com/articles/current-guide/",
				LastMod: time.Now().AddDate(0, 0, -20).Format("2006-01-02"),
			},
		},
	}, []string{"https://example.com/articles/"})

	if report.Score != 65 {
		t.Fatalf("expected one-month freshness score 65, got %d", report.Score)
	}
	if !strings.Contains(report.Result, "约一个月内有更新") {
		t.Fatalf("expected one-month update message, got %q", report.Result)
	}
}

func TestAnalyzeContentHubScoresMissingLastmodLow(t *testing.T) {
	report := AnalyzeContentHub(nil, model.SitemapResult{
		URLRecords: []model.SitemapURLRecord{
			{URL: "https://example.com/articles/current-guide/"},
		},
	}, []string{"https://example.com/articles/"})

	if report.Score != 35 {
		t.Fatalf("expected missing lastmod low score, got %d", report.Score)
	}
	if !strings.Contains(report.Result, "未监测到语料中心的更新") {
		t.Fatalf("expected missing update message, got %q", report.Result)
	}
}

func TestAnalyzeContentHubScoresOverTwoMonthsLow(t *testing.T) {
	report := AnalyzeContentHub(nil, model.SitemapResult{
		URLRecords: []model.SitemapURLRecord{
			{
				URL:     "https://example.com/articles/old-guide/",
				LastMod: time.Now().AddDate(0, 0, -75).Format("2006-01-02"),
			},
		},
	}, []string{"https://example.com/articles/"})

	if report.Score != 25 {
		t.Fatalf("expected over-two-month freshness score 25, got %d", report.Score)
	}
	if !strings.Contains(report.Result, "已超过两个月未更新") {
		t.Fatalf("expected stale update message, got %q", report.Result)
	}
}
