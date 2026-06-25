package crawler

import (
	"strings"
	"testing"

	"AI_Visibility_Scanner/internal/model"
)

func TestExtractPageUsesHTMLParserForStructuredFields(t *testing.T) {
	page := model.FetchedPage{
		URL: "https://example.com/",
		Body: `<!doctype html>
<html>
<head>
  <title> Example Title </title>
  <meta content="AI visibility scanner" name="description">
  <meta NAME=keywords CONTENT='ai, visibility'>
  <script type="application/ld+json">
    {
      "@context": "https://schema.org",
      "@graph": [
        {"@type": "Organization"},
        {"@type": ["WebSite", "FAQPage"]}
      ]
    }
  </script>
</head>
<body>
  <header>Header text</header>
  <main itemtype="https://schema.org/Product">
    <h1>Primary <span>Heading</span></h1>
    <h2>Section <em>One</em></h2>
    <section typeof="Product">
      <style>.hidden { color: red; }</style>
      <script>var ignored = "not visible";</script>
      <p>Visible&nbsp;text</p>
    </section>
    <article vocab="https://schema.org/">Article text</article>
  </main>
  <footer>Footer text</footer>
</body>
</html>`,
	}

	extract := ExtractPage(page)

	if extract.Title != "Example Title" {
		t.Fatalf("Title = %q, want %q", extract.Title, "Example Title")
	}
	if extract.MetaDescription != "AI visibility scanner" {
		t.Fatalf("MetaDescription = %q", extract.MetaDescription)
	}
	if extract.MetaKeywords != "ai, visibility" {
		t.Fatalf("MetaKeywords = %q", extract.MetaKeywords)
	}
	assertStrings(t, "H1", extract.H1, []string{"Primary Heading"})
	assertStrings(t, "H2", extract.H2, []string{"Section One"})
	assertStrings(t, "SchemaTypes", extract.SchemaTypes, []string{"Organization", "WebSite", "FAQPage"})
	assertStrings(t, "MicrodataTypes", extract.MicrodataTypes, []string{"https://schema.org/Product"})
	assertStrings(t, "RDFaTypes", extract.RDFaTypes, []string{"Product", "https://schema.org/"})

	if len(extract.JSONLDBlocks) != 1 {
		t.Fatalf("len(JSONLDBlocks) = %d, want 1", len(extract.JSONLDBlocks))
	}
	if extract.SemanticTagCounts["header"] != 1 ||
		extract.SemanticTagCounts["main"] != 1 ||
		extract.SemanticTagCounts["section"] != 1 ||
		extract.SemanticTagCounts["article"] != 1 ||
		extract.SemanticTagCounts["footer"] != 1 {
		t.Fatalf("SemanticTagCounts = %#v", extract.SemanticTagCounts)
	}
	if strings.Contains(extract.BodyText, "ignored") || strings.Contains(extract.BodyText, "hidden") {
		t.Fatalf("BodyText should skip script/style text, got %q", extract.BodyText)
	}
	if !strings.Contains(extract.BodyText, "Visible") || !strings.Contains(extract.BodyText, "Article text") {
		t.Fatalf("BodyText missing visible content, got %q", extract.BodyText)
	}
}

func TestVisibleTextFallsBackToEmptyOnBlankHTML(t *testing.T) {
	if got := visibleText("   "); got != "" {
		t.Fatalf("visibleText(blank) = %q, want empty", got)
	}
}

func assertStrings(t *testing.T, name string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %#v, want %#v", name, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s = %#v, want %#v", name, got, want)
		}
	}
}
