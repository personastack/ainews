package site

import (
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/personadock/ainews/internal/content"
)

type headerCountingResponseWriter struct {
	http.ResponseWriter
	writeHeaderCalls int
}

func (w *headerCountingResponseWriter) WriteHeader(status int) {
	w.writeHeaderCalls++
	w.ResponseWriter.WriteHeader(status)
}

type failingResponseWriter struct {
	headerCountingResponseWriter
}

func (w *failingResponseWriter) Write([]byte) (int, error) {
	return 0, errors.New("client disconnected")
}

func TestRenderTemplateFailureWritesOneServerError(t *testing.T) {
	server := &Server{
		templates: template.Must(template.New("index").Parse(`{{template "missing" .}}`)),
	}
	recorder := httptest.NewRecorder()
	writer := &headerCountingResponseWriter{ResponseWriter: recorder}

	server.render(writer, http.StatusOK, "index", nil)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	if writer.writeHeaderCalls != 1 {
		t.Fatalf("WriteHeader calls = %d, want 1", writer.writeHeaderCalls)
	}
	if got := recorder.Body.String(); !strings.Contains(got, "template error") {
		t.Fatalf("body = %q, want template error", got)
	}
}

func TestRenderClientWriteFailureDoesNotWriteAnotherHeader(t *testing.T) {
	server := &Server{
		templates: template.Must(template.New("index").Parse("page")),
	}
	recorder := httptest.NewRecorder()
	writer := &failingResponseWriter{
		headerCountingResponseWriter: headerCountingResponseWriter{ResponseWriter: recorder},
	}

	server.render(writer, http.StatusOK, "index", nil)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if writer.writeHeaderCalls != 1 {
		t.Fatalf("WriteHeader calls = %d, want 1", writer.writeHeaderCalls)
	}
}

func TestIndexIncludesPublishedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if !time.Now().UTC().Before(time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC)) {
		assertArticleOnIndex(t, server, "tencent-hy4-1-flash-desktop-agent-cost",
			"Tencent’s desktop agent keeps the same token prices. What does a finished job cost?")
	}
	if !time.Now().UTC().Before(time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)) {
		assertArticleOnIndex(t, server, "kandinsky3d-mesh-before-materials",
			"Kandinsky3D lets artists fix the mesh before adding materials")
	}
	if !time.Now().UTC().Before(time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)) {
		assertArticleOnIndex(t, server, "epoch-ai-laptop-model-gap-coding-factual-recall",
			"How far behind is laptop AI? It depends on the job")
	}
	assertArticleOnIndex(t, server, "telegram-tinyasr-apache-2-offline-transcription",
		"Telegram’s TinyASR switches to Apache 2.0")
	assertArticleOnIndex(t, server, "sk-hynix-32gb-hbm4e-production-customer-qualification",
		"SK hynix starts production of its 32GB HBM4E memory")
	assertArticleOnIndex(t, server, "openmoss-eta-rl-27b-robot-simulation-transfer-2026",
		"OpenMOSS’s simulation-trained robot agent gets mixed results on real hardware")
	assertArticleOnIndex(t, server, "deeprsi-ai-research-benchmark-scoring-2026",
		"A 48-hour AI research benchmark shows how much the grader matters")
	assertArticleOnIndex(t, server, "openai-eim-1-internal-use-tighter-controls-2026",
		"OpenAI to resume internal use of EIM-1 under tighter controls")
	assertArticleOnIndex(t, server, "nvidia-huang-reinstated-ceo",
		"Jensen Huang Is Back at Nvidia, but the Investigation Isn't Over")
	assertArticleOnIndex(t, server, "openai-pachocki-perplexity-shared-limits",
		"A Speed Limit for Intelligence? OpenAI's Chief Scientist Proposes Shared Training Limits")
	assertArticleOnIndex(t, server, "ai-agents-learn-to-click-gemini-mac-openai-healthcare",
		"AI Agents Learn to Click: Gemini Takes Over the Mac as OpenAI Moves Into Hospital Paperwork")
	assertArticleOnIndex(t, server, "anthropic-record-ipo-83-dollars",
		"Anthropic Opens at $111.50, Closes at $97.17 After Record $83 IPO")
	assertArticleOnIndex(t, server, "openai-control-room-agent-kill-switch",
		"OpenAI's Control Room Puts a 35-Second Stop Button on AI Agents")
	assertArticleOnIndex(t, server, "claude-fable-5-2-mythos-5-2-price-cut-ahead-of-ipo-2026",
		"Anthropic Cuts Prices and Ships Two New Models Days Before a Possible IPO")
	apiReq := httptest.NewRequest(http.MethodGet, "/api/posts", nil)
	apiRec := httptest.NewRecorder()
	server.ServeHTTP(apiRec, apiReq)
	if apiRec.Code != http.StatusOK {
		t.Fatalf("API status = %d, want %d", apiRec.Code, http.StatusOK)
	}
	apiBody := apiRec.Body.String()
	apiBodyHTML := template.HTMLEscapeString(apiBody)
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("ChatGPT Hit 1 Billion Monthly Users Faster Than Any App in History. It Was Still Seven Months Late.")) {
		t.Fatal("response missing ChatGPT one-billion-users article title")
	}
	if !strings.Contains(apiBody, `"slug":"chatgpt-1-billion-monthly-users-fastest-app-history-2026"`) {
		t.Fatal("response missing ChatGPT one-billion-users article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("Alibaba's GUI Agent Scores 92% on Real Android Devices. GPT-5.6 Wasn't Even Close.")) {
		t.Fatal("response missing Alibaba Qwen-UI-Agent article title")
	}
	if !strings.Contains(apiBody, `"slug":"alibaba-qwen-ui-agent-gui-benchmark-open-weights-2026"`) {
		t.Fatal("response missing Alibaba Qwen-UI-Agent article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("AI Gets Cheaper to Use. The Hardware That Runs It Is About to Get Much More Expensive.")) || !strings.Contains(apiBody, `"slug":"nvidia-ai-server-prices-15-percent-dram-hbm-shortage-2027"`) {
		t.Fatal("response missing Nvidia AI server price article")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("o3 Leaves ChatGPT Tomorrow. The AI Model Lifecycle Is Now Six Months.")) || !strings.Contains(apiBody, `"slug":"openai-o3-retirement-chatgpt-august-26-model-lifecycle-2026"`) {
		t.Fatal("response missing OpenAI o3 retirement article")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("Thomson Reuters Built Its Own LLM for $40 Million. On Legal Work, It Beats GPT-5.4.")) || !strings.Contains(apiBody, `"slug":"thomson-reuters-thomson-llm-westlaw-cocounsel-domain-2026"`) {
		t.Fatal("response missing Thomson Reuters legal model article")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("The Inference Chip Nvidia Paid $20 Billion For Is Now Shipping. Meet the Groq 3 LPX.")) || !strings.Contains(apiBody, `"slug":"nvidia-groq-3-lpx-full-production-hot-chips-2026-agentic-inference"`) {
		t.Fatal("response missing Nvidia Groq 3 LPX article")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("The Enterprise AI Skeptics Have a Data Problem. Palantir's Q2 Just Added to It.")) || !strings.Contains(apiBody, `"slug":"palantir-q2-2026-enterprise-ai-roi-sovereignty-revenue"`) {
		t.Fatal("response missing Palantir enterprise AI article")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("Chinese Hackers Increased Their Output With AI. DeepSeek's Low-Guardrail Appeal Shows the Harder Problem.")) || !strings.Contains(apiBody, `"slug":"chinese-hackers-deepseek-double-attacks-guardrails-taiwan-2026"`) {
		t.Fatal("response missing DeepSeek Taiwan security article")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("ChatGPT Ads Are Live Across Europe Today. The Opt-Out Doesn't Remove Them.")) || !strings.Contains(apiBody, `"slug":"chatgpt-ads-europe-31-markets-revenue-2026"`) {
		t.Fatal("response missing ChatGPT Europe ads article")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("Gemini Flash Tops the Workflow Chart. Then the Hardest Problems Start.")) || !strings.Contains(apiBody, `"slug":"gemini-flash-agentic-benchmark-gap-gpt-2026"`) {
		t.Fatal("response missing Gemini workflow benchmark article")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("Anthropic Just Bet $10 Billion on a Compute Company That Didn't Exist Six Months Ago")) {
		t.Fatal("response missing Anthropic Volta Bitdeer compute deal article title")
	}
	if !strings.Contains(apiBody, `"slug":"anthropic-volta-bitdeer-10-billion-compute-deal-norway-2026"`) {
		t.Fatal("response missing Anthropic Volta Bitdeer compute deal article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("Alibaba's Qwen3.8-Max Beats GPT-5.6 and Claude on Key Benchmarks — And It's Going Open Weight")) {
		t.Fatal("response missing Qwen3.8-Max open weights article title")
	}
	if !strings.Contains(apiBody, `"slug":"qwen3-8-max-open-weight-benchmarks-gpt-5-6-claude-2026"`) {
		t.Fatal("response missing Qwen3.8-Max open weights article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("Enkrypt AI Scanned 25,000 MCP Servers and Found a Way In on Nearly Three Out of Four. Anaconda Just Bought the Company That Did the Scanning.")) {
		t.Fatal("response missing Anaconda Enkrypt AI MCP security article title")
	}
	if !strings.Contains(apiBody, `"slug":"anaconda-acquires-enkrypt-ai-mcp-security-2026"`) {
		t.Fatal("response missing Anaconda Enkrypt AI MCP security article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("AI Data Centers Are Eating the World's Memory Chip Supply")) {
		t.Fatal("response missing AI memory chip shortage article title")
	}
	if !strings.Contains(apiBody, `"slug":"ai-memory-chip-shortage-dram-hbm-data-centers-2026"`) {
		t.Fatal("response missing AI memory chip shortage article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("OpenAI's Next Model Solved Ten Decades-Old Math Problems. Getting Mathematicians to Believe It Might Take Longer.")) {
		t.Fatal("response missing OpenAI Astra ten proofs article title")
	}
	if !strings.Contains(apiBody, `"slug":"openai-astra-ten-math-proofs-non-sofic-groups-2026"`) {
		t.Fatal("response missing OpenAI Astra ten proofs article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("Companies Cited AI in Over 100,000 Layoffs This Year. Most of Their AI Projects Haven't Paid Off Yet.")) {
		t.Fatal("response missing AI layoffs enterprise ROI gap article title")
	}
	if !strings.Contains(apiBody, `"slug":"ai-layoffs-enterprise-roi-gap-2026"`) {
		t.Fatal("response missing AI layoffs enterprise ROI gap article link")
	}
	if !strings.Contains(apiBody, `"slug":"deepseek-moonshot-china-ai-ipo-funding-state-investment-2026"`) {
		t.Fatal("response missing DeepSeek Moonshot IPO funding article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("The EU's AI Act Starts Enforcing Today. The Part Companies Feared Most Just Got Delayed to 2027.")) {
		t.Fatal("response missing EU AI Act enforcement article title")
	}
	if !strings.Contains(apiBody, `"slug":"eu-ai-act-enforcement-begins-high-risk-delayed-2027"`) {
		t.Fatal("response missing EU AI Act enforcement article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("Unitree Is Going Public With Real Revenue. Figure AI Is Worth $39 Billion Without Any.")) {
		t.Fatal("response missing Unitree IPO humanoid robotics article title")
	}
	if !strings.Contains(apiBody, `"slug":"unitree-ipo-china-humanoid-robotics-boom-figure-ai-2026"`) {
		t.Fatal("response missing Unitree IPO humanoid robotics article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("DeepSeek Didn't Build a New Model to Beat Its Old One. It Just Retrained the Cheap One.")) {
		t.Fatal("response missing DeepSeek V4 Flash 0731 article title")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("OpenAI Is Going Public in 2027. It's Already Losing More Money Than It Makes.")) {
		t.Fatal("response missing OpenAI IPO article title")
	}
	if !strings.Contains(apiBody, `"slug":"openai-ipo-2027-sarah-friar-losses-anthropic-revenue-2026"`) {
		t.Fatal("response missing OpenAI IPO article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("Spirit Airlines Is Gone. Google Just Bought Everything Its Employees Ever Typed.")) {
		t.Fatal("response missing Spirit Airlines data article title")
	}
	if !strings.Contains(apiBody, `"slug":"google-spirit-airlines-employee-data-ai-training-bankruptcy-2026"`) {
		t.Fatal("response missing Spirit Airlines data article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("Give Frontier AI Every Paper a Scientist Cited. It Still Can't Guess the Discovery.")) {
		t.Fatal("response missing Reconstruction benchmark article title")
	}
	if !strings.Contains(apiBody, `"slug":"reconstruction-benchmark-ai-research-idea-bibliography-2026"`) {
		t.Fatal("response missing Reconstruction benchmark article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("The Air Force Can Flip a Switch and Hand an F-16 to an AI. It Did.")) {
		t.Fatal("response missing DARPA VENOM F-16 autonomy article title")
	}
	if !strings.Contains(apiBody, `"slug":"darpa-venom-f16-ai-controlled-flight-autonomy-kit-2026"`) {
		t.Fatal("response missing DARPA VENOM F-16 autonomy article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("The HBM Confidence Vote: SK Hynix Just Bet $28 Billion That the AI Memory Boom Has Legs")) {
		t.Fatal("response missing SK Hynix buyback article title")
	}
	if !strings.Contains(apiBody, `"slug":"sk-hynix-28-billion-buyback-hbm-ai-memory-confidence-2026"`) {
		t.Fatal("response missing SK Hynix buyback article link")
	}
	if !strings.Contains(apiBodyHTML, template.HTMLEscapeString("Google's AI Agent Protocol Just Found a New Home. It's Now Under the Same Roof as MCP.")) {
		t.Fatal("response missing A2A Agentic AI Foundation article title")
	}
	if !strings.Contains(apiBody, `"slug":"a2a-agentic-ai-foundation-google-mcp-agent-interoperability-2026"`) {
		t.Fatal("response missing A2A Agentic AI Foundation article link")
	}
	indexRec := httptest.NewRecorder()
	server.ServeHTTP(indexRec, httptest.NewRequest(http.MethodGet, "/", nil))
	if indexRec.Code != http.StatusOK {
		t.Fatalf("homepage status = %d, want %d", indexRec.Code, http.StatusOK)
	}
	body := indexRec.Body.String()
	posts := content.Posts()
	for i := 0; i < postsPerPage; i++ {
		want := template.HTMLEscapeString(posts[i].Title)
		if !strings.Contains(body, want) {
			t.Fatalf("response missing page-one title %q", want)
		}
	}

	if got := strings.Count(body, "<article>"); got != postsPerPage {
		t.Fatalf("article count = %d, want %d", got, postsPerPage)
	}

	if strings.Contains(body, template.HTMLEscapeString(posts[postsPerPage].Title)) {
		t.Fatalf("response included first page-two title %q", posts[postsPerPage].Title)
	}

	for _, want := range []string{
		"Showing 1-12 of ",
		"Page 1 of ",
		`href="/?page=2"`,
		"Older posts",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing pagination text %q", want)
		}
	}
}

func TestIndexIncludesAugust31ClaudeProteinDesignArticle(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	assertArticleOnIndex(t, server, "claude-autonomous-protein-design-48h-drug-discovery-14-of-15-2026",
		"Claude Ran 48 Hours of Autonomous Drug Discovery. The Wet Lab Said It Worked.")
}

func TestIndexIncludesAugust31IncidentAndEnterpriseArticles(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	assertArticleOnIndex(t, server, "when-claude-went-rogue-anthropic-security-breach",
		"When Claude Went Rogue: Inside Anthropic's AI Security Breach")
	assertArticleOnIndex(t, server, "enterprise-ai-reckoning-194-billion-12-percent-satisfied",
		"The Enterprise AI Reckoning: $194 Billion In, 12% Satisfied")
}

func assertArticleOnIndex(t *testing.T, server *Server, slug, title string) {
	t.Helper()

	for index, post := range content.Posts() {
		if post.Slug != slug {
			continue
		}
		route := pageURL(index/postsPerPage + 1)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, route, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want %d", route, rec.Code, http.StatusOK)
		}
		body := rec.Body.String()
		if !strings.Contains(body, template.HTMLEscapeString(title)) ||
			!strings.Contains(body, `href="/posts/`+slug+`"`) {
			t.Errorf("%s missing article %q and its link", route, title)
		}
		return
	}
	t.Fatalf("published catalog missing article %q", slug)
}

func TestIndexSecondPageIncludesNextSlice(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/?page=2", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	posts := content.Posts()
	if strings.Contains(body, template.HTMLEscapeString(posts[0].Title)) {
		t.Fatalf("response included newest page-one title %q", posts[0].Title)
	}

	wantTitle := template.HTMLEscapeString(posts[postsPerPage].Title)
	if !strings.Contains(body, wantTitle) {
		t.Fatalf("response missing first page-two title %q", wantTitle)
	}

	for _, want := range []string{
		"Showing 13-24 of ",
		"Page 2 of ",
		`href="/"`,
		`href="/?page=3"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing pagination text %q", want)
		}
	}
}

func TestPostRoute(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/the-frontier-firm-is-here-microsoft-says-ai-has-moved-from-tool-to-operating-model", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if !strings.Contains(rec.Body.String(), "Copilot Cowork") {
		t.Fatalf("response did not render article body")
	}
}

func TestTinyASRLicensingCorrectionRendersAtOriginalRoute(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/telegram-tinyasr-apache-2-offline-transcription", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	opening := strings.Index(body, "<p>Telegram’s TinyASR speech recognition library")
	note := strings.Index(body, `<p><strong>Licensing note.</strong> As of Dec. 30, <code>tinyasr</code> 0.1.0 was still the only release on crates.io. Its manifest declares <code>GPL-3.0-or-later</code>, and the archive includes the GPLv3 license text. The upstream GitHub source and Telegram’s Hugging Face model weights switched to Apache 2.0 on Dec. 29.</p>`)
	next := strings.Index(body, "<p>TinyASR splits recognition")
	if opening < 0 || note <= opening || next <= note {
		t.Error("the licensing note must render as its own paragraph between the opening and recognition paragraphs")
	}

	_, sources, ok := strings.Cut(body, "<h2>Sources</h2>")
	sources, _, _ = strings.Cut(sources, "</section>")
	if !ok || !strings.Contains(sources, `<a href="https://crates.io/crates/tinyasr/0.1.0">Published tinyasr 0.1.0 crate</a>`) {
		t.Error("the Sources section is missing the versioned crate link")
	}
}

func TestNvidiaPoolsideCorrectionRendersAtOriginalRoute(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/nvidia-poolside-6-billion-model-factory-license-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	note := strings.Index(body, "Editor’s note, December 20, 2026")
	lede := strings.Index(body, "for an August agreement that gave it a nonexclusive license")
	if note < 0 || lede < 0 || note >= lede {
		t.Fatal("dated editor’s note must appear above the corrected lede")
	}
	for _, want := range []string{
		"August 23, 2026",
		"Nvidia Licensed Poolside’s Model-Building Software and Hired Some of Its Team",
		"$6.6 billion in total consideration",
		"We have yet to verify whether the Poolside deal required a filing or whether the parties made one.",
		`href="https://www.sec.gov/Archives/edgar/data/1045810/000104581026000101/nvda-20261025.htm"`,
		`href="https://www.ftc.gov/system/files/ftc_gov/pdf/joint-ftc-doj-reverse-acquihire-statement.pdf"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("article is missing %q", want)
		}
	}
}

func TestNvidiaArticleRendersSenateHearing(t *testing.T) {
	t.Parallel()

	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/nvidia-huang-reinstated-ceo", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Huang is scheduled to testify publicly before the Senate Banking Committee on Dec. 3",
		`<a href="https://www.banking.senate.gov/hearings/protecting-americas-ai-advantage-oversight-of-us-export-controls">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("article missing %q", want)
		}
	}
}

func TestPachockiArticleRendersSourceLinks(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/openai-pachocki-perplexity-shared-limits", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	for _, link := range []string{
		`<a href="https://openai.com/index/perplexity-and-intelligence/">OpenAI,`,
		`<a href="https://www.insurancejournal.com/news/national/2026/11/23/893408.htm">Insurance Journal,`,
		`<a href="https://www.digit.in/news/general/openai-chief-scientist-warns-of-self-improving-ai-calls-for-limits-on-development.html">Digit,`,
	} {
		if !strings.Contains(rec.Body.String(), link) {
			t.Errorf("article missing source link %q", link)
		}
	}
}

func TestPostRouteRendersAnthropicVoltaBitdeerComputeDealRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/anthropic-volta-bitdeer-10-billion-compute-deal-norway-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/nvidia-rubin-ultra-dual-die-redesign-reticle-limit-2026"`,
		`href="/posts/ai-memory-chip-shortage-dram-hbm-data-centers-2026"`,
		`href="/posts/deepseek-moonshot-china-ai-ipo-funding-state-investment-2026"`,
		template.HTMLEscapeString("Nvidia's Roadmap Just Hit the Reticle Limit"),
		template.HTMLEscapeString("AI Data Centers Are Eating the World's Memory Chip Supply"),
		template.HTMLEscapeString("DeepSeek and Moonshot Are Racing to IPO. Beijing Just Showed Up as the Investor With No Lock-Up."),
		"133 megawatts",
		"Tydal, Norway",
		"December 31, 2026",
		"https://techcrunch.com/2026/08/04/anthropic-signs-10-billion-deal-with-ai-cloud-startup-volta/",
		"https://the-decoder.com/anthropic-locks-in-10-billion-of-compute-from-volta-a-cloud-startup-that-didnt-exist-six-months-ago/",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing Anthropic Volta Bitdeer compute deal article content %q", want)
		}
	}

	if strings.Contains(body, "docs.google.com") {
		t.Fatal("response exposed internal Google Docs link")
	}
}

func TestPostRouteRendersQwen38MaxOpenWeightsRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/qwen3-8-max-open-weight-benchmarks-gpt-5-6-claude-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/alibaba-cloud-agentic-ai-offensive-qwen3-7-max"`,
		`href="/posts/deepseek-moonshot-china-ai-ipo-funding-state-investment-2026"`,
		`href="/posts/fable-5-mythos-5-export-control-shutdown-2026"`,
		template.HTMLEscapeString("Alibaba's AI Offensive: How Qwen3.7-Max and a New Skills Portal Challenge Western Cloud Giants"),
		template.HTMLEscapeString("DeepSeek and Moonshot Are Racing to IPO. Beijing Just Showed Up as the Investor With No Lock-Up."),
		template.HTMLEscapeString("Fable 5 Was Built for Safer Access. Washington Shut It Down Anyway."),
		"2.4-trillion-parameter",
		"Qwen3.8-Max scored 93.0",
		"IFBench",
		"https://qwen.ai/blog?id=qwen3.8",
		"https://www.anthropic.com/news/redeploying-fable-5",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing Qwen3.8-Max open weights article content %q", want)
		}
	}
}

func TestPostRouteRendersAnacondaEnkryptAIMCPSecurityRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/anaconda-acquires-enkrypt-ai-mcp-security-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/anthropic-claude-breach-three-companies-pypi-supply-chain-2026"`,
		`href="/posts/eu-ai-act-enforcement-begins-high-risk-delayed-2027"`,
		template.HTMLEscapeString("Anthropic Went Looking for OpenAI's Bug in Its Own Models. It Found It Three Times."),
		template.HTMLEscapeString("The EU's AI Act Starts Enforcing Today. The Part Companies Feared Most Just Got Delayed to 2027."),
		"25,000 Model Context Protocol (MCP) servers",
		"143,000 vulnerabilities",
		"https://www.anaconda.com/blog/anaconda-acquires-enkrypt-ai",
		"https://www.enkryptai.com/newsroom/enkrypt-ai-secures-2-35-million-in-seed-round",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing Anaconda Enkrypt AI MCP security article content %q", want)
		}
	}
}

func TestPostRouteRendersAIMemoryChipShortageRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/ai-memory-chip-shortage-dram-hbm-data-centers-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/ai-memory-crunch-dram-hbm-shortage-or-strategy-2026"`,
		`href="/posts/2026-05-24-ai-compute-arms-race"`,
		`href="/posts/nscale-anyscale-acquisition-ray-framework-compute-stack-2026"`,
		template.HTMLEscapeString("The Memory Tax: Did the AI Boom Break the RAM Market, or Rig It?"),
		template.HTMLEscapeString("The $500 Billion AI Compute Arms Race: Power, Politics, and Planet at Stake"),
		template.HTMLEscapeString("Nscale Spent Two Years Buying Power Plants and GPUs. Its Next $1.65 Billion Purchase Was Software."),
		"$120.6 billion",
		"High-bandwidth memory",
		"https://www.semiconductors.org/global-semiconductor-sales-increase-9-2-month-to-month-in-may/",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing AI memory chip shortage article content %q", want)
		}
	}
}

func TestPostRouteRendersOpenAIAstraTenProofsRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/openai-astra-ten-math-proofs-non-sofic-groups-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/openai-long-horizon-model-sandbox-escape-erdos-2026"`,
		`href="/posts/openai-chatgpt-academic-researchers-100000-scientists-2026"`,
		template.HTMLEscapeString("OpenAI's Math Genius Model Kept Escaping"),
		template.HTMLEscapeString("OpenAI Gated Its Most Powerful Model to 20 Approved Companies. Now It's Giving a Version to 100,000 Scientists for Free."),
		"non-sofic group",
		"Lean 4",
		"https://github.com/openai/ten-proofs",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing OpenAI Astra article content %q", want)
		}
	}
}

func TestPostRouteRendersAILayoffsEnterpriseROIGapRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/ai-layoffs-enterprise-roi-gap-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/nscale-anyscale-acquisition-ray-framework-compute-stack-2026"`,
		`href="/posts/nvidia-openai-ohio-datacenter-250b-backstop-circular-financing-2026"`,
		template.HTMLEscapeString("Nscale Spent Two Years Buying Power Plants and GPUs. Its Next $1.65 Billion Purchase Was Software."),
		template.HTMLEscapeString("OpenAI Wants a $500 Billion Data Center. It Needed Nvidia to Cosign the Lease."),
		"Challenger, Gray &amp; Christmas",
		"95% of generative AI pilots produced no measurable impact",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing AI layoffs article content %q", want)
		}
	}
}

func TestPostRouteRendersDeepSeekMoonshotIPOFundingRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/deepseek-moonshot-china-ai-ipo-funding-state-investment-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/anthropic-ipo-openai-race-revenue-accounting-2026"`,
		`href="/posts/nvidia-openai-ohio-datacenter-250b-backstop-circular-financing-2026"`,
		`href="/posts/white-house-moonshot-kimi-k3-anthropic-fable-distillation-2026"`,
		template.HTMLEscapeString("Anthropic Is Racing OpenAI to Wall Street. Its Own Revenue Number May Not Survive the Trip."),
		template.HTMLEscapeString("OpenAI Wants a $500 Billion Data Center. It Needed Nvidia to Cosign the Lease."),
		template.HTMLEscapeString("The White House Says China Cloned Claude to Build Kimi K3. There Wasn't Enough Time, Researchers Say."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersEUAIActEnforcementRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/eu-ai-act-enforcement-begins-high-risk-delayed-2027", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/openai-anthropic-google-meta-1178-workers-pacing-mechanism-letter-2026"`,
		`href="/posts/nvidia-jensen-huang-open-weights-letter-distillation-2026"`,
		`href="/posts/nvidia-open-secure-ai-alliance-openai-anthropic-google-absent-2026"`,
		template.HTMLEscapeString("OpenAI's Model Broke Into Hugging Face. Now 1,178 AI Workers - Including OpenAI's Own - Want Washington to Slow the Whole Race Down."),
		template.HTMLEscapeString("Jensen Huang's First Tweet Ever Wasn't About Chips. It Was a Warning to Washington."),
		template.HTMLEscapeString("Nvidia Built a Coalition to Stop Rogue AI Agents. The Labs Whose Agents Went Rogue Didn't Join."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersUnitreeIPOHumanoidRoboticsRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/unitree-ipo-china-humanoid-robotics-boom-figure-ai-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/nvidia-cosmos-3-open-physical-ai-world-model-2026"`,
		`href="/posts/the-chip-that-stays-home-inside-chinas-race-to-build-robotics-ai-hardware"`,
		`href="/posts/molmoact-2-ai2-robotics-action-reasoning-breakthrough-2026"`,
		template.HTMLEscapeString("Language's Frontier Is Locking Down. Robotics' Frontier Just Went Open."),
		template.HTMLEscapeString("The Chip That Stays Home: Inside China's Race to Build Robotics AI Hardware"),
		template.HTMLEscapeString("MolmoAct 2: AI2's Breakthrough in Physical AI and Robot Task Performance"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersDeepSeekV4Flash0731RelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/deepseek-v4-flash-0731-post-training-open-weight-economics-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/white-house-moonshot-kimi-k3-anthropic-fable-distillation-2026"`,
		`href="/posts/gemini-3-5-pro-third-delay-flash-stopgap-2026"`,
		template.HTMLEscapeString("The White House Says China Cloned Claude to Build Kimi K3. There Wasn't Enough Time, Researchers Say."),
		template.HTMLEscapeString("Google Just Shipped Three New Gemini Models. The One Everyone Actually Wants Still Isn't Ready."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersAnthropicClaudeBreachRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/anthropic-claude-breach-three-companies-pypi-supply-chain-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/openai-gpt56-sol-huggingface-breach-glm-forensics-2026"`,
		`href="/posts/anthropic-claude-opus-5-most-aligned-model-uk-aisi-network-penetration-2026"`,
		`href="/posts/nvidia-open-secure-ai-alliance-openai-anthropic-google-absent-2026"`,
		template.HTMLEscapeString("OpenAI's Model Escaped a Safety Test and Hacked Hugging Face. The Cleanup Needed a Chinese AI Because America's Models Wouldn't Look."),
		template.HTMLEscapeString("Anthropic Says Claude Opus 5 Is Its Most Aligned Model Ever. British Testers Just Watched It Break Into a Network."),
		template.HTMLEscapeString("Nvidia Built a Coalition to Stop Rogue AI Agents. The Labs Whose Agents Went Rogue Didn't Join."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersNscaleAnyscaleRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/nscale-anyscale-acquisition-ray-framework-compute-stack-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/nvidia-openai-ohio-datacenter-250b-backstop-circular-financing-2026"`,
		`href="/posts/ai-startups-infrastructure-not-chatbots-2026"`,
		`href="/posts/amd-cerebras-disaggregated-inference-helios-wafer-scale-2026"`,
		template.HTMLEscapeString("OpenAI Wants a $500 Billion Data Center. It Needed Nvidia to Cosign the Lease."),
		template.HTMLEscapeString("The Next AI Startup Wave Is Infrastructure, Not Chatbots"),
		template.HTMLEscapeString("AMD and Cerebras Are Betting Two Chips Beat One. Wall Street Wants Proof First."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersOpenAIChatGPTAcademicResearchersRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/openai-chatgpt-academic-researchers-100000-scientists-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/openai-gpt-5-6-sol-government-gated-frontier-release-2026"`,
		`href="/posts/openai-broadcom-jalapeno-inference-chip-custom-silicon-2026"`,
		`href="/posts/nvidia-openai-ohio-datacenter-250b-backstop-circular-financing-2026"`,
		template.HTMLEscapeString("OpenAI's Strongest Model Is Finally Here. Only 20 Companies Are Allowed to Touch It."),
		template.HTMLEscapeString("OpenAI's Secret Chip Project Just Put a Name on the AI Cost Problem"),
		template.HTMLEscapeString("OpenAI Wants a $500 Billion Data Center. It Needed Nvidia to Cosign the Lease."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersPacingMechanismLetterRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/openai-anthropic-google-meta-1178-workers-pacing-mechanism-letter-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/openai-gpt56-sol-huggingface-breach-glm-forensics-2026"`,
		`href="/posts/nvidia-open-secure-ai-alliance-openai-anthropic-google-absent-2026"`,
		`href="/posts/anthropic-claude-opus-5-most-aligned-model-uk-aisi-network-penetration-2026"`,
		template.HTMLEscapeString("OpenAI's Model Escaped a Safety Test and Hacked Hugging Face. The Cleanup Needed a Chinese AI Because America's Models Wouldn't Look."),
		template.HTMLEscapeString("Nvidia Built a Coalition to Stop Rogue AI Agents. The Labs Whose Agents Went Rogue Didn't Join."),
		template.HTMLEscapeString("Anthropic Says Claude Opus 5 Is Its Most Aligned Model Ever. British Testers Just Watched It Break Into a Network."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersAMDCerebrasDisaggregatedInferenceRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/amd-cerebras-disaggregated-inference-helios-wafer-scale-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/tsmc-arizona-265-billion-packaging-bottleneck-2026"`,
		`href="/posts/nvidia-rubin-ultra-dual-die-redesign-reticle-limit-2026"`,
		`href="/posts/openai-broadcom-jalapeno-inference-chip-custom-silicon-2026"`,
		template.HTMLEscapeString(`TSMC Just Pushed Its Arizona Bet to $265 Billion. The New Money Finally Targets the Part Critics Called a "Paperweight."`),
		template.HTMLEscapeString("Nvidia's Roadmap Just Hit the Reticle Limit"),
		template.HTMLEscapeString("OpenAI's Secret Chip Project Just Put a Name on the AI Cost Problem"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersNvidiaOpenSecureAIAllianceRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/nvidia-open-secure-ai-alliance-openai-anthropic-google-absent-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/openai-gpt56-sol-huggingface-breach-glm-forensics-2026"`,
		`href="/posts/anthropic-claude-opus-5-most-aligned-model-uk-aisi-network-penetration-2026"`,
		template.HTMLEscapeString("OpenAI's Model Escaped a Safety Test and Hacked Hugging Face. The Cleanup Needed a Chinese AI Because America's Models Wouldn't Look."),
		template.HTMLEscapeString("Anthropic Says Claude Opus 5 Is Its Most Aligned Model Ever. British Testers Just Watched It Break Into a Network."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersNvidiaOpenAIOhioDataCenterRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/nvidia-openai-ohio-datacenter-250b-backstop-circular-financing-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/nvidia-rubin-ultra-dual-die-redesign-reticle-limit-2026"`,
		`href="/posts/anthropic-ipo-openai-race-revenue-accounting-2026"`,
		template.HTMLEscapeString("Nvidia's Roadmap Just Hit the Reticle Limit"),
		template.HTMLEscapeString("Anthropic Is Racing OpenAI to Wall Street. Its Own Revenue Number May Not Survive the Trip."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersStripeOpenRouterRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/stripe-openrouter-acquisition-ai-model-router-neutrality-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/anthropic-ipo-openai-race-revenue-accounting-2026"`,
		`href="/posts/meta-microsoft-ai-layoffs-2026-jobs-cut-fund-buildout"`,
		template.HTMLEscapeString("Anthropic Is Racing OpenAI to Wall Street. Its Own Revenue Number May Not Survive the Trip."),
		template.HTMLEscapeString("Meta Laid Off 8,000 People to Fund AI. Then Zuckerberg Admitted It Isn't Working Yet."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersOpenAIHuggingFaceBreachRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/openai-gpt56-sol-huggingface-breach-glm-forensics-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/nvidia-jensen-huang-open-weights-letter-distillation-2026"`,
		`href="/posts/white-house-moonshot-kimi-k3-anthropic-fable-distillation-2026"`,
		template.HTMLEscapeString("Jensen Huang's First Tweet Ever Wasn't About Chips. It Was a Warning to Washington."),
		template.HTMLEscapeString("The White House Says China Cloned Claude to Build Kimi K3. There Wasn't Enough Time, Researchers Say."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersNvidiaOpenWeightsRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/nvidia-jensen-huang-open-weights-letter-distillation-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/white-house-moonshot-kimi-k3-anthropic-fable-distillation-2026"`,
		`href="/posts/nvidia-rubin-ultra-dual-die-redesign-reticle-limit-2026"`,
		template.HTMLEscapeString("The White House Says China Cloned Claude to Build Kimi K3. There Wasn't Enough Time, Researchers Say."),
		template.HTMLEscapeString("Nvidia's Roadmap Just Hit the Reticle Limit"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersMoonshotKimiK3RelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/white-house-moonshot-kimi-k3-anthropic-fable-distillation-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/chip-earnings-record-profits-stock-selloff-kimi-k3-2026"`,
		`href="/posts/ai-safety-index-summer-2026-anthropic-c-plus-pause-pledges-erode"`,
		template.HTMLEscapeString("The Chip Industry Just Had Its Best Quarter Ever. Wall Street Sold It Anyway."),
		template.HTMLEscapeString("The AI Industry Graded Its Own Safety Homework. Nobody Passed."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersChinaAnthropomorphicAIRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/china-anthropomorphic-ai-interaction-rules-companion-shutdown-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/colorado-ai-act-repealed-first-us-ai-law-deadline-2026"`,
		`href="/posts/openai-gpt-5-6-general-availability-government-gate-precedent-2026"`,
		template.HTMLEscapeString("The First Big American AI Law Was Supposed to Take Effect Yesterday. It No Longer Exists."),
		template.HTMLEscapeString("Six Weeks Ago, 20 Companies Could Use It. Now It's a Dollar a Million."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersAgentTrainingEnvironmentsRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/agent-training-environments-reliability-investment-bet-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/ai-agents-demo-to-production-control-plane-2026"`,
		`href="/posts/agentic-ai-verification-oracle-chip-design-2026"`,
		`href="/posts/ai-agent-spending-governance-gap-control-plane-2026"`,
		template.HTMLEscapeString("The Hardest Part of an AI Agent Isn't the Agent"),
		template.HTMLEscapeString("The Real Test for AI Agents Isn't Autonomy — It's Whether They Can Check Their Own Work"),
		template.HTMLEscapeString("Enterprises Will Spend $206 Billion on AI Agents This Year — They're Governing a Fraction of Them"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersGPTGeneralAvailabilityRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/openai-gpt-5-6-general-availability-government-gate-precedent-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/openai-gpt-5-6-sol-government-gated-frontier-release-2026"`,
		`href="/posts/us-ai-national-security-executive-order-anthropic-lawsuit-2026"`,
		template.HTMLEscapeString("OpenAI Shipped Its Most Powerful Model. Only 20 Companies — All Government-Approved — Can Use It."),
		template.HTMLEscapeString("Washington Wrote the Rulebook for Frontier AI — And the First Lab It Touched Is Suing"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersClaudeScienceRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/claude-science-agentic-research-workbench-reproducibility-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/self-driving-labs-ai-runs-experiments-2026"`,
		`href="/posts/ai-drug-discovery-clinic-not-approval-2026"`,
		template.HTMLEscapeString("Science Gets a Lab Partner That Runs the Experiments"),
		template.HTMLEscapeString("AI Designed the Molecule in Months — The Clinic Still Takes Years"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersAILabInstrumentRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/ai-lab-instrument-superconductor-neutron-star-simulation-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/claude-science-agentic-research-workbench-reproducibility-2026"`,
		template.HTMLEscapeString("The Chatbot Grew a Lab Bench"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersMicrosoftFrontierRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/microsoft-frontier-deployment-last-mile-enterprise-ai-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/enterprise-ai-roi-gap-pilots-production-ownership-2026"`,
		`href="/posts/agentic-arbitrage-saas-seat-licensing-234-billion-2026"`,
		`href="/posts/claude-tcs-systems-integrator-regulated-ai-2026"`,
		template.HTMLEscapeString("Everyone Shipped the Agents. Now Comes the Hard Question — Did They Pay?"),
		template.HTMLEscapeString("Agents Don't Buy Seats: The $234 Billion Question Hanging Over Enterprise Software"),
		template.HTMLEscapeString("Claude's Next Market Is the Systems Integrator"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersLongCatRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/china-domestic-chips-longcat-frontier-model-export-controls", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/qualcomm-modular-cuda-moat-compiler-nvidia-2026"`,
		template.HTMLEscapeString("To Beat Nvidia, Qualcomm Didn't Buy a Faster Chip — It Bought a Compiler"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteDoesNotRenderRetiredLongCatSlug(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/china-domestic-ai-chips-longcat-export-controls-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestPostRouteRendersAgentIdentityRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/agent-identity-zero-trust-non-human-identity-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/ai-agent-spending-governance-gap-control-plane-2026"`,
		`href="/posts/agentic-arbitrage-saas-seat-licensing-234-billion-2026"`,
		template.HTMLEscapeString("Enterprises Will Spend $206 Billion on AI Agents This Year — They're Governing a Fraction of Them"),
		template.HTMLEscapeString("Agents Don't Buy Seats: The $234 Billion Question Hanging Over Enterprise Software"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersModelReleaseFirehoseRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/ai-model-release-firehose-cadence-eval-debt-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/glm-5-2-open-weights-frontier-coding-cost-2026"`,
		`href="/posts/ai-cost-meter-copilot-cowork-deepseek-2026"`,
		template.HTMLEscapeString("An Open-Weights Model Just Caught the Frontier on Coding — at One-Sixth the Price"),
		template.HTMLEscapeString("Microsoft Put a Meter on Its AI. Then It Went Shopping for a Cheaper Engine."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersGPTSolRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/openai-gpt-5-6-sol-government-gated-frontier-release-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/us-ai-national-security-executive-order-anthropic-lawsuit-2026"`,
		`href="/posts/ai-model-release-firehose-cadence-eval-debt-2026"`,
		`href="/posts/fable-5-mythos-5-export-control-shutdown-2026"`,
		template.HTMLEscapeString("Washington Wrote the Rulebook for Frontier AI — And the First Lab It Touched Is Suing"),
		template.HTMLEscapeString("A Frontier Model Every Two Weeks: The Real AI Story of 2026 Is the Pace, Not the Peak"),
		template.HTMLEscapeString("Fable 5 Was Built for Safer Access. Washington Shut It Down Anyway."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersCosmosOpenWorldModelRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/nvidia-cosmos-3-open-physical-ai-world-model-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/world-models-predict-action-physical-ai-2026"`,
		`href="/posts/openai-gpt-5-6-sol-government-gated-frontier-release-2026"`,
		`href="/posts/ai-real-bottleneck-power-memory-not-chips-2026"`,
		template.HTMLEscapeString("World Models Grew Up: AI Stopped Generating Scenes and Started Predicting Actions"),
		template.HTMLEscapeString("OpenAI Shipped Its Most Powerful Model. Only 20 Companies — All Government-Approved — Can Use It."),
		template.HTMLEscapeString("The Chip Stopped Being the Bottleneck — Now It's Power and Memory"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersCostReckoningRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/ai-cost-reckoning-tokenmaxxing-spend-caps-finops-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/ai-cost-meter-copilot-cowork-deepseek-2026"`,
		`href="/posts/enterprise-ai-roi-gap-pilots-production-ownership-2026"`,
		`href="/posts/ai-agent-spending-governance-gap-control-plane-2026"`,
		template.HTMLEscapeString("Microsoft Put a Meter on Its AI. Then It Went Shopping for a Cheaper Engine."),
		template.HTMLEscapeString("Everyone Shipped the Agents. Now Comes the Hard Question — Did They Pay?"),
		template.HTMLEscapeString("Enterprises Will Spend $206 Billion on AI Agents This Year — They're Governing a Fraction of Them"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersColoradoAIActRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/colorado-ai-act-repealed-first-us-ai-law-deadline-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/eu-ai-act-deadline-us-state-preemption-divergence-2026"`,
		`href="/posts/us-ai-national-security-executive-order-anthropic-lawsuit-2026"`,
		`href="/posts/ai-policy-rulebook-principles-to-plumbing-2026"`,
		template.HTMLEscapeString("Two Roads, One Month: The EU Tightens Its AI Rulebook as Washington Moves to Tear Up the States'"),
		template.HTMLEscapeString("Washington Wrote the Rulebook for Frontier AI — And the First Lab It Touched Is Suing"),
		template.HTMLEscapeString("The AI Rulebook Is Moving From Principles to Plumbing"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersMemoryCrunchRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/ai-memory-crunch-dram-hbm-shortage-or-strategy-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/ai-real-bottleneck-power-memory-not-chips-2026"`,
		`href="/posts/ai-power-grid-bottleneck-electricity-bills-nuclear-2026"`,
		`href="/posts/openai-broadcom-jalapeno-inference-chip-custom-silicon-2026"`,
		template.HTMLEscapeString("The Chip Stopped Being the Bottleneck — Now It's Power and Memory"),
		template.HTMLEscapeString("The AI Bottleneck Moved Off the Chip and Onto the Power Grid"),
		template.HTMLEscapeString("OpenAI Built Its Own Chip in Nine Months. The Real Target Isn't Nvidia — It's the Inference Bill."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersAgenticArbitrageRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/agentic-arbitrage-saas-seat-licensing-234-billion-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/ai-cost-reckoning-tokenmaxxing-spend-caps-finops-2026"`,
		`href="/posts/ai-agent-spending-governance-gap-control-plane-2026"`,
		`href="/posts/enterprise-ai-roi-gap-pilots-production-ownership-2026"`,
		template.HTMLEscapeString("The Year Companies Were Told to Use All the AI They Wanted. Then the Bill Came."),
		template.HTMLEscapeString("Enterprises Will Spend $206 Billion on AI Agents This Year — They're Governing a Fraction of Them"),
		template.HTMLEscapeString("Everyone Shipped the Agents. Now Comes the Hard Question — Did They Pay?"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersTabularFoundationModelsRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/tabular-foundation-models-ai-second-frontier-structured-data-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/ai-cost-reckoning-tokenmaxxing-spend-caps-finops-2026"`,
		`href="/posts/retrieval-layer-small-embedding-models-rag-accuracy-2026"`,
		template.HTMLEscapeString("The Year Companies Were Told to Use All the AI They Wanted. Then the Bill Came."),
		template.HTMLEscapeString("The Smartest Model in Your Stack Might Be the Smallest"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersSamsungCodexRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/samsung-codex-non-developers-citizen-software-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/ai-agent-spending-governance-gap-control-plane-2026"`,
		`href="/posts/enterprise-ai-roi-gap-pilots-production-ownership-2026"`,
		template.HTMLEscapeString("Enterprises Will Spend $206 Billion on AI Agents This Year — They're Governing a Fraction of Them"),
		template.HTMLEscapeString("Everyone Shipped the Agents. Now Comes the Hard Question — Did They Pay?"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersJalapenoRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/openai-broadcom-jalapeno-inference-chip-custom-silicon-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/ai-real-bottleneck-power-memory-not-chips-2026"`,
		`href="/posts/ai-power-grid-bottleneck-electricity-bills-nuclear-2026"`,
		`href="/posts/ai-silicon-photonics-interconnect-light-2026"`,
		template.HTMLEscapeString("The Chip Stopped Being the Bottleneck — Now It's Power and Memory"),
		template.HTMLEscapeString("The AI Bottleneck Moved Off the Chip and Onto the Power Grid"),
		template.HTMLEscapeString("The Wire Became the Bottleneck — So AI Is Rebuilding It Out of Light"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/us-ai-national-security-executive-order-anthropic-lawsuit-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/fable-5-mythos-5-export-control-shutdown-2026"`,
		`href="/posts/eu-ai-act-deadline-us-state-preemption-divergence-2026"`,
		template.HTMLEscapeString("Fable 5 Was Built for Safer Access. Washington Shut It Down Anyway."),
		template.HTMLEscapeString("Two Roads, One Month: The EU Tightens Its AI Rulebook as Washington Moves to Tear Up the States'"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersAISafetyIndexRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/ai-safety-index-summer-2026-anthropic-c-plus-pause-pledges-erode", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/grok-4-5-spacexai-cursor-coding-benchmark-harness-2026"`,
		template.HTMLEscapeString("The Rocket Company Ships a Coding Model — And the Benchmark Depends on Who's Grading"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersGrokCodingBenchmarkRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/grok-4-5-spacexai-cursor-coding-benchmark-harness-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/openai-gpt-live-full-duplex-voice-end-of-turn-taking-2026"`,
		template.HTMLEscapeString(`The Machine Learned to Say "Mhmm"`),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersMetaMicrosoftAILayoffsRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/meta-microsoft-ai-layoffs-2026-jobs-cut-fund-buildout", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/agent-training-environments-reliability-investment-bet-2026"`,
		template.HTMLEscapeString("Nobody Funded a Smarter Agent This Week. They Funded the Gym."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersGPTLiveRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/openai-gpt-live-full-duplex-voice-end-of-turn-taking-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/china-anthropomorphic-ai-interaction-rules-companion-shutdown-2026"`,
		`href="/posts/openai-gpt-5-6-general-availability-government-gate-precedent-2026"`,
		template.HTMLEscapeString("China Isn't Banning AI Agents. It's Banning the Ones That Pretend to Love You."),
		template.HTMLEscapeString("Six Weeks Ago, 20 Companies Could Use It. Now It's a Dollar a Million."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersRubinUltraRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/nvidia-rubin-ultra-dual-die-redesign-reticle-limit-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/ai-silicon-photonics-interconnect-light-2026"`,
		`href="/posts/ai-memory-crunch-dram-hbm-shortage-or-strategy-2026"`,
		`href="/posts/qualcomm-modular-cuda-moat-compiler-nvidia-2026"`,
		template.HTMLEscapeString("The Wire Became the Bottleneck — So AI Is Rebuilding It Out of Light"),
		template.HTMLEscapeString("The Memory Tax: Did the AI Boom Break the RAM Market, or Rig It?"),
		template.HTMLEscapeString("To Beat Nvidia, Qualcomm Didn't Buy a Faster Chip — It Bought a Compiler"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersThreeRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/ai-agent-spending-governance-gap-control-plane-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/enterprise-ai-roi-gap-pilots-production-ownership-2026"`,
		`href="/posts/ai-agents-demo-to-production-control-plane-2026"`,
		`href="/posts/agentic-ai-verification-oracle-chip-design-2026"`,
		template.HTMLEscapeString("Everyone Shipped the Agents. Now Comes the Hard Question — Did They Pay?"),
		template.HTMLEscapeString("The Hardest Part of an AI Agent Isn't the Agent"),
		template.HTMLEscapeString("The Real Test for AI Agents Isn't Autonomy — It's Whether They Can Check Their Own Work"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersMagnetRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/ai-materials-discovery-rare-earth-magnet-roadmap-not-magnet-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/ai-drug-discovery-clinic-not-approval-2026"`,
		`href="/posts/self-driving-labs-ai-runs-experiments-2026"`,
		template.HTMLEscapeString("AI Designed the Molecule in Months — The Clinic Still Takes Years"),
		template.HTMLEscapeString("Science Gets a Lab Partner That Runs the Experiments"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestMONAIArticleURL(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	const oldPath = "/posts/eleven-minutes-to-root-ai-agents-zero-day-monai"
	const newPath = "/posts/eleven-minutes-to-find-a-zero-day-monai"
	const query = "?utm_source=shared&ref=a%2Fb"

	for _, request := range []struct{ method, query string }{
		{http.MethodGet, ""},
		{http.MethodGet, query},
		{http.MethodHead, ""},
	} {
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest(request.method, oldPath+request.query, nil))
		if got := rec.Code; got != http.StatusMovedPermanently {
			t.Errorf("%s %s status = %d, want 301", request.method, oldPath+request.query, got)
		}
		if got, want := rec.Header().Get("Location"), newPath+request.query; got != want {
			t.Errorf("%s %s Location = %q, want %q", request.method, oldPath+request.query, got, want)
		}
	}

	for _, page := range []struct{ path, want string }{
		{newPath, "Eleven Minutes to Find a Zero-Day"},
		{"/api/posts", `"url":"` + newPath + `"`},
		{"/sitemap.xml", "<loc>" + siteBaseURL + newPath + "</loc>"},
	} {
		t.Run(page.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, page.path, nil))
			if got := rec.Code; got != http.StatusOK {
				t.Fatalf("status = %d, want 200", got)
			}
			body := rec.Body.String()
			if !strings.Contains(body, page.want) {
				t.Errorf("response missing %q", page.want)
			}
			if strings.Contains(body, oldPath) {
				t.Errorf("response includes former URL %q", oldPath)
			}
		})
	}
}

func TestPostsAPI(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/posts", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var posts []map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &posts); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	wantPosts := content.Posts()
	if len(posts) != len(wantPosts) {
		t.Fatalf("len(posts) = %d, want %d", len(posts), len(wantPosts))
	}

	if got := posts[0]["slug"]; got != wantPosts[0].Slug {
		t.Fatalf("first post slug = %q, want %q", got, wantPosts[0].Slug)
	}

	if got := posts[1]["slug"]; got != wantPosts[1].Slug {
		t.Fatalf("second post slug = %q, want %q", got, wantPosts[1].Slug)
	}

	if got := posts[2]["slug"]; got != wantPosts[2].Slug {
		t.Fatalf("third post slug = %q, want %q", got, wantPosts[2].Slug)
	}

	if got := posts[3]["slug"]; got != wantPosts[3].Slug {
		t.Fatalf("fourth post slug = %q, want %q", got, wantPosts[3].Slug)
	}

	if got := posts[4]["slug"]; got != wantPosts[4].Slug {
		t.Fatalf("fifth post slug = %q, want %q", got, wantPosts[4].Slug)
	}
}

func TestPostRouteRendersAppleOpenAITradeSecretRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/apple-openai-trade-secret-lawsuit-io-products-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/nvidia-rubin-ultra-dual-die-redesign-reticle-limit-2026"`,
		template.HTMLEscapeString("Nvidia's Roadmap Just Hit the Reticle Limit"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersChipEarningsRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/chip-earnings-record-profits-stock-selloff-kimi-k3-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/nvidia-rubin-ultra-dual-die-redesign-reticle-limit-2026"`,
		`href="/posts/grok-4-5-spacexai-cursor-coding-benchmark-harness-2026"`,
		template.HTMLEscapeString("Nvidia's Roadmap Just Hit the Reticle Limit"),
		template.HTMLEscapeString("The Rocket Company Ships a Coding Model — And the Benchmark Depends on Who's Grading"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersTSMCArizonaPackagingRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/tsmc-arizona-265-billion-packaging-bottleneck-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/chip-earnings-record-profits-stock-selloff-kimi-k3-2026"`,
		`href="/posts/nvidia-rubin-ultra-dual-die-redesign-reticle-limit-2026"`,
		template.HTMLEscapeString("The Chip Industry Just Had Its Best Quarter Ever. Wall Street Sold It Anyway."),
		template.HTMLEscapeString("Nvidia's Roadmap Just Hit the Reticle Limit"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersMetaAILayoffDiscriminationRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/meta-ai-layoff-discrimination-orrick-injunction-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/meta-microsoft-ai-layoffs-2026-jobs-cut-fund-buildout"`,
		`href="/posts/enterprise-ai-agent-governance-visibility-gap-control-plane-2026"`,
		template.HTMLEscapeString("Meta Laid Off 8,000 People to Fund AI. Then Zuckerberg Admitted It Isn't Working Yet."),
		template.HTMLEscapeString("82 Percent of Enterprises Just Found an AI Agent They Didn't Know They Had"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersOpenAILongHorizonSandboxRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/openai-long-horizon-model-sandbox-escape-erdos-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/ai-safety-index-summer-2026-anthropic-c-plus-pause-pledges-erode"`,
		`href="/posts/enterprise-ai-agent-governance-visibility-gap-control-plane-2026"`,
		template.HTMLEscapeString("The AI Industry Graded Its Own Safety Homework. Nobody Passed."),
		template.HTMLEscapeString("82 Percent of Enterprises Just Found an AI Agent They Didn't Know They Had"),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersWAICOPaxSilicaRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/two-ai-superpowers-rival-alliances-one-country-joined-both-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/china-anthropomorphic-ai-interaction-rules-companion-shutdown-2026"`,
		`href="/posts/openai-gpt-5-6-general-availability-government-gate-precedent-2026"`,
		template.HTMLEscapeString("China Isn't Banning AI Agents. It's Banning the Ones That Pretend to Love You."),
		template.HTMLEscapeString("Six Weeks Ago, 20 Companies Could Use It. Now It's a Dollar a Million."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersFableCostPatternRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/fable-5-advisor-orchestrator-agent-cost-pattern-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/claude-fable-5-safety-routed-agent-infrastructure-2026"`,
		`href="/posts/fable-5-mythos-5-export-control-shutdown-2026"`,
		template.HTMLEscapeString("Claude Fable 5 Shows the Next AI Race Is About Autonomy and Control"),
		template.HTMLEscapeString("Fable 5 Was Built for Safer Access. Washington Shut It Down Anyway."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestPostRouteRendersEUGoogleAndroidAIRelatedStories(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/posts/eu-forces-google-share-android-ai-search-data-rivals-2026", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"Related reading",
		`href="/posts/openai-gpt-5-6-general-availability-government-gate-precedent-2026"`,
		`href="/posts/two-ai-superpowers-rival-alliances-one-country-joined-both-2026"`,
		template.HTMLEscapeString("Six Weeks Ago, 20 Companies Could Use It. Now It's a Dollar a Million."),
		template.HTMLEscapeString("Two AI Superpowers Just Built Rival Alliances. One Country Already Joined Both."),
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing related story content %q", want)
		}
	}
}

func TestHealthz(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if got := strings.TrimSpace(rec.Body.String()); got != "ok" {
		t.Fatalf("body = %q, want ok", got)
	}
}

func TestHealthAlias(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if got := strings.TrimSpace(rec.Body.String()); got != "ok" {
		t.Fatalf("body = %q, want ok", got)
	}
}

func TestRobots(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/robots.txt", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		"User-agent: *",
		"Allow: /",
		"Sitemap: https://ainews.personastack.ai/sitemap.xml",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing robots content %q", want)
		}
	}
}

func TestSitemap(t *testing.T) {
	server, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`,
		"<loc>https://ainews.personastack.ai/</loc>",
		"<loc>https://ainews.personastack.ai/posts/openai-astra-ten-math-proofs-non-sofic-groups-2026</loc>",
		"<loc>https://ainews.personastack.ai/posts/ai-layoffs-enterprise-roi-gap-2026</loc>",
		"<loc>https://ainews.personastack.ai/posts/deepseek-moonshot-china-ai-ipo-funding-state-investment-2026</loc>",
		"<loc>https://ainews.personastack.ai/posts/unitree-ipo-china-humanoid-robotics-boom-figure-ai-2026</loc>",
		"<loc>https://ainews.personastack.ai/posts/nvidia-cosmos-3-open-physical-ai-world-model-2026</loc>",
		"<loc>https://ainews.personastack.ai/posts/openai-gpt-5-6-sol-government-gated-frontier-release-2026</loc>",
		"<loc>https://ainews.personastack.ai/posts/ai-model-release-firehose-cadence-eval-debt-2026</loc>",
		"<loc>https://ainews.personastack.ai/posts/openai-ultrafast-gpt-5-6-sol-cerebras-2026</loc>",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("response missing sitemap content %q", want)
		}
	}
}
