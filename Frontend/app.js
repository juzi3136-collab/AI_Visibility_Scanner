const state = {
  report: null,
  recentTargets: JSON.parse(localStorage.getItem("ai_visibility_recent_targets") || "[]"),
};

const els = {
  form: document.querySelector("#scanForm"),
  websiteUrl: document.querySelector("#websiteUrl"),
  companyName: document.querySelector("#companyName"),
  maxPages: document.querySelector("#maxPages"),
  apiBaseUrl: document.querySelector("#apiBaseUrl"),
  scanButton: document.querySelector("#scanButton"),
  healthButton: document.querySelector("#healthButton"),
  apiStatusDot: document.querySelector("#apiStatusDot"),
  apiStatusText: document.querySelector("#apiStatusText"),
  loadingStrip: document.querySelector("#loadingStrip"),
  errorBox: document.querySelector("#errorBox"),
  reportTitle: document.querySelector("#reportTitle"),
  reportSubtitle: document.querySelector("#reportSubtitle"),
  reportMeta: document.querySelector("#reportMeta"),
  overallScore: document.querySelector("#overallScore"),
  overallGrade: document.querySelector("#overallGrade"),
  scoreRing: document.querySelector("#scoreRing"),
  visibilityLevel: document.querySelector("#visibilityLevel"),
  oneSentence: document.querySelector("#oneSentence"),
  metricStrip: document.querySelector("#metricStrip"),
  strengthList: document.querySelector("#strengthList"),
  riskList: document.querySelector("#riskList"),
  strengthCount: document.querySelector("#strengthCount"),
  riskCount: document.querySelector("#riskCount"),
  technicalChecks: document.querySelector("#technicalChecks"),
  diagnosticList: document.querySelector("#diagnosticList"),
  diagnosticCount: document.querySelector("#diagnosticCount"),
  recommendationList: document.querySelector("#recommendationList"),
  recommendationCount: document.querySelector("#recommendationCount"),
  recentTargets: document.querySelector("#recentTargets"),
  recentCount: document.querySelector("#recentCount"),
};

renderRecentTargets();
checkHealth();

els.form.addEventListener("submit", async (event) => {
  event.preventDefault();
  await runScan();
});

els.healthButton.addEventListener("click", checkHealth);
lockShellScroll();

document.querySelectorAll(".tab-button").forEach((button) => {
  button.addEventListener("click", () => {
    document.querySelectorAll(".tab-button").forEach((item) => item.classList.remove("is-active"));
    document.querySelectorAll(".tab-content").forEach((item) => item.classList.remove("is-active"));
    button.classList.add("is-active");
    document.querySelector(`#tab-${button.dataset.tab}`).classList.add("is-active");
  });
});

function lockShellScroll() {
  const lockedAreas = [document.querySelector(".topbar"), document.querySelector(".scan-panel")].filter(Boolean);
  lockedAreas.forEach((area) => {
    area.addEventListener(
      "wheel",
      (event) => {
        event.preventDefault();
      },
      { passive: false },
    );
  });
}

async function runScan() {
  const payload = {
    website_url: els.websiteUrl.value.trim(),
    company_name: els.companyName.value.trim(),
    max_pages: Number(els.maxPages.value || 10),
  };

  if (!payload.website_url) {
    showError("请输入待扫描官网地址。");
    return;
  }

  setLoading(true);
  hideError();

  try {
    const response = await fetch(`${apiBase()}/scan`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    const json = await response.json().catch(() => ({}));

    if (!response.ok) {
      throw new Error(json.message || `扫描失败：HTTP ${response.status}`);
    }

    const report = json?.data?.report || json?.data?.Report || json?.report;
    if (!report) {
      throw new Error("接口返回中没有 report 字段。");
    }

    state.report = normalizeReport(report);
    rememberTarget(payload);
    renderReport(state.report);
    setApiStatus("online", "API 已连接");
  } catch (error) {
    showError(error.message || "扫描请求失败。");
    setApiStatus("error", "API 异常");
  } finally {
    setLoading(false);
  }
}

async function checkHealth() {
  setApiStatus("", "检查中...");
  try {
    const response = await fetch(`${apiBase()}/health`);
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`);
    }
    setApiStatus("online", "API 正常");
  } catch {
    setApiStatus("error", "API 未连接");
  }
}

function normalizeReport(report) {
  if (!Array.isArray(report?.report)) {
    return report;
  }

  const groups = report.report;
  const diagnostics = groups.flatMap((group) =>
    (group.diagnostics || []).map((item) => ({
      id: item.id,
      title: item.name || item.title || item.id,
      description: item.result || item.description || "暂无说明。",
      recommendation: item.recommendation || "",
      score: item.score,
      status: scoreStatus(item.score),
      severity: scoreSeverity(item.score),
      category: group.name || "诊断项",
    })),
  );
  const recommendations = diagnostics
    .filter((item) => item.recommendation)
    .map((item, index) => ({
      title: item.title,
      description: item.recommendation,
      priority: index + 1,
      impact: item.score == null ? "--" : scoreImpact(item.score),
    }));
  const groupScores = groups.map((group) => ({
    name: group.name,
    score: averageScore(group.diagnostics || []),
  }));
  const overallScore = averageScore(diagnostics);
  const lowestItems = diagnostics
    .filter((item) => Number.isFinite(Number(item.score)))
    .sort((a, b) => Number(a.score) - Number(b.score));
  const highestItems = [...lowestItems].reverse();

  return {
    ...report,
    summary: {
      overall_score: overallScore,
      grade: gradeFromScore(overallScore),
      ai_visibility_level: levelFromScore(overallScore),
      one_sentence_diagnosis: buildDiagnosisSentence(report, overallScore),
      top_strengths: highestItems.slice(0, 3).map((item) => `${item.title}：${item.description}`),
      top_risks: lowestItems
        .filter((item) => Number(item.score) < 80)
        .slice(0, 3)
        .map((item) => `${item.title}：${item.description}`),
    },
    scores: {
      ai_crawlability: scoreBucket(groupScores[0]),
      ai_readability: scoreBucket(groupScores[1]),
      content_quality: scoreBucket(groupScores[2]),
    },
    diagnostics,
    recommendations,
    technical_checks: buildTechnicalChecks(diagnostics),
    metadata: {
      scan_duration_ms: report.metadata?.scan_duration_ms || 0,
      llm_enabled: Boolean(report.metadata?.llm_enabled),
      web_search_enabled: Boolean(report.metadata?.web_search_enabled),
    },
  };
}

function renderReport(report) {
  const summary = report.summary || {};
  const metadata = report.metadata || {};
  const diagnostics = report.diagnostics || [];
  const recommendations = report.recommendations || [];

  const score = clampNumber(summary.overall_score, 0, 100);
  els.reportTitle.textContent = report.website_url || "扫描报告";
  els.reportSubtitle.textContent = summary.one_sentence_diagnosis || "已生成结构化 AI 可见性报告。";
  els.reportMeta.innerHTML = `
    <strong>${formatDate(report.scanned_at)}</strong>
    <span>${metadata.scan_duration_ms || 0} ms</span>
    <span>${metadata.llm_enabled ? "AI 复核已启用" : "AI 复核未启用"} · ${metadata.web_search_enabled ? "搜索校验已启用" : "搜索校验未启用"}</span>
  `;
  els.overallScore.textContent = Number.isFinite(score) ? score : "--";
  els.overallGrade.textContent = summary.grade || "等级";
  els.scoreRing.style.setProperty("--score", Number.isFinite(score) ? score : 0);
  els.visibilityLevel.textContent = summary.ai_visibility_level || "AI 可见性水平";
  els.oneSentence.textContent = summary.one_sentence_diagnosis || "暂无一句话诊断。";

  renderScores(report.scores || {});
  renderList(els.strengthList, summary.top_strengths || [], "扫描完成后展示。");
  renderList(els.riskList, summary.top_risks || [], "扫描完成后展示。");
  els.strengthCount.textContent = String((summary.top_strengths || []).length);
  els.riskCount.textContent = String((summary.top_risks || []).length);

  renderTechnicalChecks(report.technical_checks || {});
  renderDiagnostics(diagnostics);
  renderRecommendations(recommendations);
}

function renderScores(scores) {
  const items = [
    ["AI 抓取友好度", scores.ai_crawlability || scores.crawlability],
    ["AI 可读性", scores.ai_readability || scores.readability],
    ["内容质量", scores.content_quality || scores.content],
  ];

  els.metricStrip.innerHTML = items
    .map(([label, value]) => {
      const rawScore = value?.score;
      const score = rawScore ?? "--";
      const width = Number.isFinite(Number(rawScore)) ? clampNumber(rawScore, 0, 100) : 0;
      const level = displayValue(value?.level || "pending");
      const weight = value?.weight ? `权重 ${value.weight}` : "等待评分";
      return `
        <article style="--metric-score: ${width}%">
          <span>${escapeHtml(label)}</span>
          <strong>${escapeHtml(String(score))}</strong>
          <p>${escapeHtml(level)} · ${escapeHtml(weight)}</p>
        </article>
      `;
    })
    .join("");
}

function renderTechnicalChecks(checks) {
  const robots = checks.robots_txt || {};
  const sitemap = checks.sitemap_xml || {};
  const search = checks.search_index || {};
  const rendering = checks.rendering || {};

  const rows = [
    ["爬虫协议", robots.exists ? "存在" : "缺失", robots.allows_general_crawling ? "允许通用抓取" : robots.error || "未确认"],
    ["站点地图", sitemap.exists ? "存在" : "缺失", `${(sitemap.discovered_urls || []).length} 个 URL`],
    ["搜索收录", boolText(search.indexed), search.summary || search.query || "未启用或未返回"],
    ["渲染方式", rendering.render_mode || rendering.mode || "--", rendering.summary || "CSR / SSR 静态信号"],
  ];

  els.technicalChecks.innerHTML = rows
    .map(
      ([label, value, desc]) => `
        <article>
          <span>${escapeHtml(label)}</span>
          <strong>${escapeHtml(String(value || "--"))}</strong>
          <p>${escapeHtml(String(desc || ""))}</p>
        </article>
      `,
    )
    .join("");
}

function renderDiagnostics(diagnostics) {
  els.diagnosticCount.textContent = String(diagnostics.length);
  if (!diagnostics.length) {
    els.diagnosticList.innerHTML = `<div class="empty-state">暂无诊断数据</div>`;
    return;
  }

  els.diagnosticList.innerHTML = diagnostics
    .map((item) => {
      const score = item.score == null ? "" : `<span class="small-chip">得分 ${item.score}</span>`;
      const status = displayValue(item.status || "skipped");
      const severity = displayValue(item.severity || "info");
      return `
        <article class="diagnostic-item">
          <div class="diagnostic-head">
            <h3>${escapeHtml(item.title || item.id || "诊断项")}</h3>
            <span class="status-chip ${escapeHtml(item.status || "skipped")}">${escapeHtml(status)}</span>
          </div>
          <p>${escapeHtml(item.description || "暂无说明。")}</p>
          ${item.recommendation ? `<p><strong>建议：</strong>${escapeHtml(item.recommendation)}</p>` : ""}
          <div class="badge-row">
            <span class="small-chip">${escapeHtml(item.category || "未分类")}</span>
            <span class="small-chip">${escapeHtml(severity)}</span>
            ${score}
          </div>
        </article>
      `;
    })
    .join("");
}

function renderRecommendations(recommendations) {
  els.recommendationCount.textContent = String(recommendations.length);
  if (!recommendations.length) {
    els.recommendationList.innerHTML = `<div class="empty-state">暂无建议数据</div>`;
    return;
  }

  els.recommendationList.innerHTML = recommendations
    .map(
      (item) => `
        <article class="recommendation-item">
          <div class="recommendation-head">
            <h3>${escapeHtml(item.title || "优化建议")}</h3>
            <span class="priority-chip">P${escapeHtml(String(item.priority || "-"))}</span>
          </div>
          <p>${escapeHtml(item.description || "暂无说明。")}</p>
          <div class="badge-row">
            <span class="small-chip">影响：${escapeHtml(item.impact || "--")}</span>
          </div>
        </article>
      `,
    )
    .join("");
}

function rememberTarget(payload) {
  const item = {
    website_url: payload.website_url,
    company_name: payload.company_name,
    max_pages: payload.max_pages,
  };
  state.recentTargets = [
    item,
    ...state.recentTargets.filter((target) => target.website_url !== item.website_url),
  ].slice(0, 5);
  localStorage.setItem("ai_visibility_recent_targets", JSON.stringify(state.recentTargets));
  renderRecentTargets();
}

function renderRecentTargets() {
  els.recentCount.textContent = String(state.recentTargets.length);
  if (!state.recentTargets.length) {
    els.recentTargets.innerHTML = `<div class="empty-mini">暂无扫描记录</div>`;
    return;
  }

  els.recentTargets.innerHTML = state.recentTargets
    .map(
      (item, index) => `
        <button class="recent-target" type="button" data-index="${index}">
          <strong>${escapeHtml(item.company_name || hostname(item.website_url) || "未命名")}</strong>
          <span>${escapeHtml(hostname(item.website_url) || item.website_url)}</span>
        </button>
      `,
    )
    .join("");

  els.recentTargets.querySelectorAll(".recent-target").forEach((button) => {
    button.addEventListener("click", () => {
      const item = state.recentTargets[Number(button.dataset.index)];
      els.websiteUrl.value = item.website_url || "";
      els.companyName.value = item.company_name || "";
      els.maxPages.value = item.max_pages || 10;
    });
  });
}

function renderList(element, items, emptyText) {
  if (!items.length) {
    element.innerHTML = `<li>${escapeHtml(emptyText)}</li>`;
    return;
  }
  element.innerHTML = items.map((item) => `<li>${escapeHtml(item)}</li>`).join("");
}

function setLoading(isLoading) {
  els.scanButton.disabled = isLoading;
  els.loadingStrip.hidden = !isLoading;
  els.scanButton.innerHTML = isLoading
    ? `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"/></svg>扫描中...`
    : `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M11 4a7 7 0 1 0 4.95 11.95L20 20"/><path d="M11 8v3.2l2.2 1.3"/></svg>开始扫描`;
}

function showError(message) {
  els.errorBox.hidden = false;
  els.errorBox.textContent = message;
}

function hideError() {
  els.errorBox.hidden = true;
  els.errorBox.textContent = "";
}

function setApiStatus(status, text) {
  els.apiStatusDot.className = `status-dot ${status ? `is-${status}` : ""}`;
  els.apiStatusText.textContent = text;
}

function apiBase() {
  return els.apiBaseUrl.value.trim().replace(/\/$/, "") || "http://localhost:8080/api";
}

function hostname(raw) {
  try {
    const withScheme = raw.includes("://") ? raw : `https://${raw}`;
    return new URL(withScheme).hostname;
  } catch {
    return "";
  }
}

function formatDate(value) {
  if (!value) return "暂无时间";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "暂无时间";
  return date.toLocaleString("zh-CN", { hour12: false });
}

function boolText(value) {
  if (value === true) return "已观察到";
  if (value === false) return "未观察到";
  return "--";
}

function displayValue(value) {
  const labels = {
    pass: "通过",
    warning: "需关注",
    fail: "未通过",
    error: "异常",
    skipped: "已跳过",
    pending: "等待评分",
    info: "信息",
    low: "低风险",
    medium: "中风险",
    high: "高风险",
    unknown: "未知",
  };
  return labels[value] || value;
}

function clampNumber(value, min, max) {
  const number = Number(value);
  if (!Number.isFinite(number)) return NaN;
  return Math.max(min, Math.min(max, number));
}

function averageScore(items) {
  const scores = items.map((item) => Number(item.score)).filter(Number.isFinite);
  if (!scores.length) return NaN;
  return Math.round(scores.reduce((sum, score) => sum + score, 0) / scores.length);
}

function scoreBucket(group) {
  if (!group) return { score: NaN, level: "pending" };
  return {
    score: group.score,
    level: levelFromScore(group.score),
    weight: group.name,
  };
}

function scoreStatus(score) {
  const value = Number(score);
  if (!Number.isFinite(value)) return "skipped";
  if (value >= 80) return "pass";
  if (value >= 60) return "warning";
  return "fail";
}

function scoreSeverity(score) {
  const value = Number(score);
  if (!Number.isFinite(value)) return "info";
  if (value >= 80) return "low";
  if (value >= 60) return "medium";
  return "high";
}

function scoreImpact(score) {
  const value = Number(score);
  if (!Number.isFinite(value)) return "--";
  if (value >= 80) return "巩固优势";
  if (value >= 60) return "中等";
  return "高";
}

function gradeFromScore(score) {
  const value = Number(score);
  if (!Number.isFinite(value)) return "等级";
  if (value >= 90) return "A";
  if (value >= 80) return "B";
  if (value >= 70) return "C";
  if (value >= 60) return "D";
  return "E";
}

function levelFromScore(score) {
  const value = Number(score);
  if (!Number.isFinite(value)) return "pending";
  if (value >= 90) return "优秀";
  if (value >= 80) return "良好";
  if (value >= 70) return "可提升";
  if (value >= 60) return "存在风险";
  return "高风险";
}

function buildDiagnosisSentence(report, score) {
  const level = levelFromScore(score);
  const domain = report.domain || hostname(report.website_url) || "当前网站";
  if (!Number.isFinite(Number(score))) {
    return `${domain} 已生成结构化 AI 可见性报告。`;
  }
  return `${domain} 的 AI 可见性整体为${level}，综合得分 ${score}。`;
}

function buildTechnicalChecks(diagnostics) {
  const byId = Object.fromEntries(diagnostics.map((item) => [item.id, item]));
  return {
    robots_txt: {
      exists: byId.ai_crawler_protocol?.score > 0,
      allows_general_crawling: byId.ai_crawler_protocol?.score >= 80,
      error: byId.ai_crawler_protocol?.description,
    },
    sitemap_xml: {
      exists: byId.ai_crawler_protocol?.description?.includes("sitemap") || false,
      discovered_urls: [],
    },
    search_index: {
      indexed: byId.search_engine_indexing?.score > 0,
      summary: byId.search_engine_indexing?.description,
    },
    rendering: {
      render_mode: byId.csr_ssr_detection?.score >= 80 ? "SSR/SSG" : "--",
      summary: byId.csr_ssr_detection?.description,
    },
  };
}

function escapeHtml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}
