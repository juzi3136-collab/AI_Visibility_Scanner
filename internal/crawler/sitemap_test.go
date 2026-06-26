package crawler

import "testing"

func TestParseSitemapURLRecords(t *testing.T) {
	body := `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
<url>
<loc>https://www.shengyuansy.cn/</loc>
</url>
<url>
<loc>https://www.shengyuansy.cn/articles/hefei-stone-project-service-guide/</loc>
<lastmod>2026-06-09</lastmod>
</url>
</urlset>`

	records := parseSitemapURLRecords(body)
	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}
	if records[0].URL != "https://www.shengyuansy.cn/" {
		t.Fatalf("unexpected first URL: %q", records[0].URL)
	}
	if records[0].LastMod != "" {
		t.Fatalf("expected empty first lastmod, got %q", records[0].LastMod)
	}
	if records[1].URL != "https://www.shengyuansy.cn/articles/hefei-stone-project-service-guide/" {
		t.Fatalf("unexpected second URL: %q", records[1].URL)
	}
	if records[1].LastMod != "2026-06-09" {
		t.Fatalf("unexpected second lastmod: %q", records[1].LastMod)
	}
}
