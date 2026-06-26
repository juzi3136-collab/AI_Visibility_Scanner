package evaluator

import (
	"encoding/json"
	"strings"
	"testing"

	"AI_Visibility_Scanner/internal/model"
)

func TestSemanticPayloadUsesReadableEvidenceFieldNames(t *testing.T) {
	payload := semanticPayload(SemanticReportInput{
		Domain:      "example.com",
		CompanyName: "Example",
		PageExtracts: []model.PageExtract{
			{
				URL:             "https://example.com/",
				Title:           "Example Stone",
				MetaDescription: "Example stone supplier",
				MetaKeywords:    "stone, marble",
				BodyText:        "Home page content",
			},
			{
				URL:         "https://example.com/support/faq",
				Title:       "常见问题",
				H1:          []string{"石材问答"},
				SchemaTypes: []string{"FAQPage"},
				BodyText:    "问：花岗岩和大理石有什么区别？答：花岗岩更耐磨，大理石纹理更丰富。",
			},
		},
	})

	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{
		`"homepage_tdk"`,
		`"meta_description"`,
		`"meta_keywords"`,
		`"qa_evidence"`,
		`"faq_related_pages"`,
		`"faq_pair_count"`,
		`"visible_faq_pair_count"`,
		`"schema_faq_pair_count"`,
		`"visible_body_text_sample"`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("payload JSON = %s, want field %s", text, want)
		}
	}
	if strings.Contains(text, `"tdk_signal"`) || strings.Contains(text, `"body_text_sample"`) {
		t.Fatalf("payload JSON = %s, should use the clearer field names", text)
	}
}

func TestSemanticPageSamplesPrioritizeFAQRelatedPages(t *testing.T) {
	extracts := []model.PageExtract{
		{URL: "https://example.com/", Title: "Home"},
		{URL: "https://example.com/a", Title: "A"},
		{URL: "https://example.com/b", Title: "B"},
		{URL: "https://example.com/c", Title: "C"},
		{URL: "https://example.com/d", Title: "D"},
		{
			URL:            "https://example.com/stone-question",
			Title:          "石材问答",
			MicrodataTypes: []string{"https://schema.org/FAQPage"},
			BodyText:       "问：如何选择石材？答：根据使用场景选择。",
		},
	}

	samples := semanticPageSamples(extracts)
	if len(samples) != semanticPageSampleLimit {
		t.Fatalf("len(samples) = %d, want %d", len(samples), semanticPageSampleLimit)
	}
	if samples[0].URL != "https://example.com/" {
		t.Fatalf("first sample URL = %s, want homepage", samples[0].URL)
	}
	foundFAQ := false
	for _, sample := range samples {
		if sample.URL == "https://example.com/stone-question" {
			foundFAQ = true
			break
		}
	}
	if !foundFAQ {
		t.Fatalf("samples = %#v, want FAQ-related page to be prioritized", samples)
	}
}

func TestSemanticQAEvidenceDetectsFAQPageAcrossSchemaSources(t *testing.T) {
	evidence := semanticQAEvidenceFor(SemanticReportInput{
		PageExtracts: []model.PageExtract{
			{URL: "https://example.com/", RDFaTypes: []string{"schema:FAQPage"}},
		},
	})

	if !evidence.FAQSchemaDetected {
		t.Fatal("FAQSchemaDetected = false, want true")
	}
	if len(evidence.FAQRelatedPages) != 1 {
		t.Fatalf("len(FAQRelatedPages) = %d, want 1", len(evidence.FAQRelatedPages))
	}
}

func TestSemanticQAEvidenceIncludesFAQPairCountsAndSamples(t *testing.T) {
	evidence := semanticQAEvidenceFor(SemanticReportInput{
		PageExtracts: []model.PageExtract{
			{
				URL:         "https://example.com/",
				SchemaTypes: []string{"FAQPage", "Question", "Answer"},
				FAQPairs: []model.FAQPair{
					{
						Question:      "花岗岩和大理石有什么区别？",
						Answer:        "花岗岩更硬、更耐磨。",
						Source:        "jsonld",
						VisibleInBody: true,
					},
					{
						Question: "厨房台面选什么材料？",
						Answer:   "可以选择花岗岩或石英石。",
						Source:   "jsonld",
					},
					{
						Question:      "大理石需要密封吗？",
						Answer:        "需要定期密封。",
						Source:        "details",
						VisibleInBody: true,
					},
				},
				QAEvidenceSnippets: []string{
					"常见问题 花岗岩和大理石有什么区别？ 花岗岩更硬、更耐磨。",
				},
			},
		},
	})

	if evidence.FAQPairCount != 3 {
		t.Fatalf("FAQPairCount = %d, want 3", evidence.FAQPairCount)
	}
	if evidence.VisibleFAQPairCount != 2 {
		t.Fatalf("VisibleFAQPairCount = %d, want 2", evidence.VisibleFAQPairCount)
	}
	if evidence.SchemaFAQPairCount != 2 {
		t.Fatalf("SchemaFAQPairCount = %d, want 2", evidence.SchemaFAQPairCount)
	}
	if evidence.SchemaOnlyFAQPairCount != 1 {
		t.Fatalf("SchemaOnlyFAQPairCount = %d, want 1", evidence.SchemaOnlyFAQPairCount)
	}
	if len(evidence.FAQRelatedPages) != 1 {
		t.Fatalf("len(FAQRelatedPages) = %d, want 1", len(evidence.FAQRelatedPages))
	}
	page := evidence.FAQRelatedPages[0]
	if len(page.FAQPairs) != 3 {
		t.Fatalf("len(page.FAQPairs) = %d, want 3", len(page.FAQPairs))
	}
	if len(page.QAEvidenceSnippets) != 1 {
		t.Fatalf("len(page.QAEvidenceSnippets) = %d, want 1", len(page.QAEvidenceSnippets))
	}
}
