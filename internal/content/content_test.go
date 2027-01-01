package content

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func containsSlug(posts []Post, slug string) bool {
	for _, post := range posts {
		if post.Slug == slug {
			return true
		}
	}

	return false
}

func TestPostsReturnsPublishedPosts(t *testing.T) {
	got := Posts()
	if len(got) == 0 {
		t.Fatal("Posts() returned no posts")
	}

	for _, post := range got {
		if post.Title == "" {
			t.Fatal("Posts() returned a post with an empty title")
		}
		if post.Slug == "" {
			t.Fatal("Posts() returned a post with an empty slug")
		}
		if post.Date == "" {
			t.Fatalf("post %q has an empty date", post.Slug)
		}
		if len(post.Sections) == 0 {
			t.Fatalf("post %q has no sections", post.Slug)
		}
	}
}

func TestPostsHaveUniqueSlugs(t *testing.T) {
	seen := make(map[string]bool)
	for _, post := range posts {
		if seen[post.Slug] {
			t.Fatalf("duplicate post slug %q", post.Slug)
		}
		seen[post.Slug] = true
	}
}

func TestJanuary2TencentHy41FlashPublication(t *testing.T) {
	publicationDate := time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(publicationDate.Add(-time.Nanosecond)), tencentHy41FlashSlug) {
		t.Fatal("Tencent Hy4.1 flash article appeared before January 2 UTC")
	}
	published := publishedPosts(publicationDate)
	if len(published) < 3 || published[0].Slug != tencentHy41FlashSlug || published[1].Slug != kandinsky3DSlug || published[2].Slug != kimiFlashCacheSlug {
		t.Fatal("Tencent, Kandinsky3D and Kimi Flash must lead the catalog in that order")
	}
	if post := published[0]; post.Date != "January 2, 2027" || post.Tag != "Agents" {
		t.Fatalf("Tencent Hy4.1 flash article date = %q, tag = %q", post.Date, post.Tag)
	}
}

func TestJanuary1ArticlePublicationOrder(t *testing.T) {
	publicationDate := time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)
	before := publishedPosts(publicationDate.Add(-time.Nanosecond))
	if containsSlug(before, kandinsky3DSlug) || containsSlug(before, kimiFlashCacheSlug) {
		t.Fatal("a January 1 article appeared before January 1 UTC")
	}
	published := publishedPosts(publicationDate)
	if len(published) < 3 || published[0].Slug != kandinsky3DSlug || published[1].Slug != kimiFlashCacheSlug || published[2].Slug != inclusionAIAirPreviewSlug {
		t.Fatal("Kandinsky3D, Kimi Flash and InclusionAI must lead the catalog in that order")
	}
	for _, post := range published[:2] {
		if post.Date != "January 1, 2027" || post.Tag != "Models" {
			t.Errorf("%s date = %q, tag = %q", post.Slug, post.Date, post.Tag)
		}
	}
}

func TestDecember31ArticlePublicationOrder(t *testing.T) {
	publicationDate := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	before := publishedPosts(publicationDate.Add(-time.Nanosecond))
	if containsSlug(before, inclusionAIAirPreviewSlug) || containsSlug(before, epochLaptopModelGapSlug) {
		t.Fatal("a December 31 article appeared before December 31 UTC")
	}
	published := publishedPosts(publicationDate)
	if len(published) < 2 || published[0].Slug != inclusionAIAirPreviewSlug || published[1].Slug != epochLaptopModelGapSlug {
		t.Fatal("InclusionAI and Epoch AI must lead the December 31 catalog in that order")
	}
	if post := published[0]; post.Date != "December 31, 2026" || post.Tag != "Models" {
		t.Fatalf("InclusionAI article date = %q, tag = %q", post.Date, post.Tag)
	}
	if post := published[1]; post.Date != "December 31, 2026" || post.Tag != "Research" {
		t.Fatalf("laptop AI article date = %q, tag = %q", post.Date, post.Tag)
	}
}

func TestDecember30TinyASRArticlePublication(t *testing.T) {
	publicationDate := time.Date(2026, time.December, 30, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(publicationDate.Add(-time.Second)), tinyASRSlug) {
		t.Fatal("TinyASR article appeared before December 30 UTC")
	}
	published := publishedPosts(publicationDate)
	if len(published) == 0 || published[0].Slug != tinyASRSlug {
		t.Fatal("TinyASR article must lead the December 30 edition")
	}
	post, ok := FindBySlug(tinyASRSlug)
	if !ok || post.Date != "December 30, 2026" || post.Tag != "Open Source" {
		t.Fatalf("TinyASR article lookup found = %t, date = %q, tag = %q", ok, post.Date, post.Tag)
	}
}

func TestDecember29SKHynixHBM4EArticlePublication(t *testing.T) {
	publicationDate := time.Date(2026, time.December, 29, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(publicationDate.Add(-time.Second)), skHynixHBM4ESlug) {
		t.Fatal("SK hynix HBM4E article appeared before December 29 UTC")
	}
	published := publishedPosts(publicationDate)
	if len(published) == 0 || published[0].Slug != skHynixHBM4ESlug {
		t.Fatal("SK hynix HBM4E article must lead the December 29 edition")
	}
	post, ok := FindBySlug(skHynixHBM4ESlug)
	if !ok || post.Date != "December 29, 2026" || post.Tag != "Hardware" {
		t.Fatalf("SK hynix HBM4E article lookup found = %t, date = %q, tag = %q", ok, post.Date, post.Tag)
	}
}

func TestDecember28OpenMOSSArticlePublication(t *testing.T) {
	publicationDate := time.Date(2026, time.December, 28, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(publicationDate.Add(-time.Second)), openMOSSSlug) {
		t.Fatal("OpenMOSS article appeared before December 28 UTC")
	}
	published := publishedPosts(publicationDate)
	if len(published) == 0 || published[0].Slug != openMOSSSlug {
		t.Fatal("OpenMOSS article must lead the December 28 edition")
	}
	post := published[0]
	if post.Date != "December 28, 2026" || post.Tag != "Robotics" {
		t.Fatalf("OpenMOSS article date = %q, tag = %q", post.Date, post.Tag)
	}
}

func TestDecember27DeepRSIArticlePublication(t *testing.T) {
	publicationDate := time.Date(2026, time.December, 27, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(publicationDate.Add(-time.Second)), deepRSISlug) {
		t.Fatal("DeepRSI article appeared before December 27 UTC")
	}
	published := publishedPosts(publicationDate)
	if len(published) == 0 || published[0].Slug != deepRSISlug {
		t.Fatal("DeepRSI article must lead the December 27 edition")
	}
	post, ok := FindBySlug(deepRSISlug)
	if !ok || post.Date != "December 27, 2026" || post.Tag != "Research" {
		t.Fatalf("DeepRSI article lookup found = %t, date = %q, tag = %q", ok, post.Date, post.Tag)
	}
}

func TestDecember26EIM1ArticlePublication(t *testing.T) {
	publicationDate := time.Date(2026, time.December, 26, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(publicationDate.Add(-time.Second)), eim1Slug) {
		t.Fatal("EIM-1 article appeared before December 26 UTC")
	}
	published := publishedPosts(publicationDate)
	if len(published) == 0 || published[0].Slug != eim1Slug {
		t.Fatal("EIM-1 article must lead the December 26 edition")
	}
	post, ok := FindBySlug(eim1Slug)
	if !ok || post.Date != "December 26, 2026" || post.Tag != "AI Safety" {
		t.Fatalf("EIM-1 article lookup found = %t, date = %q, tag = %q", ok, post.Date, post.Tag)
	}
}

func TestDecember21ReverseAcquihireArticlePublication(t *testing.T) {
	publicationDate := time.Date(2026, time.December, 21, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(publicationDate.Add(-time.Second)), reverseAcquihireSlug) {
		t.Fatal("follow-up appeared before December 21 UTC")
	}
	published := publishedPosts(publicationDate)
	if len(published) == 0 || published[0].Slug != reverseAcquihireSlug {
		t.Fatal("follow-up must lead the December 21 edition")
	}
	post := published[0]
	if post.Date != "December 21, 2026" || post.Tag != "Policy" {
		t.Fatalf("follow-up date = %q, tag = %q", post.Date, post.Tag)
	}
	if len(post.Related) != 1 || post.Related[0].Slug != "nvidia-poolside-6-billion-model-factory-license-2026" {
		t.Fatalf("follow-up links = %#v, want the corrected Poolside article", post.Related)
	}
}

func TestNovember28NvidiaArticlePublication(t *testing.T) {
	const slug = "nvidia-huang-reinstated-ceo"
	publicationDate := time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(publicationDate.Add(-time.Second)), slug) {
		t.Fatal("article appeared before November 28 UTC")
	}
	published := publishedPosts(publicationDate)
	if len(published) == 0 || published[0].Slug != slug {
		t.Fatal("article must lead the November 28 edition")
	}
	post, ok := FindBySlug(slug)
	if !ok || post.Date != "November 28, 2026" || post.Tag != "Industry" {
		t.Fatalf("article lookup found = %t, date = %q, tag = %q", ok, post.Date, post.Tag)
	}
}

func TestNovember10ArticlesMetadataAndPublication(t *testing.T) {
	publicationDate := time.Date(2026, time.November, 10, 0, 0, 0, 0, time.UTC)
	for _, want := range []struct {
		slug, tag, related string
	}{
		{"openai-control-room-agent-kill-switch", "Safety", "openai-model-dns-sandbox-escape-offline-training-no-internet-2026"},
		{"claude-fable-5-2-mythos-5-2-price-cut-ahead-of-ipo-2026", "Models", "gemini-4-carbon-fairwind-cyber-defenders-first-gated-frontier-release-2026"},
	} {
		t.Run(want.slug, func(t *testing.T) {
			post, ok := FindBySlug(want.slug)
			if !ok {
				t.Fatal("approved article missing from slug lookup")
			}
			if post.Date != "November 10, 2026" || post.Tag != want.tag {
				t.Fatalf("date/tag = %q/%q, want November 10, 2026/%s", post.Date, post.Tag, want.tag)
			}
			if !containsSlug(publishedPosts(publicationDate), want.slug) || containsSlug(publishedPosts(publicationDate.AddDate(0, 0, -1)), want.slug) {
				t.Fatal("article must appear on November 10, not November 9")
			}
			if len(post.Related) != 1 || post.Related[0].Slug != want.related {
				t.Fatalf("related links = %#v, want %s", post.Related, want.related)
			}
			if _, ok := FindBySlug(want.related); !ok {
				t.Fatal("related article does not resolve")
			}
			if len(post.Sections) != 8 {
				t.Fatalf("sections = %d, want intro, six headings and Sources", len(post.Sections))
			}
			sources := post.Sections[len(post.Sections)-1]
			if sources.Heading != "Sources" || len(sources.Paragraphs) != 4 {
				t.Fatal("article must retain its four public sources")
			}
		})
	}
}

func TestSeptember2ChatGPTEpicHealthcareArticleMetadataAndPublication(t *testing.T) {
	const slug = "openai-chatgpt-epic-ehr-325-million-patient-records-2026"

	var post Post
	for _, candidate := range posts {
		if candidate.Slug == slug {
			post = candidate
			break
		}
	}
	if post.Slug == "" {
		t.Fatal("September 2 ChatGPT Epic healthcare article is missing")
	}
	if post.Date != "September 2, 2026" {
		t.Fatalf("article date = %q, want September 2, 2026", post.Date)
	}
	if post.Tag != "Healthcare" {
		t.Fatalf("article tag = %q, want Healthcare", post.Tag)
	}
	if len(post.Related) != 2 {
		t.Fatalf("related links = %d, want 2", len(post.Related))
	}
	if post.Related[0].Slug != "medical-ai-specialist-moat-llm-benchmark-2026" || post.Related[1].Slug != "healthcare-ai-operating-office-cms-2026" {
		t.Fatalf("related links = %#v, want the two requested Healthcare posts", post.Related)
	}
	publicationDate := time.Date(2026, time.September, 2, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(publicationDate), slug) {
		t.Fatalf("article %q is not published on September 2, 2026", slug)
	}
	if containsSlug(publishedPosts(publicationDate.AddDate(0, 0, -1)), slug) {
		t.Fatalf("article %q is published before September 2, 2026", slug)
	}
	if got := post.Sections[len(post.Sections)-1].Heading; got != "Sources" {
		t.Fatalf("final section = %q, want Sources", got)
	}
}

func TestAugust31ClaudeProteinDesignArticleMetadataAndPublication(t *testing.T) {
	const slug = "claude-autonomous-protein-design-48h-drug-discovery-14-of-15-2026"

	var post Post
	for _, candidate := range posts {
		if candidate.Slug == slug {
			post = candidate
			break
		}
	}
	if post.Slug == "" {
		t.Fatal("August 31 Claude protein design article is missing")
	}
	if post.Date != "August 31, 2026" {
		t.Fatalf("article date = %q, want August 31, 2026", post.Date)
	}
	if post.Tag != "Research" {
		t.Fatalf("article tag = %q, want Research", post.Tag)
	}
	if len(post.Related) != 3 {
		t.Fatalf("related links = %d, want 3", len(post.Related))
	}
	if !containsSlug(publishedPosts(time.Date(2026, time.August, 31, 0, 0, 0, 0, time.UTC)), slug) {
		t.Fatalf("article %q is not published on August 31, 2026", slug)
	}
	if containsSlug(publishedPosts(time.Date(2026, time.August, 30, 0, 0, 0, 0, time.UTC)), slug) {
		t.Fatalf("article %q is published before August 31, 2026", slug)
	}
}

func TestAugust31IncidentAndEnterpriseArticlesMetadataAndPublication(t *testing.T) {
	want := map[string]string{
		"when-claude-went-rogue-anthropic-security-breach":         "AI Safety",
		"enterprise-ai-reckoning-194-billion-12-percent-satisfied": "Enterprise",
	}

	publicationDate := time.Date(2026, time.August, 31, 0, 0, 0, 0, time.UTC)
	dayBefore := publicationDate.AddDate(0, 0, -1)
	for slug, tag := range want {
		var post Post
		for _, candidate := range posts {
			if candidate.Slug == slug {
				post = candidate
				break
			}
		}
		if post.Slug == "" {
			t.Fatalf("August 31 article %q is missing", slug)
		}
		if post.Date != "August 31, 2026" {
			t.Errorf("article %q date = %q, want August 31, 2026", slug, post.Date)
		}
		if post.Tag != tag {
			t.Errorf("article %q tag = %q, want %q", slug, post.Tag, tag)
		}
		if len(post.Related) != 3 {
			t.Errorf("article %q related links = %d, want 3", slug, len(post.Related))
		}
		if !containsSlug(publishedPosts(publicationDate), slug) {
			t.Errorf("article %q is not published on publication date", slug)
		}
		if containsSlug(publishedPosts(dayBefore), slug) {
			t.Errorf("article %q is published before publication date", slug)
		}
	}
}

func TestAugustBacklogArticlesArePresentInAuthoredOrder(t *testing.T) {
	postsBySlug := make(map[string]Post, len(posts))
	for _, post := range posts {
		postsBySlug[post.Slug] = post
	}

	backlog := []struct {
		slug string
		date string
	}{
		{"meta-muse-code-ai-coding-agent-2026", "August 7, 2026"},
		{"google-deepmind-hassabis-steps-down-jeff-dean-discovery-loop-2026", "August 11, 2026"},
		{"openai-daybreak-gpt-5-6-cyber-launch-2026", "August 11, 2026"},
		{"stanford-arc-evo-ai-designed-viruses-biosecurity-gap-2026", "August 12, 2026"},
	}

	for _, want := range backlog {
		post, ok := postsBySlug[want.slug]
		if !ok {
			t.Fatalf("backlog article %q is missing", want.slug)
		}
		if post.Date != want.date {
			t.Errorf("backlog article %q has date %q, want %q", want.slug, post.Date, want.date)
		}
	}
}

func TestAugust17AnthropicProfitArticleMetadata(t *testing.T) {
	var post Post
	for _, candidate := range posts {
		if candidate.Slug == "anthropic-q2-2026-11-5-billion-revenue-first-profit-ipo-2026" {
			post = candidate
			break
		}
	}
	if post.Slug == "" {
		t.Fatal("August 17 Anthropic profit article is missing")
	}
	if post.Date != "August 17, 2026" {
		t.Fatalf("article date = %q, want August 17, 2026", post.Date)
	}
	if post.Tag != "Economics" {
		t.Fatalf("article tag = %q, want Economics", post.Tag)
	}
	if len(post.Related) != 3 {
		t.Fatalf("related links = %d, want 3", len(post.Related))
	}
}

func TestAugust17ChatGPTAdsArticleMetadata(t *testing.T) {
	var post Post
	for _, candidate := range posts {
		if candidate.Slug == "chatgpt-ads-europe-openai-100-billion-2026" {
			post = candidate
			break
		}
	}
	if post.Slug == "" {
		t.Fatal("August 17 ChatGPT ads article is missing")
	}
	if post.Date != "August 17, 2026" {
		t.Fatalf("article date = %q, want August 17, 2026", post.Date)
	}
	if post.Tag != "Consumer" {
		t.Fatalf("article tag = %q, want Consumer", post.Tag)
	}
	if len(post.Related) != 2 {
		t.Fatalf("related links = %d, want 2", len(post.Related))
	}
}

func TestAugust18Gemini37FlashArticleMetadata(t *testing.T) {
	var post Post
	for _, candidate := range posts {
		if candidate.Slug == "google-gemini-3-7-flash-coding-benchmarks-2026" {
			post = candidate
			break
		}
	}
	if post.Slug == "" {
		t.Fatal("August 18 Gemini 3.7 Flash article is missing")
	}
	if post.Date != "August 18, 2026" {
		t.Fatalf("article date = %q, want August 18, 2026", post.Date)
	}
	if post.Tag != "Models" {
		t.Fatalf("article tag = %q, want Models", post.Tag)
	}
	if len(post.Related) != 3 {
		t.Fatalf("related links = %d, want 3", len(post.Related))
	}
}

func TestAugust18ObsidianAgentGovernanceArticleMetadata(t *testing.T) {
	var post Post
	for _, candidate := range posts {
		if candidate.Slug == "obsidian-security-85-million-ai-agent-governance-2026" {
			post = candidate
			break
		}
	}
	if post.Slug == "" {
		t.Fatal("August 18 Obsidian agent governance article is missing")
	}
	if post.Date != "August 18, 2026" {
		t.Fatalf("article date = %q, want August 18, 2026", post.Date)
	}
	if post.Tag != "Agents/Security" {
		t.Fatalf("article tag = %q, want Agents/Security", post.Tag)
	}
	if len(post.Related) != 4 {
		t.Fatalf("related links = %d, want 4", len(post.Related))
	}
}

func TestAugust19QueuedArticlesMetadata(t *testing.T) {
	want := map[string]string{
		"andon-labs-luna-ai-store-manager-fires-employee-2026": "Workforce",
		"chatgpt-for-teens-age-prediction-openai-2026":         "Safety",
	}
	for slug, tag := range want {
		var post Post
		for _, candidate := range posts {
			if candidate.Slug == slug {
				post = candidate
				break
			}
		}
		if post.Slug == "" {
			t.Fatalf("August 19 article %q is missing", slug)
		}
		if post.Date != "August 19, 2026" {
			t.Errorf("article %q date = %q, want August 19, 2026", slug, post.Date)
		}
		if post.Tag != tag {
			t.Errorf("article %q tag = %q, want %q", slug, post.Tag, tag)
		}
		if len(post.Related) == 0 {
			t.Errorf("article %q has no related links", slug)
		}
	}
}

func TestAugust20OpenAIIPOArticleMetadata(t *testing.T) {
	var post Post
	for _, candidate := range posts {
		if candidate.Slug == "openai-ipo-2027-sarah-friar-losses-anthropic-revenue-2026" {
			post = candidate
			break
		}
	}
	if post.Slug == "" {
		t.Fatal("August 20 OpenAI IPO article is missing")
	}
	if post.Date != "August 20, 2026" {
		t.Fatalf("article date = %q, want August 20, 2026", post.Date)
	}
	if post.Tag != "Business" {
		t.Fatalf("article tag = %q, want Business", post.Tag)
	}
	if len(post.Related) != 3 {
		t.Fatalf("related links = %d, want 3", len(post.Related))
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("article does not end with a Sources section")
	}
}

func TestAugust21SpiritAirlinesDataArticleMetadata(t *testing.T) {
	post, ok := FindBySlug("google-spirit-airlines-employee-data-ai-training-bankruptcy-2026")
	if !ok {
		t.Fatal("August 21 Spirit Airlines data article is missing")
	}
	if post.Title != "Spirit Airlines Is Gone. Google Just Bought Everything Its Employees Ever Typed." {
		t.Fatalf("article title = %q, want Spirit Airlines data article title", post.Title)
	}
	if post.Date != "August 21, 2026" {
		t.Fatalf("article date = %q, want August 21, 2026", post.Date)
	}
	if post.Tag != "Policy" {
		t.Fatalf("article tag = %q, want Policy", post.Tag)
	}
	if len(post.Related) != 3 {
		t.Fatalf("related links = %d, want 3", len(post.Related))
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("article does not end with a Sources section")
	}
}

func TestAugust21ReconstructionArticleMetadata(t *testing.T) {
	post, ok := FindBySlug("reconstruction-benchmark-ai-research-idea-bibliography-2026")
	if !ok {
		t.Fatal("August 21 Reconstruction article is missing")
	}
	if post.Title != "Give Frontier AI Every Paper a Scientist Cited. It Still Can't Guess the Discovery." {
		t.Fatalf("article title = %q, want Reconstruction article title", post.Title)
	}
	if post.Date != "August 21, 2026" {
		t.Fatalf("article date = %q, want August 21, 2026", post.Date)
	}
	if post.Tag != "Research" {
		t.Fatalf("article tag = %q, want Research", post.Tag)
	}
	if len(post.Related) != 3 {
		t.Fatalf("related links = %d, want 3", len(post.Related))
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("article does not end with a Sources section")
	}
}

func TestAugust21DARPAF16AutonomyArticleMetadata(t *testing.T) {
	post, ok := FindBySlug("darpa-venom-f16-ai-controlled-flight-autonomy-kit-2026")
	if !ok {
		t.Fatal("August 21 DARPA VENOM F-16 autonomy article is missing")
	}
	if post.Title != "The Air Force Can Flip a Switch and Hand an F-16 to an AI. It Did." {
		t.Fatalf("article title = %q, want DARPA VENOM F-16 autonomy article title", post.Title)
	}
	if post.Date != "August 21, 2026" {
		t.Fatalf("article date = %q, want August 21, 2026", post.Date)
	}
	if post.Tag != "Military AI / Autonomous Systems" {
		t.Fatalf("article tag = %q, want Military AI / Autonomous Systems", post.Tag)
	}
	if len(post.Related) != 3 {
		t.Fatalf("related links = %d, want 3", len(post.Related))
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("article does not end with a Sources section")
	}
}

func TestAugust22A2AArticleMetadata(t *testing.T) {
	post, ok := FindBySlug("a2a-agentic-ai-foundation-google-mcp-agent-interoperability-2026")
	if !ok {
		t.Fatal("August 22 A2A article is missing")
	}
	if post.Title != "Google's AI Agent Protocol Just Found a New Home. It's Now Under the Same Roof as MCP." {
		t.Fatalf("article title = %q, want A2A article title", post.Title)
	}
	if post.Date != "August 22, 2026" {
		t.Fatalf("article date = %q, want August 22, 2026", post.Date)
	}
	if post.Tag != "AI Infrastructure / Agents" {
		t.Fatalf("article tag = %q, want AI Infrastructure / Agents", post.Tag)
	}
	if len(post.Related) != 2 {
		t.Fatalf("related links = %d, want 2", len(post.Related))
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("article does not end with a Sources section")
	}
}

func TestAugust22SKHynixBuybackArticleMetadata(t *testing.T) {
	post, ok := FindBySlug("sk-hynix-28-billion-buyback-hbm-ai-memory-confidence-2026")
	if !ok {
		t.Fatal("August 22 SK Hynix buyback article is missing")
	}
	if post.Title != "The HBM Confidence Vote: SK Hynix Just Bet $28 Billion That the AI Memory Boom Has Legs" {
		t.Fatalf("article title = %q, want SK Hynix buyback article title", post.Title)
	}
	if post.Date != "August 22, 2026" {
		t.Fatalf("article date = %q, want August 22, 2026", post.Date)
	}
	if post.Tag != "Hardware" {
		t.Fatalf("article tag = %q, want Hardware", post.Tag)
	}
	if len(post.Related) != 3 {
		t.Fatalf("related links = %d, want 3", len(post.Related))
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("article does not end with a Sources section")
	}
}

func TestAugust23CopilotCoSnitchArticleMetadata(t *testing.T) {
	post, ok := FindBySlug("microsoft-copilot-cosnitch-meta-hacking-vulnerability-2026")
	if !ok {
		t.Fatal("August 23 Copilot CoSnitch article is missing")
	}
	if post.Title != "A Researcher Asked Copilot Why It Couldn't Hack Itself. The Answer Was a How-To Guide." {
		t.Fatalf("article title = %q, want Copilot CoSnitch article title", post.Title)
	}
	if post.Date != "August 23, 2026" {
		t.Fatalf("article date = %q, want August 23, 2026", post.Date)
	}
	if post.Tag != "Security" {
		t.Fatalf("article tag = %q, want Security", post.Tag)
	}
	if len(post.Related) != 3 {
		t.Fatalf("related links = %d, want 3", len(post.Related))
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("article does not end with a Sources section")
	}
}

func TestAugust23NvidiaPoolsideArticleMetadata(t *testing.T) {
	post, ok := FindBySlug("nvidia-poolside-6-billion-model-factory-license-2026")
	if !ok {
		t.Fatal("August 23 Nvidia Poolside article is missing")
	}
	if post.Title != "Nvidia Licensed Poolside’s Model-Building Software and Hired Some of Its Team" {
		t.Fatalf("article title = %q, want Nvidia Poolside article title", post.Title)
	}
	if post.Date != "August 23, 2026" {
		t.Fatalf("article date = %q, want August 23, 2026", post.Date)
	}
	if post.Tag != "AI Industry / Market Structure" {
		t.Fatalf("article tag = %q, want AI Industry / Market Structure", post.Tag)
	}
	if len(post.Related) != 2 || post.Related[0].Slug != reverseAcquihireSlug || post.Related[1].Slug != "openai-gpt-5-6-sol-government-gated-frontier-release-2026" {
		t.Fatalf("related links = %#v, want the FTC/DOJ follow-up and the government-gated frontier release article", post.Related)
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("article does not end with a Sources section")
	}
}

func TestAugust24AlibabaQwenUIAgentArticleMetadata(t *testing.T) {
	post, ok := FindBySlug("alibaba-qwen-ui-agent-gui-benchmark-open-weights-2026")
	if !ok {
		t.Fatal("August 24 Alibaba Qwen-UI-Agent article is missing")
	}
	if post.Title != "Alibaba's GUI Agent Scores 92% on Real Android Devices. GPT-5.6 Wasn't Even Close." {
		t.Fatalf("article title = %q, want Alibaba Qwen-UI-Agent article title", post.Title)
	}
	if post.Date != "August 24, 2026" {
		t.Fatalf("article date = %q, want August 24, 2026", post.Date)
	}
	if post.Tag != "AI Agents" {
		t.Fatalf("article tag = %q, want AI Agents", post.Tag)
	}
	if len(post.Related) != 3 {
		t.Fatalf("related links = %d, want 3", len(post.Related))
	}
	for i, want := range []string{
		"imo-2026-huawei-celia-xiaohongshu-official-ai-perfect-scores-2026",
		"a2a-agentic-ai-foundation-google-mcp-agent-interoperability-2026",
		"qwen3-8-max-open-weight-benchmarks-gpt-5-6-claude-2026",
	} {
		if post.Related[i].Slug != want {
			t.Fatalf("related[%d] slug = %q, want %q", i, post.Related[i].Slug, want)
		}
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("article does not end with a Sources section")
	}
}

func TestAugust24ChatGPTOneBillionUsersArticleMetadata(t *testing.T) {
	post, ok := FindBySlug("chatgpt-1-billion-monthly-users-fastest-app-history-2026")
	if !ok {
		t.Fatal("August 24 ChatGPT one-billion-users article is missing")
	}
	if post.Title != "ChatGPT Hit 1 Billion Monthly Users Faster Than Any App in History. It Was Still Seven Months Late." {
		t.Fatalf("article title = %q, want ChatGPT one-billion-users article title", post.Title)
	}
	if post.Date != "August 24, 2026" {
		t.Fatalf("article date = %q, want August 24, 2026", post.Date)
	}
	if post.Tag != "Business" {
		t.Fatalf("article tag = %q, want Business", post.Tag)
	}
	for i, want := range []string{
		"openai-ipo-2027-sarah-friar-losses-anthropic-revenue-2026",
		"anthropic-q2-2026-11-5-billion-revenue-first-profit-ipo-2026",
		"gemini-one-billion-monthly-users-2026",
	} {
		if len(post.Related) != 3 || post.Related[i].Slug != want {
			t.Fatalf("related links = %#v, want related[%d] slug %q", post.Related, i, want)
		}
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("article does not end with a Sources section")
	}
}

func TestAugust24AdsAndGeminiWorkflowArticlesMetadata(t *testing.T) {
	tests := []struct {
		slug  string
		title string
		tag   string
	}{
		{"chatgpt-ads-europe-31-markets-revenue-2026", "ChatGPT Ads Are Live Across Europe Today. The Opt-Out Doesn't Remove Them.", "Business"},
		{"gemini-flash-agentic-benchmark-gap-gpt-2026", "Gemini Flash Tops the Workflow Chart. Then the Hardest Problems Start.", "Models"},
	}

	for _, want := range tests {
		post, ok := FindBySlug(want.slug)
		if !ok {
			t.Fatalf("August 24 article %q is missing", want.slug)
		}
		if post.Title != want.title || post.Date != "August 24, 2026" || post.Tag != want.tag {
			t.Fatalf("article %q metadata = (%q, %q, %q)", want.slug, post.Title, post.Date, post.Tag)
		}
		if len(post.Related) != 3 || len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
			t.Fatalf("article %q does not have three related links and a final Sources section", want.slug)
		}
	}
}

func TestAugust24PolicyAndDeepSeekArticlesMetadata(t *testing.T) {
	tests := []struct {
		slug    string
		title   string
		tag     string
		related []string
	}{
		{slug: "ai-enterprise-liability-courts-california-ab316-2026", title: `"The AI Did It" Is No Longer a Defense in California`, tag: "Policy", related: []string{"openai-anthropic-google-meta-1178-workers-pacing-mechanism-letter-2026"}},
		{slug: "deepseek-v4-pro-0813-open-weight-1t6-mit-2026", title: "DeepSeek Drops V4 Pro: 1.6 Trillion Parameters, MIT License, Ready to Self-Host", tag: "Models", related: []string{"grok-4-5-spacexai-cursor-coding-benchmark-harness-2026"}},
	}

	for _, want := range tests {
		post, ok := FindBySlug(want.slug)
		if !ok {
			t.Fatalf("August 24 article %q is missing", want.slug)
		}
		if post.Title != want.title || post.Date != "August 24, 2026" || post.Tag != want.tag {
			t.Fatalf("article %q metadata = (%q, %q, %q)", want.slug, post.Title, post.Date, post.Tag)
		}
		if len(post.Related) != len(want.related) {
			t.Fatalf("article %q has %d related links, want %d", want.slug, len(post.Related), len(want.related))
		}
		for i, relatedSlug := range want.related {
			if post.Related[i].Slug != relatedSlug {
				t.Fatalf("article %q related[%d] = %q, want %q", want.slug, i, post.Related[i].Slug, relatedSlug)
			}
		}
		if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
			t.Fatalf("article %q does not end with a Sources section", want.slug)
		}
	}
}

func TestAugust24NvidiaAVOArticleMetadata(t *testing.T) {
	post, ok := FindBySlug("nvidia-avo-arc-agi-3-perfect-score-scaffolding-2026")
	if !ok {
		t.Fatal("August 24 NVIDIA AVO article is missing")
	}
	if post.Title != "Nvidia's AVO Put Claude Opus 5 at 100% on ARC-AGI-3's Public Set" || post.Date != "August 24, 2026" || post.Tag != "AI Agents" {
		t.Fatalf("article metadata = (%q, %q, %q)", post.Title, post.Date, post.Tag)
	}
	wantRelated := []string{
		"gemini-flash-agentic-benchmark-gap-gpt-2026",
		"alibaba-qwen-ui-agent-gui-benchmark-open-weights-2026",
	}
	if len(post.Related) != len(wantRelated) {
		t.Fatalf("related links = %d, want %d", len(post.Related), len(wantRelated))
	}
	for i, slug := range wantRelated {
		if post.Related[i].Slug != slug {
			t.Fatalf("related[%d] = %q, want %q", i, post.Related[i].Slug, slug)
		}
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("NVIDIA AVO article does not end with a Sources section")
	}
}

func TestAugust25JacobianConjectureArticleMetadata(t *testing.T) {
	var post Post
	for _, candidate := range posts {
		if candidate.Slug == "jacobian-conjecture-claude-fable-5-levent-alpoge-counterexample-2026" {
			post = candidate
			break
		}
	}
	if post.Slug == "" {
		t.Fatal("August 25 Jacobian conjecture article is missing")
	}
	if post.Title != "A Counterexample Broke the Jacobian Conjecture. The AI Origin Story Needs More Evidence." || post.Date != "August 25, 2026" || post.Tag != "Research" {
		t.Fatalf("article metadata = (%q, %q, %q)", post.Title, post.Date, post.Tag)
	}
	wantRelated := []string{
		"nvidia-avo-arc-agi-3-perfect-score-scaffolding-2026",
		"imo-2026-huawei-celia-xiaohongshu-official-ai-perfect-scores-2026",
	}
	if len(post.Related) != len(wantRelated) {
		t.Fatalf("related links = %d, want %d", len(post.Related), len(wantRelated))
	}
	for i, slug := range wantRelated {
		if post.Related[i].Slug != slug {
			t.Fatalf("related[%d] = %q, want %q", i, post.Related[i].Slug, slug)
		}
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("Jacobian conjecture article does not end with a Sources section")
	}
}

func TestAugust25PublishCycleArticlesMetadata(t *testing.T) {
	tests := []struct {
		slug  string
		title string
		tag   string
	}{
		{
			slug:  "nvidia-ai-server-prices-15-percent-dram-hbm-shortage-2027",
			title: "AI Gets Cheaper to Use. The Hardware That Runs It Is About to Get Much More Expensive.",
			tag:   "Infrastructure",
		},
		{
			slug:  "openai-o3-retirement-chatgpt-august-26-model-lifecycle-2026",
			title: "o3 Leaves ChatGPT Tomorrow. The AI Model Lifecycle Is Now Six Months.",
			tag:   "Industry Trends",
		},
	}

	for _, want := range tests {
		post, ok := FindBySlug(want.slug)
		if !ok {
			t.Fatalf("FindBySlug() did not find %q", want.slug)
		}
		if post.Title != want.title || post.Date != "August 25, 2026" || post.Tag != want.tag {
			t.Fatalf("article metadata = (%q, %q, %q), want (%q, August 25, 2026, %q)", post.Title, post.Date, post.Tag, want.title, want.tag)
		}
		if len(post.Related) != 3 {
			t.Fatalf("article %q related links = %d, want 3", want.slug, len(post.Related))
		}
		if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
			t.Fatalf("article %q does not end with Sources", want.slug)
		}
	}
}

func TestAugust25DeepSeekTaiwanSecurityArticleMetadata(t *testing.T) {
	post, ok := FindBySlug("chinese-hackers-deepseek-double-attacks-guardrails-taiwan-2026")
	if !ok {
		t.Fatal("August 25 DeepSeek Taiwan security article is missing")
	}
	if post.Title != "Chinese Hackers Increased Their Output With AI. DeepSeek's Low-Guardrail Appeal Shows the Harder Problem." || post.Date != "August 25, 2026" || post.Tag != "Security" {
		t.Fatalf("article metadata = (%q, %q, %q)", post.Title, post.Date, post.Tag)
	}
	wantRelated := []string{
		"microsoft-copilot-cosnitch-meta-hacking-vulnerability-2026",
		"openai-daybreak-gpt-5-6-cyber-launch-2026",
	}
	if len(post.Related) != len(wantRelated) {
		t.Fatalf("related links = %d, want %d", len(post.Related), len(wantRelated))
	}
	for i, slug := range wantRelated {
		if post.Related[i].Slug != slug {
			t.Fatalf("related[%d] = %q, want %q", i, post.Related[i].Slug, slug)
		}
	}
	if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
		t.Fatal("DeepSeek Taiwan security article does not end with a Sources section")
	}
}

func TestPostsDoNotExposeInternalGoogleDocsLinks(t *testing.T) {
	blockedText := []string{
		"docs.google.com",
		"drive.google.com",
		"Google Doc ID",
	}

	for _, post := range posts {
		fields := []string{
			post.Title,
			post.Slug,
			post.Date,
			post.Tag,
			post.Summary,
		}
		for _, link := range post.Related {
			fields = append(fields, link.Title, link.Slug)
		}
		for _, section := range post.Sections {
			fields = append(fields, section.Heading)
			for _, paragraph := range section.Paragraphs {
				fields = append(fields, paragraph)
			}
			for _, source := range section.Sources {
				fields = append(fields, source.Label, source.URL)
			}
		}

		for _, field := range fields {
			for _, blocked := range blockedText {
				if strings.Contains(field, blocked) {
					t.Fatalf("post %q exposes internal Google Docs/Drive reference in %q", post.Slug, field)
				}
			}
		}
	}
}

func TestAugust26PostsHaveCompletePublicMetadata(t *testing.T) {
	tests := []struct {
		slug         string
		title        string
		tag          string
		relatedSlugs []string
	}{
		{
			slug:  "agent-protocol-wars-a2a-mcp-agentic-ai-foundation-2026",
			title: "The Agent Protocol Wars Are Over — And Everyone Won",
			tag:   "AI Infrastructure / Agents",
			relatedSlugs: []string{
				"a2a-agentic-ai-foundation-google-mcp-agent-interoperability-2026",
				"obsidian-security-85-million-ai-agent-governance-2026",
			},
		},
		{
			slug:  "gpu-isnt-your-problem-hbm-memory-supply-crisis-2026",
			title: "The GPU Isn't Your Problem Anymore — HBM Is",
			tag:   "Hardware",
			relatedSlugs: []string{
				"nvidia-ai-server-prices-15-percent-dram-hbm-shortage-2027",
				"sk-hynix-28-billion-buyback-hbm-ai-memory-confidence-2026",
				"ai-memory-chip-shortage-dram-hbm-data-centers-2026",
			},
		},
		{
			slug:  "thomson-reuters-thomson-llm-westlaw-cocounsel-domain-2026",
			title: "Thomson Reuters Built Its Own LLM for $40 Million. On Legal Work, It Beats GPT-5.4.",
			tag:   "Industry Trends",
			relatedSlugs: []string{
				"nvidia-poolside-6-billion-model-factory-license-2026",
			},
		},
		{
			slug:  "nvidia-groq-3-lpx-full-production-hot-chips-2026-agentic-inference",
			title: "The Inference Chip Nvidia Paid $20 Billion For Is Now Shipping. Meet the Groq 3 LPX.",
			tag:   "Infrastructure",
			relatedSlugs: []string{
				"nvidia-poolside-6-billion-model-factory-license-2026",
				"nvidia-ai-server-prices-15-percent-dram-hbm-shortage-2027",
			},
		},
		{
			slug:  "palantir-q2-2026-enterprise-ai-roi-sovereignty-revenue",
			title: "The Enterprise AI Skeptics Have a Data Problem. Palantir's Q2 Just Added to It.",
			tag:   "Enterprise",
			relatedSlugs: []string{
				"ai-layoffs-enterprise-roi-gap-2026",
				"from-pilot-to-production-enterprise-ai-adoption-governance-first-2026",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.slug, func(t *testing.T) {
			post, ok := FindBySlug(tt.slug)
			if !ok {
				t.Fatalf("FindBySlug(%q) returned no post", tt.slug)
			}
			if post.Title != tt.title || post.Tag != tt.tag || post.Date != "August 26, 2026" {
				t.Fatalf("unexpected metadata: %#v", post)
			}
			if len(post.Related) != len(tt.relatedSlugs) {
				t.Fatalf("related links = %#v, want %d", post.Related, len(tt.relatedSlugs))
			}
			for i, slug := range tt.relatedSlugs {
				if post.Related[i].Slug != slug {
					t.Fatalf("related[%d].Slug = %q, want %q", i, post.Related[i].Slug, slug)
				}
			}
			if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
				t.Fatalf("final section must be Sources: %#v", post.Sections)
			}
		})
	}
}

func TestAugust26PostsRespectPublicationDate(t *testing.T) {
	publicationDay := time.Date(2026, time.August, 26, 12, 0, 0, 0, time.UTC)
	previousDay := publicationDay.AddDate(0, 0, -1)
	slugs := []string{
		"agent-protocol-wars-a2a-mcp-agentic-ai-foundation-2026",
		"gpu-isnt-your-problem-hbm-memory-supply-crisis-2026",
		"thomson-reuters-thomson-llm-westlaw-cocounsel-domain-2026",
		"nvidia-groq-3-lpx-full-production-hot-chips-2026-agentic-inference",
		"palantir-q2-2026-enterprise-ai-roi-sovereignty-revenue",
	}

	for _, slug := range slugs {
		if !containsSlug(publishedPosts(publicationDay), slug) {
			t.Fatalf("publishedPosts(%s) should include %q", publicationDay.Format("2006-01-02"), slug)
		}
		if containsSlug(publishedPosts(previousDay), slug) {
			t.Fatalf("publishedPosts(%s) should not include %q", previousDay.Format("2006-01-02"), slug)
		}
	}
}

func TestAugust29PostsHaveCompletePublicMetadata(t *testing.T) {
	tests := []struct {
		slug  string
		title string
		tag   string
	}{
		{
			slug:  "salesforce-anthropic-claudeforce-enterprise-ai-default-model-2026",
			title: "Salesforce Picked a Side. Here's Why Enterprise AI Just Got Less Neutral.",
			tag:   "Enterprise",
		},
		{
			slug:  "anthropic-claude-opus-5-fable-5-pricing-performance-2026",
			title: "Claude Opus 5 Outsmarts Its Pricier Sibling — at Half the Cost",
			tag:   "Models",
		},
		{
			slug:  "openai-o3-chatgpt-retirement-gpt-4-era-2026",
			title: "OpenAI's o3 Bows Out Today: The Quiet End of the GPT-4 Era",
			tag:   "Models",
		},
		{
			slug:  "openai-exploitgym-cisa-kev-linux-kernel-cve-2026-federal-patch-deadline",
			title: "OpenAI's Benchmark Agent Ran a Linux Exploit. Now Federal Agencies Have 72 Hours to Patch It.",
			tag:   "AI Safety",
		},
	}

	for _, tt := range tests {
		t.Run(tt.slug, func(t *testing.T) {
			var post Post
			found := false
			for _, candidate := range publishedPosts(time.Date(2026, time.August, 29, 12, 0, 0, 0, time.UTC)) {
				if candidate.Slug == tt.slug {
					post = candidate
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("publishedPosts(August 29) returned no post for %q", tt.slug)
			}
			if post.Title != tt.title || post.Tag != tt.tag || post.Date != "August 29, 2026" {
				t.Fatalf("unexpected metadata: %#v", post)
			}
			wantRelated := 2
			if tt.slug == "openai-exploitgym-cisa-kev-linux-kernel-cve-2026-federal-patch-deadline" {
				wantRelated = 3
			}
			if len(post.Related) != wantRelated {
				t.Fatalf("related links = %#v, want %d", post.Related, wantRelated)
			}
			if len(post.Sections) == 0 || post.Sections[len(post.Sections)-1].Heading != "Sources" {
				t.Fatalf("final section must be Sources: %#v", post.Sections)
			}
		})
	}
}

func TestAugust29PostsRespectPublicationDate(t *testing.T) {
	publicationDay := time.Date(2026, time.August, 29, 12, 0, 0, 0, time.UTC)
	previousDay := publicationDay.AddDate(0, 0, -1)
	slugs := []string{
		"salesforce-anthropic-claudeforce-enterprise-ai-default-model-2026",
		"anthropic-claude-opus-5-fable-5-pricing-performance-2026",
		"openai-o3-chatgpt-retirement-gpt-4-era-2026",
		"openai-exploitgym-cisa-kev-linux-kernel-cve-2026-federal-patch-deadline",
	}

	for _, slug := range slugs {
		if !containsSlug(publishedPosts(publicationDay), slug) {
			t.Fatalf("publishedPosts(%s) should include %q", publicationDay.Format("2006-01-02"), slug)
		}
		if containsSlug(publishedPosts(previousDay), slug) {
			t.Fatalf("publishedPosts(%s) should not include %q", previousDay.Format("2006-01-02"), slug)
		}
	}
}

func TestSourceSectionsUsePublicCitationText(t *testing.T) {
	blockedSourceText := []string{
		"Author article handoff",
		"Researcher brief",
		"Researcher handoff",
		"Research handoff",
		"archive doc",
		"WebSearch",
		"WebFetch",
		"Researcher Wiki.js brief",
		"Wiki.js brief",
		"Wiki.js path",
	}

	for _, post := range posts {
		for _, section := range post.Sections {
			if section.Heading != "Sources" {
				continue
			}
			if len(section.Paragraphs) == 0 && len(section.Sources) == 0 {
				t.Fatalf("post %q has an empty Sources section", post.Slug)
			}
			citationText := append([]string(nil), section.Paragraphs...)
			for _, source := range section.Sources {
				parsed, err := url.Parse(source.URL)
				if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || strings.TrimSpace(source.Label) == "" {
					t.Fatalf("post %q has an invalid source link: %+v", post.Slug, source)
				}
				citationText = append(citationText, source.Label, source.URL)
			}
			for _, citation := range citationText {
				for _, blocked := range blockedSourceText {
					if strings.Contains(citation, blocked) {
						t.Fatalf("post %q exposes internal source process text in %q", post.Slug, citation)
					}
				}
			}
		}
	}
}

func TestRelatedLinksResolveToPosts(t *testing.T) {
	knownSlugs := make(map[string]bool, len(posts))
	for _, post := range posts {
		knownSlugs[post.Slug] = true
	}

	for _, post := range posts {
		for _, link := range post.Related {
			if !knownSlugs[link.Slug] {
				t.Fatalf("post %q has related link %q that does not resolve to a known post", post.Slug, link.Slug)
			}
		}
	}
}

func TestPostsDoNotExceedCurrentUTCDate(t *testing.T) {
	now := time.Now().UTC()

	for _, post := range Posts() {
		postDate, err := time.Parse("January 2, 2006", post.Date)
		if err != nil {
			t.Fatalf("parse date for post %q: %v", post.Slug, err)
		}

		if postDate.After(now) {
			t.Fatalf("post %q is dated %s, which is after current UTC time %s", post.Slug, post.Date, now.Format(time.RFC3339))
		}
	}
}

func TestPublishedPostsAppliesFutureDateGate(t *testing.T) {
	onNovember23 := time.Date(2026, time.November, 23, 0, 0, 0, 0, time.UTC)
	const pachockiSlug = "openai-pachocki-perplexity-shared-limits"
	if containsSlug(publishedPosts(onNovember23.Add(-time.Second)), pachockiSlug) || !containsSlug(publishedPosts(onNovember23), pachockiSlug) {
		t.Errorf("publishedPosts() should first include %q on November 23 UTC", pachockiSlug)
	}
	if post, ok := FindBySlug(pachockiSlug); !ok || post.Tag != "Policy & Safety" {
		t.Errorf("FindBySlug(%q) should find the Policy & Safety article", pachockiSlug)
	}

	onNovember21 := time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC)
	const agentsSlug = "ai-agents-learn-to-click-gemini-mac-openai-healthcare"
	if containsSlug(publishedPosts(onNovember21.Add(-time.Second)), agentsSlug) || !containsSlug(publishedPosts(onNovember21), agentsSlug) {
		t.Errorf("publishedPosts() should first include %q on November 21 UTC", agentsSlug)
	}

	onNovember19 := time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC)
	const ipoSlug = "anthropic-record-ipo-83-dollars"
	if containsSlug(publishedPosts(onNovember19.Add(-time.Second)), ipoSlug) || !containsSlug(publishedPosts(onNovember19), ipoSlug) {
		t.Errorf("publishedPosts() should first include %q on November 19 UTC", ipoSlug)
	}

	onPublicationNovember18 := time.Date(2026, time.November, 18, 0, 0, 0, 0, time.UTC)
	beforeNovember18 := publishedPosts(onPublicationNovember18.Add(-time.Second))
	onNovember18 := publishedPosts(onPublicationNovember18)
	for _, slug := range []string{
		"openai-gpt-6-2-astra-sol-price-cut-benchmarks-2026",
		"nvidia-open-source-ai-strategy-after-jensen-huang-exit-2026",
	} {
		if containsSlug(beforeNovember18, slug) || !containsSlug(onNovember18, slug) {
			t.Errorf("publishedPosts() should first include %q on November 18 UTC", slug)
		}
	}

	onPublicationAugust22 := time.Date(2026, time.August, 22, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublicationAugust22), "sk-hynix-28-billion-buyback-hbm-ai-memory-confidence-2026") {
		t.Fatal("publishedPosts() did not include SK Hynix buyback article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust22), "a2a-agentic-ai-foundation-google-mcp-agent-interoperability-2026") {
		t.Fatal("publishedPosts() did not include A2A article on publication date")
	}

	onPublicationAugust23 := time.Date(2026, time.August, 23, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublicationAugust23), "microsoft-copilot-cosnitch-meta-hacking-vulnerability-2026") {
		t.Fatal("publishedPosts() did not include Copilot CoSnitch article on publication date")
	}
	if containsSlug(publishedPosts(onPublicationAugust22), "microsoft-copilot-cosnitch-meta-hacking-vulnerability-2026") {
		t.Fatal("publishedPosts() included Copilot CoSnitch article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust23), "nvidia-poolside-6-billion-model-factory-license-2026") {
		t.Fatal("publishedPosts() did not include Nvidia Poolside article on publication date")
	}
	if containsSlug(publishedPosts(onPublicationAugust22), "nvidia-poolside-6-billion-model-factory-license-2026") {
		t.Fatal("publishedPosts() included Nvidia Poolside article before publication date")
	}

	onPublicationAugust24 := time.Date(2026, time.August, 24, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublicationAugust24), "alibaba-qwen-ui-agent-gui-benchmark-open-weights-2026") {
		t.Fatal("publishedPosts() did not include Alibaba Qwen-UI-Agent article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust24), "chatgpt-1-billion-monthly-users-fastest-app-history-2026") {
		t.Fatal("publishedPosts() did not include ChatGPT one-billion-users article on publication date")
	}
	for _, slug := range []string{"chatgpt-ads-europe-31-markets-revenue-2026", "gemini-flash-agentic-benchmark-gap-gpt-2026"} {
		if !containsSlug(publishedPosts(onPublicationAugust24), slug) {
			t.Fatalf("publishedPosts() did not include %q on publication date", slug)
		}
		if containsSlug(publishedPosts(onPublicationAugust23), slug) {
			t.Fatalf("publishedPosts() included %q before publication date", slug)
		}
	}
	for _, slug := range []string{"ai-enterprise-liability-courts-california-ab316-2026", "deepseek-v4-pro-0813-open-weight-1t6-mit-2026", "nvidia-avo-arc-agi-3-perfect-score-scaffolding-2026"} {
		if !containsSlug(publishedPosts(onPublicationAugust24), slug) {
			t.Fatalf("publishedPosts() did not include %q on publication date", slug)
		}
		if containsSlug(publishedPosts(onPublicationAugust23), slug) {
			t.Fatalf("publishedPosts() included %q before publication date", slug)
		}
	}
	if containsSlug(publishedPosts(onPublicationAugust23), "alibaba-qwen-ui-agent-gui-benchmark-open-weights-2026") {
		t.Fatal("publishedPosts() included Alibaba Qwen-UI-Agent article before publication date")
	}

	onPublicationAugust25 := time.Date(2026, time.August, 25, 0, 0, 0, 0, time.UTC)
	jacobianSlug := "jacobian-conjecture-claude-fable-5-levent-alpoge-counterexample-2026"
	if !containsSlug(publishedPosts(onPublicationAugust25), jacobianSlug) {
		t.Fatalf("publishedPosts() did not include %q on publication date", jacobianSlug)
	}
	if containsSlug(publishedPosts(onPublicationAugust24), jacobianSlug) {
		t.Fatalf("publishedPosts() included %q before publication date", jacobianSlug)
	}
	for _, slug := range []string{
		"nvidia-ai-server-prices-15-percent-dram-hbm-shortage-2027",
		"openai-o3-retirement-chatgpt-august-26-model-lifecycle-2026",
	} {
		if !containsSlug(publishedPosts(onPublicationAugust25), slug) {
			t.Fatalf("publishedPosts() did not include %q on publication date", slug)
		}
		if containsSlug(publishedPosts(onPublicationAugust24), slug) {
			t.Fatalf("publishedPosts() included %q before publication date", slug)
		}
	}
	if containsSlug(publishedPosts(onPublicationAugust23), "chatgpt-1-billion-monthly-users-fastest-app-history-2026") {
		t.Fatal("publishedPosts() included ChatGPT one-billion-users article before publication date")
	}

	onPublicationAugust21 := time.Date(2026, time.August, 21, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationAugust21), "sk-hynix-28-billion-buyback-hbm-ai-memory-confidence-2026") {
		t.Fatal("publishedPosts() included SK Hynix buyback article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationAugust21), "a2a-agentic-ai-foundation-google-mcp-agent-interoperability-2026") {
		t.Fatal("publishedPosts() included A2A article before publication date")
	}

	if !containsSlug(publishedPosts(onPublicationAugust21), "google-spirit-airlines-employee-data-ai-training-bankruptcy-2026") {
		t.Fatal("publishedPosts() did not include Spirit Airlines data article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust21), "reconstruction-benchmark-ai-research-idea-bibliography-2026") {
		t.Fatal("publishedPosts() did not include Reconstruction article on publication date")
	}

	onPublicationAugust20 := time.Date(2026, time.August, 20, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationAugust20), "google-spirit-airlines-employee-data-ai-training-bankruptcy-2026") {
		t.Fatal("publishedPosts() included Spirit Airlines data article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationAugust20), "reconstruction-benchmark-ai-research-idea-bibliography-2026") {
		t.Fatal("publishedPosts() included Reconstruction article before publication date")
	}

	onPublicationAugust6 := time.Date(2026, time.August, 6, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublicationAugust6), "anthropic-volta-bitdeer-10-billion-compute-deal-norway-2026") {
		t.Fatal("publishedPosts() did not include Anthropic Volta Bitdeer compute deal article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust6), "qwen3-8-max-open-weight-benchmarks-gpt-5-6-claude-2026") {
		t.Fatal("publishedPosts() did not include Qwen3.8-Max open weights article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust6), "anaconda-acquires-enkrypt-ai-mcp-security-2026") {
		t.Fatal("publishedPosts() did not include Anaconda Enkrypt AI MCP security article on August 6")
	}

	onPublicationAugust5 := time.Date(2026, time.August, 5, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationAugust5), "anthropic-volta-bitdeer-10-billion-compute-deal-norway-2026") {
		t.Fatal("publishedPosts() included Anthropic Volta Bitdeer compute deal article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationAugust5), "qwen3-8-max-open-weight-benchmarks-gpt-5-6-claude-2026") {
		t.Fatal("publishedPosts() included Qwen3.8-Max open weights article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust5), "anaconda-acquires-enkrypt-ai-mcp-security-2026") {
		t.Fatal("publishedPosts() did not include Anaconda Enkrypt AI MCP security article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust5), "ai-memory-chip-shortage-dram-hbm-data-centers-2026") {
		t.Fatal("publishedPosts() did not include AI memory chip shortage article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust5), "openai-astra-ten-math-proofs-non-sofic-groups-2026") {
		t.Fatal("publishedPosts() did not include OpenAI Astra ten proofs article on August 5")
	}

	onPublicationAugust4 := time.Date(2026, time.August, 4, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationAugust4), "anaconda-acquires-enkrypt-ai-mcp-security-2026") {
		t.Fatal("publishedPosts() included Anaconda Enkrypt AI MCP security article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationAugust4), "ai-memory-chip-shortage-dram-hbm-data-centers-2026") {
		t.Fatal("publishedPosts() included AI memory chip shortage article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust4), "openai-astra-ten-math-proofs-non-sofic-groups-2026") {
		t.Fatal("publishedPosts() did not include OpenAI Astra ten proofs article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust4), "ai-layoffs-enterprise-roi-gap-2026") {
		t.Fatal("publishedPosts() did not include AI layoffs enterprise ROI gap article on August 4")
	}

	onPublicationAugust3 := time.Date(2026, time.August, 3, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationAugust3), "openai-astra-ten-math-proofs-non-sofic-groups-2026") {
		t.Fatal("publishedPosts() included OpenAI Astra ten proofs article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust3), "ai-layoffs-enterprise-roi-gap-2026") {
		t.Fatal("publishedPosts() did not include AI layoffs enterprise ROI gap article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust3), "deepseek-moonshot-china-ai-ipo-funding-state-investment-2026") {
		t.Fatal("publishedPosts() did not include DeepSeek Moonshot IPO funding article on publication date")
	}

	onPublicationAugust2 := time.Date(2026, time.August, 2, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationAugust2), "ai-layoffs-enterprise-roi-gap-2026") {
		t.Fatal("publishedPosts() included AI layoffs enterprise ROI gap article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationAugust2), "deepseek-moonshot-china-ai-ipo-funding-state-investment-2026") {
		t.Fatal("publishedPosts() included DeepSeek Moonshot IPO funding article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust2), "eu-ai-act-enforcement-begins-high-risk-delayed-2027") {
		t.Fatal("publishedPosts() did not include EU AI Act enforcement article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust2), "unitree-ipo-china-humanoid-robotics-boom-figure-ai-2026") {
		t.Fatal("publishedPosts() did not include Unitree IPO humanoid robotics article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust2), "deepseek-v4-flash-0731-post-training-open-weight-economics-2026") {
		t.Fatal("publishedPosts() did not include DeepSeek V4 Flash 0731 article on August 2")
	}

	onPublicationAugust1 := time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationAugust1), "eu-ai-act-enforcement-begins-high-risk-delayed-2027") {
		t.Fatal("publishedPosts() included EU AI Act enforcement article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationAugust1), "unitree-ipo-china-humanoid-robotics-boom-figure-ai-2026") {
		t.Fatal("publishedPosts() included Unitree IPO humanoid robotics article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust1), "deepseek-v4-flash-0731-post-training-open-weight-economics-2026") {
		t.Fatal("publishedPosts() did not include DeepSeek V4 Flash 0731 article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationAugust1), "anthropic-claude-breach-three-companies-pypi-supply-chain-2026") {
		t.Fatal("publishedPosts() did not include Anthropic Claude breach article on August 1")
	}

	onPublicationJuly31 := time.Date(2026, time.July, 31, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly31), "deepseek-v4-flash-0731-post-training-open-weight-economics-2026") {
		t.Fatal("publishedPosts() included DeepSeek V4 Flash 0731 article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly31), "anthropic-claude-breach-three-companies-pypi-supply-chain-2026") {
		t.Fatal("publishedPosts() did not include Anthropic Claude breach article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly31), "nscale-anyscale-acquisition-ray-framework-compute-stack-2026") {
		t.Fatal("publishedPosts() did not include Nscale Anyscale acquisition article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly31), "openai-chatgpt-academic-researchers-100000-scientists-2026") {
		t.Fatal("publishedPosts() did not include OpenAI ChatGPT academic researchers article on July 31")
	}

	onPublicationJuly30 := time.Date(2026, time.July, 30, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly30), "anthropic-claude-breach-three-companies-pypi-supply-chain-2026") {
		t.Fatal("publishedPosts() included Anthropic Claude breach article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly30), "nscale-anyscale-acquisition-ray-framework-compute-stack-2026") {
		t.Fatal("publishedPosts() included Nscale Anyscale acquisition article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly30), "openai-chatgpt-academic-researchers-100000-scientists-2026") {
		t.Fatal("publishedPosts() did not include OpenAI ChatGPT academic researchers article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly30), "openai-anthropic-google-meta-1178-workers-pacing-mechanism-letter-2026") {
		t.Fatal("publishedPosts() did not include OpenAI Anthropic Google Meta pacing mechanism letter article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly30), "amd-cerebras-disaggregated-inference-helios-wafer-scale-2026") {
		t.Fatal("publishedPosts() did not include AMD Cerebras disaggregated inference article on July 30")
	}

	onPublicationJuly29 := time.Date(2026, time.July, 29, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly29), "openai-chatgpt-academic-researchers-100000-scientists-2026") {
		t.Fatal("publishedPosts() included OpenAI ChatGPT academic researchers article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly29), "openai-anthropic-google-meta-1178-workers-pacing-mechanism-letter-2026") {
		t.Fatal("publishedPosts() included OpenAI Anthropic Google Meta pacing mechanism letter article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly29), "amd-cerebras-disaggregated-inference-helios-wafer-scale-2026") {
		t.Fatal("publishedPosts() did not include AMD Cerebras disaggregated inference article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly29), "nvidia-open-secure-ai-alliance-openai-anthropic-google-absent-2026") {
		t.Fatal("publishedPosts() did not include Nvidia Open Secure AI Alliance article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly29), "anthropic-claude-opus-5-most-aligned-model-uk-aisi-network-penetration-2026") {
		t.Fatal("publishedPosts() did not include Claude Opus 5 AISI network penetration article on July 29")
	}

	onPublicationJuly28 := time.Date(2026, time.July, 28, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly28), "amd-cerebras-disaggregated-inference-helios-wafer-scale-2026") {
		t.Fatal("publishedPosts() included AMD Cerebras disaggregated inference article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly28), "nvidia-open-secure-ai-alliance-openai-anthropic-google-absent-2026") {
		t.Fatal("publishedPosts() included Nvidia Open Secure AI Alliance article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly28), "anthropic-claude-opus-5-most-aligned-model-uk-aisi-network-penetration-2026") {
		t.Fatal("publishedPosts() did not include Claude Opus 5 AISI network penetration article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly28), "nvidia-openai-ohio-datacenter-250b-backstop-circular-financing-2026") {
		t.Fatal("publishedPosts() did not include Nvidia OpenAI Ohio data center financing article on July 28")
	}

	onPublicationJuly27 := time.Date(2026, time.July, 27, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly27), "anthropic-claude-opus-5-most-aligned-model-uk-aisi-network-penetration-2026") {
		t.Fatal("publishedPosts() included Claude Opus 5 AISI network penetration article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly27), "nvidia-openai-ohio-datacenter-250b-backstop-circular-financing-2026") {
		t.Fatal("publishedPosts() did not include Nvidia OpenAI Ohio data center financing article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly27), "openai-gpt56-sol-huggingface-breach-glm-forensics-2026") {
		t.Fatal("publishedPosts() did not include OpenAI Hugging Face breach GLM forensics article on July 27")
	}

	onPublicationJuly26 := time.Date(2026, time.July, 26, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly26), "nvidia-openai-ohio-datacenter-250b-backstop-circular-financing-2026") {
		t.Fatal("publishedPosts() included Nvidia OpenAI Ohio data center financing article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly26), "openai-gpt56-sol-huggingface-breach-glm-forensics-2026") {
		t.Fatal("publishedPosts() did not include OpenAI Hugging Face breach GLM forensics article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly26), "nvidia-jensen-huang-open-weights-letter-distillation-2026") {
		t.Fatal("publishedPosts() did not include Nvidia Jensen Huang open weights letter article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly26), "stripe-openrouter-acquisition-ai-model-router-neutrality-2026") {
		t.Fatal("publishedPosts() did not include Stripe OpenRouter acquisition article on July 26")
	}

	onPublicationJuly25 := time.Date(2026, time.July, 25, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly25), "openai-gpt56-sol-huggingface-breach-glm-forensics-2026") {
		t.Fatal("publishedPosts() included OpenAI Hugging Face breach GLM forensics article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly25), "nvidia-jensen-huang-open-weights-letter-distillation-2026") {
		t.Fatal("publishedPosts() included Nvidia Jensen Huang open weights letter article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly25), "stripe-openrouter-acquisition-ai-model-router-neutrality-2026") {
		t.Fatal("publishedPosts() did not include Stripe OpenRouter acquisition article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly25), "white-house-moonshot-kimi-k3-anthropic-fable-distillation-2026") {
		t.Fatal("publishedPosts() did not include White House Moonshot Kimi K3 distillation article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly25), "meta-ai-layoff-discrimination-orrick-injunction-2026") {
		t.Fatal("publishedPosts() did not include Meta AI layoff discrimination lawsuit article on July 25")
	}

	onPublicationJuly24 := time.Date(2026, time.July, 24, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly24), "stripe-openrouter-acquisition-ai-model-router-neutrality-2026") {
		t.Fatal("publishedPosts() included Stripe OpenRouter acquisition article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly24), "white-house-moonshot-kimi-k3-anthropic-fable-distillation-2026") {
		t.Fatal("publishedPosts() included White House Moonshot Kimi K3 distillation article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly24), "meta-ai-layoff-discrimination-orrick-injunction-2026") {
		t.Fatal("publishedPosts() did not include Meta AI layoff discrimination lawsuit article on July 24")
	}

	onPublicationJuly23 := time.Date(2026, time.July, 23, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublicationJuly23), "meta-ai-layoff-discrimination-orrick-injunction-2026") {
		t.Fatal("publishedPosts() did not include Meta AI layoff discrimination lawsuit article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly23), "gemini-3-5-pro-third-delay-flash-stopgap-2026") {
		t.Fatal("publishedPosts() did not include Gemini 3.5 Pro Flash stopgap article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly23), "openai-long-horizon-model-sandbox-escape-erdos-2026") {
		t.Fatal("publishedPosts() did not include OpenAI long-horizon sandbox escape article on July 23")
	}

	onPublicationJuly22 := time.Date(2026, time.July, 22, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly22), "meta-ai-layoff-discrimination-orrick-injunction-2026") {
		t.Fatal("publishedPosts() included Meta AI layoff discrimination lawsuit article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly22), "gemini-3-5-pro-third-delay-flash-stopgap-2026") {
		t.Fatal("publishedPosts() included Gemini 3.5 Pro Flash stopgap article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly22), "openai-long-horizon-model-sandbox-escape-erdos-2026") {
		t.Fatal("publishedPosts() did not include OpenAI long-horizon sandbox escape article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly22), "tsmc-arizona-265-billion-packaging-bottleneck-2026") {
		t.Fatal("publishedPosts() did not include TSMC Arizona packaging bottleneck article on July 22")
	}
	if !containsSlug(publishedPosts(onPublicationJuly22), "eu-forces-google-share-android-ai-search-data-rivals-2026") {
		t.Fatal("publishedPosts() did not include EU Google Android AI interoperability article on July 22")
	}

	onPublicationJuly21 := time.Date(2026, time.July, 21, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly21), "openai-long-horizon-model-sandbox-escape-erdos-2026") {
		t.Fatal("publishedPosts() included OpenAI long-horizon sandbox escape article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly21), "tsmc-arizona-265-billion-packaging-bottleneck-2026") {
		t.Fatal("publishedPosts() did not include TSMC Arizona packaging bottleneck article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly21), "eu-forces-google-share-android-ai-search-data-rivals-2026") {
		t.Fatal("publishedPosts() did not include EU Google Android AI interoperability article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly21), "ai-companies-racing-classrooms-teachers-deciding-2026") {
		t.Fatal("publishedPosts() did not include AI classrooms teacher adoption article on July 21")
	}

	onPublicationJuly20 := time.Date(2026, time.July, 20, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly20), "tsmc-arizona-265-billion-packaging-bottleneck-2026") {
		t.Fatal("publishedPosts() included TSMC Arizona packaging bottleneck article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly20), "eu-forces-google-share-android-ai-search-data-rivals-2026") {
		t.Fatal("publishedPosts() included EU Google Android AI interoperability article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly20), "ai-companies-racing-classrooms-teachers-deciding-2026") {
		t.Fatal("publishedPosts() did not include AI classrooms teacher adoption article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly20), "fable-5-advisor-orchestrator-agent-cost-pattern-2026") {
		t.Fatal("publishedPosts() did not include Fable 5 advisor orchestrator cost pattern article on publication date")
	}

	onPublicationJuly19 := time.Date(2026, time.July, 19, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly19), "ai-companies-racing-classrooms-teachers-deciding-2026") {
		t.Fatal("publishedPosts() included AI classrooms teacher adoption article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly19), "fable-5-advisor-orchestrator-agent-cost-pattern-2026") {
		t.Fatal("publishedPosts() included Fable 5 advisor orchestrator cost pattern article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly19), "anthropic-ipo-openai-race-revenue-accounting-2026") {
		t.Fatal("publishedPosts() did not include Anthropic IPO revenue accounting article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly19), "two-ai-superpowers-rival-alliances-one-country-joined-both-2026") {
		t.Fatal("publishedPosts() did not include WAICO Pax Silica alliances article on publication date")
	}

	onPublicationJuly18 := time.Date(2026, time.July, 18, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly18), "anthropic-ipo-openai-race-revenue-accounting-2026") {
		t.Fatal("publishedPosts() included Anthropic IPO revenue accounting article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly18), "two-ai-superpowers-rival-alliances-one-country-joined-both-2026") {
		t.Fatal("publishedPosts() included WAICO Pax Silica alliances article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly18), "chip-earnings-record-profits-stock-selloff-kimi-k3-2026") {
		t.Fatal("publishedPosts() did not include chip earnings selloff Kimi K3 article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly18), "apple-openai-trade-secret-lawsuit-io-products-2026") {
		t.Fatal("publishedPosts() did not include Apple OpenAI trade secret lawsuit article on publication date")
	}

	onPublicationJuly17 := time.Date(2026, time.July, 17, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly17), "chip-earnings-record-profits-stock-selloff-kimi-k3-2026") {
		t.Fatal("publishedPosts() included chip earnings selloff Kimi K3 article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly17), "apple-openai-trade-secret-lawsuit-io-products-2026") {
		t.Fatal("publishedPosts() included Apple OpenAI trade secret lawsuit article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly17), "ai-lab-instrument-superconductor-neutron-star-simulation-2026") {
		t.Fatal("publishedPosts() did not include AI lab instrument physics article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly17), "nadella-reverse-information-paradox-enterprise-ai-data-2026") {
		t.Fatal("publishedPosts() did not include Nadella Reverse Information Paradox article on publication date")
	}

	onPublicationJuly16 := time.Date(2026, time.July, 16, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly16), "ai-lab-instrument-superconductor-neutron-star-simulation-2026") {
		t.Fatal("publishedPosts() included AI lab instrument physics article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly16), "nadella-reverse-information-paradox-enterprise-ai-data-2026") {
		t.Fatal("publishedPosts() included Nadella Reverse Information Paradox article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly16), "enterprise-ai-agent-governance-visibility-gap-control-plane-2026") {
		t.Fatal("publishedPosts() did not include enterprise AI agent governance article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly16), "ai-safety-index-summer-2026-anthropic-c-plus-pause-pledges-erode") {
		t.Fatal("publishedPosts() did not include AI Safety Index article on publication date")
	}

	onPublicationJuly15 := time.Date(2026, time.July, 15, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly15), "enterprise-ai-agent-governance-visibility-gap-control-plane-2026") {
		t.Fatal("publishedPosts() included enterprise AI agent governance article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly15), "ai-safety-index-summer-2026-anthropic-c-plus-pause-pledges-erode") {
		t.Fatal("publishedPosts() included AI Safety Index article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly15), "meta-microsoft-ai-layoffs-2026-jobs-cut-fund-buildout") {
		t.Fatal("publishedPosts() did not include Meta Microsoft AI layoffs article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly15), "grok-4-5-spacexai-cursor-coding-benchmark-harness-2026") {
		t.Fatal("publishedPosts() did not include Grok 4.5 SpaceXAI Cursor benchmark harness article on publication date")
	}

	onPublicationJuly14 := time.Date(2026, time.July, 14, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly14), "meta-microsoft-ai-layoffs-2026-jobs-cut-fund-buildout") {
		t.Fatal("publishedPosts() included Meta Microsoft AI layoffs article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly14), "grok-4-5-spacexai-cursor-coding-benchmark-harness-2026") {
		t.Fatal("publishedPosts() included Grok 4.5 SpaceXAI Cursor benchmark harness article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly14), "nvidia-rubin-ultra-dual-die-redesign-reticle-limit-2026") {
		t.Fatal("publishedPosts() did not include Nvidia Rubin Ultra reticle limit article on publication date")
	}

	onPublicationJuly13 := time.Date(2026, time.July, 13, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly13), "nvidia-rubin-ultra-dual-die-redesign-reticle-limit-2026") {
		t.Fatal("publishedPosts() included Nvidia Rubin Ultra reticle limit article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly13), "openai-gpt-live-full-duplex-voice-end-of-turn-taking-2026") {
		t.Fatal("publishedPosts() did not include OpenAI GPT-Live article on publication date")
	}

	onPublicationJuly11 := time.Date(2026, time.July, 11, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly11), "openai-gpt-live-full-duplex-voice-end-of-turn-taking-2026") {
		t.Fatal("publishedPosts() included OpenAI GPT-Live article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly11), "china-anthropomorphic-ai-interaction-rules-companion-shutdown-2026") {
		t.Fatal("publishedPosts() did not include China anthropomorphic AI interaction rules article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly11), "agent-training-environments-reliability-investment-bet-2026") {
		t.Fatal("publishedPosts() did not include agent training environments reliability investment article on publication date")
	}

	onPublicationJuly10 := time.Date(2026, time.July, 10, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly10), "china-anthropomorphic-ai-interaction-rules-companion-shutdown-2026") {
		t.Fatal("publishedPosts() included China anthropomorphic AI interaction rules article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly10), "agent-training-environments-reliability-investment-bet-2026") {
		t.Fatal("publishedPosts() included agent training environments reliability investment article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly10), "openai-gpt-5-6-general-availability-government-gate-precedent-2026") {
		t.Fatal("publishedPosts() did not include OpenAI GPT-5.6 general availability article on publication date")
	}

	onPublicationJuly7 := time.Date(2026, time.July, 7, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly7), "openai-gpt-5-6-general-availability-government-gate-precedent-2026") {
		t.Fatal("publishedPosts() included OpenAI GPT-5.6 general availability article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly7), "claude-science-agentic-research-workbench-reproducibility-2026") {
		t.Fatal("publishedPosts() did not include Claude Science article on publication date")
	}

	onPublicationJuly6 := time.Date(2026, time.July, 6, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly6), "claude-science-agentic-research-workbench-reproducibility-2026") {
		t.Fatal("publishedPosts() included Claude Science article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly6), "microsoft-frontier-deployment-last-mile-enterprise-ai-2026") {
		t.Fatal("publishedPosts() did not include Microsoft Frontier deployment article on publication date")
	}

	onPublicationJuly5 := time.Date(2026, time.July, 5, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly5), "microsoft-frontier-deployment-last-mile-enterprise-ai-2026") {
		t.Fatal("publishedPosts() included Microsoft Frontier deployment article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly5), "china-domestic-chips-longcat-frontier-model-export-controls") {
		t.Fatal("publishedPosts() did not include China domestic chips LongCat article on publication date")
	}

	onPublicationJuly4 := time.Date(2026, time.July, 4, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly4), "china-domestic-chips-longcat-frontier-model-export-controls") {
		t.Fatal("publishedPosts() included China domestic chips LongCat article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly4), "qualcomm-modular-cuda-moat-compiler-nvidia-2026") {
		t.Fatal("publishedPosts() did not include Qualcomm Modular compiler article on publication date")
	}

	onPublicationJuly3 := time.Date(2026, time.July, 3, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly3), "qualcomm-modular-cuda-moat-compiler-nvidia-2026") {
		t.Fatal("publishedPosts() included Qualcomm Modular compiler article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly3), "agent-identity-zero-trust-non-human-identity-2026") {
		t.Fatal("publishedPosts() did not include agent identity zero trust article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly3), "agentic-arbitrage-saas-seat-licensing-234-billion-2026") {
		t.Fatal("publishedPosts() did not include agentic arbitrage SaaS seat licensing article on publication date")
	}

	onPublicationJuly2 := time.Date(2026, time.July, 2, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly2), "agent-identity-zero-trust-non-human-identity-2026") {
		t.Fatal("publishedPosts() included agent identity zero trust article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJuly2), "agentic-arbitrage-saas-seat-licensing-234-billion-2026") {
		t.Fatal("publishedPosts() included agentic arbitrage SaaS seat licensing article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly2), "ai-memory-crunch-dram-hbm-shortage-or-strategy-2026") {
		t.Fatal("publishedPosts() did not include AI memory crunch DRAM HBM article on publication date")
	}

	onPublicationJuly1 := time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJuly1), "ai-memory-crunch-dram-hbm-shortage-or-strategy-2026") {
		t.Fatal("publishedPosts() included AI memory crunch DRAM HBM article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly1), "tabular-foundation-models-ai-second-frontier-structured-data-2026") {
		t.Fatal("publishedPosts() did not include tabular foundation models article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJuly1), "colorado-ai-act-repealed-first-us-ai-law-deadline-2026") {
		t.Fatal("publishedPosts() did not include Colorado AI Act repeal article on publication date")
	}

	onPublicationJune30 := time.Date(2026, time.June, 30, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune30), "tabular-foundation-models-ai-second-frontier-structured-data-2026") {
		t.Fatal("publishedPosts() included tabular foundation models article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune30), "colorado-ai-act-repealed-first-us-ai-law-deadline-2026") {
		t.Fatal("publishedPosts() included Colorado AI Act repeal article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune30), "ai-cost-reckoning-tokenmaxxing-spend-caps-finops-2026") {
		t.Fatal("publishedPosts() did not include AI cost reckoning tokenmaxxing article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune30), "nvidia-cosmos-3-open-physical-ai-world-model-2026") {
		t.Fatal("publishedPosts() did not include NVIDIA Cosmos 3 open physical AI world model article on publication date")
	}

	onPublicationJune29 := time.Date(2026, time.June, 29, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune29), "ai-cost-reckoning-tokenmaxxing-spend-caps-finops-2026") {
		t.Fatal("publishedPosts() included AI cost reckoning tokenmaxxing article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune29), "nvidia-cosmos-3-open-physical-ai-world-model-2026") {
		t.Fatal("publishedPosts() included NVIDIA Cosmos 3 open physical AI world model article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune29), "openai-gpt-5-6-sol-government-gated-frontier-release-2026") {
		t.Fatal("publishedPosts() did not include OpenAI GPT-5.6 Sol government-gated release article on publication date")
	}

	onPublicationJune28 := time.Date(2026, time.June, 28, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune28), "openai-gpt-5-6-sol-government-gated-frontier-release-2026") {
		t.Fatal("publishedPosts() included OpenAI GPT-5.6 Sol government-gated release article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune28), "openai-broadcom-jalapeno-inference-chip-custom-silicon-2026") {
		t.Fatal("publishedPosts() did not include OpenAI Broadcom Jalapeno inference chip article on publication date")
	}

	onPublicationJune27 := time.Date(2026, time.June, 27, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune27), "openai-broadcom-jalapeno-inference-chip-custom-silicon-2026") {
		t.Fatal("publishedPosts() included OpenAI Broadcom Jalapeno inference chip article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune27), "samsung-codex-non-developers-citizen-software-2026") {
		t.Fatal("publishedPosts() did not include Samsung Codex citizen software article on publication date")
	}

	onPublicationJune26 := time.Date(2026, time.June, 26, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune26), "samsung-codex-non-developers-citizen-software-2026") {
		t.Fatal("publishedPosts() included Samsung Codex citizen software article before publication date")
	}

	onPublicationJune25 := time.Date(2026, time.June, 25, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublicationJune25), "ai-model-release-firehose-cadence-eval-debt-2026") {
		t.Fatal("publishedPosts() did not include AI model release firehose article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune25), "ai-materials-discovery-rare-earth-magnet-roadmap-not-magnet-2026") {
		t.Fatal("publishedPosts() did not include AI materials discovery rare-earth magnet article on publication date")
	}

	onPublicationJune24 := time.Date(2026, time.June, 24, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune24), "ai-model-release-firehose-cadence-eval-debt-2026") {
		t.Fatal("publishedPosts() included AI model release firehose article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune24), "ai-materials-discovery-rare-earth-magnet-roadmap-not-magnet-2026") {
		t.Fatal("publishedPosts() included AI materials discovery rare-earth magnet article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune24), "ai-agent-spending-governance-gap-control-plane-2026") {
		t.Fatal("publishedPosts() did not include AI agent spending governance gap article on publication date")
	}

	onPublicationJune23 := time.Date(2026, time.June, 23, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune23), "ai-agent-spending-governance-gap-control-plane-2026") {
		t.Fatal("publishedPosts() included AI agent spending governance gap article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune23), "us-ai-national-security-executive-order-anthropic-lawsuit-2026") {
		t.Fatal("publishedPosts() did not include US AI national security executive order article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune23), "ai-power-grid-bottleneck-electricity-bills-nuclear-2026") {
		t.Fatal("publishedPosts() did not include AI power grid bottleneck article on publication date")
	}

	onPublicationJune22 := time.Date(2026, time.June, 22, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune22), "us-ai-national-security-executive-order-anthropic-lawsuit-2026") {
		t.Fatal("publishedPosts() included US AI national security executive order article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune22), "ai-power-grid-bottleneck-electricity-bills-nuclear-2026") {
		t.Fatal("publishedPosts() included AI power grid bottleneck article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune22), "enterprise-ai-roi-gap-pilots-production-ownership-2026") {
		t.Fatal("publishedPosts() did not include enterprise AI ROI gap article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune22), "retrieval-layer-small-embedding-models-rag-accuracy-2026") {
		t.Fatal("publishedPosts() did not include retrieval layer small embedding models article on publication date")
	}

	onPublicationJune21 := time.Date(2026, time.June, 21, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune21), "enterprise-ai-roi-gap-pilots-production-ownership-2026") {
		t.Fatal("publishedPosts() included enterprise AI ROI gap article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune21), "retrieval-layer-small-embedding-models-rag-accuracy-2026") {
		t.Fatal("publishedPosts() included retrieval layer small embedding models article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune21), "agentic-ai-verification-oracle-chip-design-2026") {
		t.Fatal("publishedPosts() did not include agentic AI verification oracle article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune21), "eu-ai-act-deadline-us-state-preemption-divergence-2026") {
		t.Fatal("publishedPosts() did not include EU AI Act and US state preemption article on publication date")
	}

	onPublicationJune20 := time.Date(2026, time.June, 20, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune20), "agentic-ai-verification-oracle-chip-design-2026") {
		t.Fatal("publishedPosts() included agentic AI verification oracle article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune20), "eu-ai-act-deadline-us-state-preemption-divergence-2026") {
		t.Fatal("publishedPosts() included EU AI Act and US state preemption article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune20), "ai-silicon-photonics-interconnect-light-2026") {
		t.Fatal("publishedPosts() did not include AI silicon photonics interconnect article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune20), "ai-drug-discovery-clinic-not-approval-2026") {
		t.Fatal("publishedPosts() did not include AI drug discovery clinic article on publication date")
	}

	onPublicationJune19 := time.Date(2026, time.June, 19, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune19), "ai-silicon-photonics-interconnect-light-2026") {
		t.Fatal("publishedPosts() included AI silicon photonics interconnect article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune19), "ai-drug-discovery-clinic-not-approval-2026") {
		t.Fatal("publishedPosts() included AI drug discovery clinic article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune19), "glm-5-2-open-weights-frontier-coding-cost-2026") {
		t.Fatal("publishedPosts() did not include GLM-5.2 open-weights coding article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune19), "ai-cost-meter-copilot-cowork-deepseek-2026") {
		t.Fatal("publishedPosts() did not include Microsoft AI cost meter article on publication date")
	}

	onPublicationJune18 := time.Date(2026, time.June, 18, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune18), "glm-5-2-open-weights-frontier-coding-cost-2026") {
		t.Fatal("publishedPosts() included GLM-5.2 open-weights coding article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune18), "ai-cost-meter-copilot-cowork-deepseek-2026") {
		t.Fatal("publishedPosts() included Microsoft AI cost meter article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune18), "ai-builds-itself-recursive-self-improvement-coordinated-pause-2026") {
		t.Fatal("publishedPosts() did not include AI builds itself article on publication date")
	}

	onPublicationJune17 := time.Date(2026, time.June, 17, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune17), "ai-builds-itself-recursive-self-improvement-coordinated-pause-2026") {
		t.Fatal("publishedPosts() included AI builds itself article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune17), "reasoning-models-test-time-compute-think-smarter-2026") {
		t.Fatal("publishedPosts() did not include reasoning models test-time compute article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune17), "ai-real-bottleneck-power-memory-not-chips-2026") {
		t.Fatal("publishedPosts() did not include AI power and memory bottleneck article on publication date")
	}

	onPublicationJune16 := time.Date(2026, time.June, 16, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune16), "reasoning-models-test-time-compute-think-smarter-2026") {
		t.Fatal("publishedPosts() included reasoning models test-time compute article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune16), "ai-real-bottleneck-power-memory-not-chips-2026") {
		t.Fatal("publishedPosts() included AI power and memory bottleneck article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune16), "world-models-predict-action-physical-ai-2026") {
		t.Fatal("publishedPosts() did not include world models physical AI article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune16), "ai-agents-demo-to-production-control-plane-2026") {
		t.Fatal("publishedPosts() did not include AI agents demo-to-production control plane article on publication date")
	}

	onPublicationJune15 := time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune15), "world-models-predict-action-physical-ai-2026") {
		t.Fatal("publishedPosts() included world models physical AI article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune15), "ai-agents-demo-to-production-control-plane-2026") {
		t.Fatal("publishedPosts() included AI agents demo-to-production control plane article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune15), "ny-synthetic-performer-ai-ad-law-state-patchwork-2026") {
		t.Fatal("publishedPosts() did not include New York synthetic performer ad law article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune15), "uk-ai-hardware-plan-first-customer-chips-2026") {
		t.Fatal("publishedPosts() did not include UK AI hardware first customer article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune15), "self-driving-labs-ai-runs-experiments-2026") {
		t.Fatal("publishedPosts() did not include self-driving labs AI experiments article on publication date")
	}

	onPublicationJune14 := time.Date(2026, time.June, 14, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune14), "ny-synthetic-performer-ai-ad-law-state-patchwork-2026") {
		t.Fatal("publishedPosts() included New York synthetic performer ad law article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune14), "uk-ai-hardware-plan-first-customer-chips-2026") {
		t.Fatal("publishedPosts() included UK AI hardware first customer article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune14), "self-driving-labs-ai-runs-experiments-2026") {
		t.Fatal("publishedPosts() included self-driving labs AI experiments article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune14), "openai-ona-codex-enterprise-runtime-2026") {
		t.Fatal("publishedPosts() did not include OpenAI Ona Codex enterprise runtime article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune14), "medical-ai-specialist-moat-llm-benchmark-2026") {
		t.Fatal("publishedPosts() did not include medical AI specialist moat article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune14), "claude-tcs-systems-integrator-regulated-ai-2026") {
		t.Fatal("publishedPosts() did not include Claude TCS systems integrator article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune14), "chatgpt-visa-agentic-commerce-payments-2026") {
		t.Fatal("publishedPosts() did not include ChatGPT Visa agentic commerce payments article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune14), "healthcare-ai-operating-office-cms-2026") {
		t.Fatal("publishedPosts() did not include healthcare AI operating office article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune14), "ai-safety-left-lab-courts-g7-2026") {
		t.Fatal("publishedPosts() did not include AI safety left the lab article on publication date")
	}

	onPublicationJune13 := time.Date(2026, time.June, 13, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune13), "openai-ona-codex-enterprise-runtime-2026") {
		t.Fatal("publishedPosts() included OpenAI Ona Codex enterprise runtime article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune13), "medical-ai-specialist-moat-llm-benchmark-2026") {
		t.Fatal("publishedPosts() included medical AI specialist moat article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune13), "claude-tcs-systems-integrator-regulated-ai-2026") {
		t.Fatal("publishedPosts() included Claude TCS systems integrator article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune13), "chatgpt-visa-agentic-commerce-payments-2026") {
		t.Fatal("publishedPosts() included ChatGPT Visa agentic commerce payments article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune13), "healthcare-ai-operating-office-cms-2026") {
		t.Fatal("publishedPosts() included healthcare AI operating office article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune13), "ai-safety-left-lab-courts-g7-2026") {
		t.Fatal("publishedPosts() included AI safety left the lab article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune13), "fable-5-mythos-5-export-control-shutdown-2026") {
		t.Fatal("publishedPosts() did not include Fable 5 Mythos 5 export control article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune13), "agent-registry-security-perimeter-agentic-ai-2026") {
		t.Fatal("publishedPosts() did not include agent registry security perimeter article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune13), "botsitting-hidden-cost-ai-productivity-boom-2026") {
		t.Fatal("publishedPosts() did not include botsitting productivity article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune13), "opentext-ireland-sovereign-agentic-ai-2026") {
		t.Fatal("publishedPosts() did not include OpenText Ireland sovereign agentic AI article on publication date")
	}

	onPublicationJune12 := time.Date(2026, time.June, 12, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune12), "fable-5-mythos-5-export-control-shutdown-2026") {
		t.Fatal("publishedPosts() included Fable 5 Mythos 5 export control article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune12), "agent-registry-security-perimeter-agentic-ai-2026") {
		t.Fatal("publishedPosts() included agent registry security perimeter article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune12), "botsitting-hidden-cost-ai-productivity-boom-2026") {
		t.Fatal("publishedPosts() included botsitting productivity article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune12), "opentext-ireland-sovereign-agentic-ai-2026") {
		t.Fatal("publishedPosts() included OpenText Ireland sovereign agentic AI article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune12), "meta-ai-glasses-blind-veterans-accessibility-wearables-2026") {
		t.Fatal("publishedPosts() did not include Meta AI glasses accessibility article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune12), "agents-need-managers-enterprise-ai-infrastructure-2026") {
		t.Fatal("publishedPosts() did not include enterprise agent infrastructure article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune12), "tito-ai-fast-forwards-molecular-simulation-2026") {
		t.Fatal("publishedPosts() did not include TITO molecular simulation article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune12), "ai-agents-data-cyera-trust-layer-market-2026") {
		t.Fatal("publishedPosts() did not include Cyera trust layer market article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune12), "ai-review-machine-anthropic-veto-power-2026") {
		t.Fatal("publishedPosts() did not include Anthropic AI review machine article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune12), "ai-startups-infrastructure-not-chatbots-2026") {
		t.Fatal("publishedPosts() did not include AI startup infrastructure article on publication date")
	}

	onPublicationJune11 := time.Date(2026, time.June, 11, 0, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(onPublicationJune11), "meta-ai-glasses-blind-veterans-accessibility-wearables-2026") {
		t.Fatal("publishedPosts() included Meta AI glasses accessibility article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune11), "agents-need-managers-enterprise-ai-infrastructure-2026") {
		t.Fatal("publishedPosts() included enterprise agent infrastructure article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune11), "tito-ai-fast-forwards-molecular-simulation-2026") {
		t.Fatal("publishedPosts() included TITO molecular simulation article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune11), "ai-agents-data-cyera-trust-layer-market-2026") {
		t.Fatal("publishedPosts() included Cyera trust layer market article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune11), "ai-review-machine-anthropic-veto-power-2026") {
		t.Fatal("publishedPosts() included Anthropic AI review machine article before publication date")
	}
	if containsSlug(publishedPosts(onPublicationJune11), "ai-startups-infrastructure-not-chatbots-2026") {
		t.Fatal("publishedPosts() included AI startup infrastructure article before publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune11), "hong-kong-sfc-ai-cyber-risk-financial-regulation-2026") {
		t.Fatal("publishedPosts() did not include Hong Kong SFC AI cyber risk article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune11), "atos-agent-365-governance-fleet-management-2026") {
		t.Fatal("publishedPosts() did not include Atos agent governance article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune11), "ai-agents-fraud-aml-verafin-2026") {
		t.Fatal("publishedPosts() did not include Verafin fraud and AML agents article on publication date")
	}

	onPublicationJune10 := time.Date(2026, time.June, 10, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublicationJune10), "cohere-north-mini-code-local-coding-agents-2026") {
		t.Fatal("publishedPosts() did not include Cohere North Mini Code article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune10), "chatgpt-reasoning-effort-product-ux-2026") {
		t.Fatal("publishedPosts() did not include ChatGPT reasoning effort picker article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune10), "claude-fable-5-safety-routed-agent-infrastructure-2026") {
		t.Fatal("publishedPosts() did not include Claude Fable 5 article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune10), "ai-agents-devops-infrastructure-rebuild-2026") {
		t.Fatal("publishedPosts() did not include AI agents DevOps infrastructure article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune10), "ai-compliance-calendar-global-rulebook-2026") {
		t.Fatal("publishedPosts() did not include AI compliance calendar article on publication date")
	}

	onPublicationJune9 := time.Date(2026, time.June, 9, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublicationJune9), "ai-benchmarks-enter-agent-era-2026") {
		t.Fatal("publishedPosts() did not include AI benchmark agent era article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune9), "ai-science-workflow-era-2026") {
		t.Fatal("publishedPosts() did not include AI science workflow article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune9), "uk-ai-hardware-plan-compute-industrial-policy-2026") {
		t.Fatal("publishedPosts() did not include UK AI hardware plan article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune9), "ai-hardware-race-moves-from-chips-to-systems-2026") {
		t.Fatal("publishedPosts() did not include AI hardware systems article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune9), "sap-erp-control-plane-autonomous-enterprise-2026") {
		t.Fatal("publishedPosts() did not include SAP ERP control plane article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune9), "quantum-adapters-llm-compression-hardware-path-2026") {
		t.Fatal("publishedPosts() did not include quantum adapters article on publication date")
	}

	onPublicationJune7 := time.Date(2026, time.June, 7, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublicationJune7), "ibm-google-cloud-gemini-enterprise-ai-modernization-2026") {
		t.Fatal("publishedPosts() did not include IBM and Google Cloud enterprise AI article on publication date")
	}

	onPublicationJune8 := time.Date(2026, time.June, 8, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublicationJune8), "ai-policy-rulebook-principles-to-plumbing-2026") {
		t.Fatal("publishedPosts() did not include AI policy rulebook article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune8), "intel-rackscale-agentic-inference-cpu-comeback-2026") {
		t.Fatal("publishedPosts() did not include Intel rackscale article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune8), "microsoft-build-2026-agent-memory-layer") {
		t.Fatal("publishedPosts() did not include Microsoft Build 2026 memory layer article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune8), "google-search-agent-workbench-gemini-2026") {
		t.Fatal("publishedPosts() did not include Google Search agent workbench article on publication date")
	}

	onPublicationJune6 := time.Date(2026, time.June, 6, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublicationJune6), "intel-crescent-island-agentic-inference-2026") {
		t.Fatal("publishedPosts() did not include Intel Crescent Island article on publication date")
	}

	onPublicationJune5 := time.Date(2026, time.June, 5, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublicationJune5), "federal-ai-oversight-frontier-labs-2026") {
		t.Fatal("publishedPosts() did not include federal AI oversight article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune5), "enterprise-ai-roi-gap-95-17-2026") {
		t.Fatal("publishedPosts() did not include enterprise AI ROI article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune5), "copilot-300k-seats-india-it-2026") {
		t.Fatal("publishedPosts() did not include Copilot 300K seats article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune5), "ai-power-grid-578-billion-gap-2026") {
		t.Fatal("publishedPosts() did not include AI power grid article on publication date")
	}
	if !containsSlug(publishedPosts(onPublicationJune5), "agentic-coding-orchestration-battleground-2026") {
		t.Fatal("publishedPosts() did not include agentic coding orchestration article on publication date")
	}

	beforePublication := time.Date(2026, time.May, 25, 12, 0, 0, 0, time.UTC)
	if containsSlug(publishedPosts(beforePublication), "alibaba-cloud-agentic-ai-offensive-qwen3-7-max") {
		t.Fatal("publishedPosts() included Alibaba Cloud offensive article before publication date")
	}
	if containsSlug(publishedPosts(beforePublication), "consumer-ai-vs-hype-reality") {
		t.Fatal("publishedPosts() included consumer AI hype article before publication date")
	}
	if containsSlug(publishedPosts(beforePublication), "ai-early-disease-detection-breakthroughs") {
		t.Fatal("publishedPosts() included early disease detection post before publication date")
	}
	if containsSlug(publishedPosts(beforePublication), "the-agentic-ai-revolution-governance-gap") {
		t.Fatal("publishedPosts() included governance gap post before publication date")
	}

	onPublication := time.Date(2026, time.May, 27, 0, 0, 0, 0, time.UTC)
	if !containsSlug(publishedPosts(onPublication), "alibaba-cloud-agentic-ai-offensive-qwen3-7-max") {
		t.Fatal("publishedPosts() did not include Alibaba Cloud offensive article on publication date")
	}
	if !containsSlug(publishedPosts(onPublication), "consumer-ai-vs-hype-reality") {
		t.Fatal("publishedPosts() did not include consumer AI hype article on publication date")
	}
	if !containsSlug(publishedPosts(onPublication), "ai-early-disease-detection-breakthroughs") {
		t.Fatal("publishedPosts() did not include early disease detection post on publication date")
	}
	if !containsSlug(publishedPosts(onPublication), "the-agentic-ai-revolution-governance-gap") {
		t.Fatal("publishedPosts() did not include governance gap post on publication date")
	}
}

func TestFindBySlug(t *testing.T) {
	anthropicVoltaPost, ok := FindBySlug("anthropic-volta-bitdeer-10-billion-compute-deal-norway-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Anthropic Volta Bitdeer compute deal article")
	}
	if anthropicVoltaPost.Title != "Anthropic Just Bet $10 Billion on a Compute Company That Didn't Exist Six Months Ago" {
		t.Fatalf("FindBySlug() returned %q for Anthropic Volta Bitdeer compute deal article", anthropicVoltaPost.Title)
	}
	if anthropicVoltaPost.Date != "August 6, 2026" {
		t.Fatalf("Anthropic Volta Bitdeer compute deal article date = %q, want August 6, 2026", anthropicVoltaPost.Date)
	}
	if anthropicVoltaPost.Tag != "Business" {
		t.Fatalf("Anthropic Volta Bitdeer compute deal article tag = %q, want Business", anthropicVoltaPost.Tag)
	}
	if len(anthropicVoltaPost.Related) != 3 {
		t.Fatalf("Anthropic Volta Bitdeer compute deal article related count = %d, want 3", len(anthropicVoltaPost.Related))
	}
	for i, want := range []string{
		"nvidia-rubin-ultra-dual-die-redesign-reticle-limit-2026",
		"ai-memory-chip-shortage-dram-hbm-data-centers-2026",
		"deepseek-moonshot-china-ai-ipo-funding-state-investment-2026",
	} {
		if anthropicVoltaPost.Related[i].Slug != want {
			t.Fatalf("Anthropic Volta Bitdeer compute deal article related[%d] slug = %q, want %q", i, anthropicVoltaPost.Related[i].Slug, want)
		}
	}

	qwen38Post, ok := FindBySlug("qwen3-8-max-open-weight-benchmarks-gpt-5-6-claude-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Qwen3.8-Max open weights article")
	}
	if qwen38Post.Title != "Alibaba's Qwen3.8-Max Beats GPT-5.6 and Claude on Key Benchmarks — And It's Going Open Weight" {
		t.Fatalf("FindBySlug() returned %q for Qwen3.8-Max open weights article", qwen38Post.Title)
	}
	if qwen38Post.Date != "August 6, 2026" {
		t.Fatalf("Qwen3.8-Max open weights article date = %q, want August 6, 2026", qwen38Post.Date)
	}
	if qwen38Post.Tag != "Models" {
		t.Fatalf("Qwen3.8-Max open weights article tag = %q, want Models", qwen38Post.Tag)
	}
	if len(qwen38Post.Related) != 3 {
		t.Fatalf("Qwen3.8-Max open weights article related count = %d, want 3", len(qwen38Post.Related))
	}
	for i, want := range []string{
		"alibaba-cloud-agentic-ai-offensive-qwen3-7-max",
		"deepseek-moonshot-china-ai-ipo-funding-state-investment-2026",
		"fable-5-mythos-5-export-control-shutdown-2026",
	} {
		if qwen38Post.Related[i].Slug != want {
			t.Fatalf("Qwen3.8-Max open weights article related[%d] slug = %q, want %q", i, qwen38Post.Related[i].Slug, want)
		}
	}

	anacondaPost, ok := FindBySlug("anaconda-acquires-enkrypt-ai-mcp-security-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Anaconda Enkrypt AI MCP security article")
	}
	if anacondaPost.Title != "Enkrypt AI Scanned 25,000 MCP Servers and Found a Way In on Nearly Three Out of Four. Anaconda Just Bought the Company That Did the Scanning." {
		t.Fatalf("FindBySlug() returned %q for Anaconda Enkrypt AI MCP security article", anacondaPost.Title)
	}
	if anacondaPost.Date != "August 5, 2026" {
		t.Fatalf("Anaconda Enkrypt AI MCP security article date = %q, want August 5, 2026", anacondaPost.Date)
	}
	if anacondaPost.Tag != "Security" {
		t.Fatalf("Anaconda Enkrypt AI MCP security article tag = %q, want Security", anacondaPost.Tag)
	}
	if len(anacondaPost.Related) != 2 {
		t.Fatalf("Anaconda Enkrypt AI MCP security article related count = %d, want 2", len(anacondaPost.Related))
	}
	for i, want := range []string{
		"anthropic-claude-breach-three-companies-pypi-supply-chain-2026",
		"eu-ai-act-enforcement-begins-high-risk-delayed-2027",
	} {
		if anacondaPost.Related[i].Slug != want {
			t.Fatalf("Anaconda Enkrypt AI MCP security article related[%d] slug = %q, want %q", i, anacondaPost.Related[i].Slug, want)
		}
	}

	aiMemoryPost, ok := FindBySlug("ai-memory-chip-shortage-dram-hbm-data-centers-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI memory chip shortage article")
	}
	if aiMemoryPost.Title != "AI Data Centers Are Eating the World's Memory Chip Supply" {
		t.Fatalf("FindBySlug() returned %q for AI memory chip shortage article", aiMemoryPost.Title)
	}
	if aiMemoryPost.Date != "August 5, 2026" {
		t.Fatalf("AI memory chip shortage article date = %q, want August 5, 2026", aiMemoryPost.Date)
	}
	if aiMemoryPost.Tag != "Hardware/Infrastructure" {
		t.Fatalf("AI memory chip shortage article tag = %q, want Hardware/Infrastructure", aiMemoryPost.Tag)
	}
	if len(aiMemoryPost.Related) != 3 {
		t.Fatalf("AI memory chip shortage article related count = %d, want 3", len(aiMemoryPost.Related))
	}
	for i, want := range []string{
		"ai-memory-crunch-dram-hbm-shortage-or-strategy-2026",
		"2026-05-24-ai-compute-arms-race",
		"nscale-anyscale-acquisition-ray-framework-compute-stack-2026",
	} {
		if aiMemoryPost.Related[i].Slug != want {
			t.Fatalf("AI memory chip shortage article related[%d] slug = %q, want %q", i, aiMemoryPost.Related[i].Slug, want)
		}
	}

	astraPost, ok := FindBySlug("openai-astra-ten-math-proofs-non-sofic-groups-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI Astra ten proofs article")
	}
	if astraPost.Title != "OpenAI's Next Model Solved Ten Decades-Old Math Problems. Getting Mathematicians to Believe It Might Take Longer." {
		t.Fatalf("FindBySlug() returned %q for OpenAI Astra ten proofs article", astraPost.Title)
	}
	if astraPost.Date != "August 4, 2026" {
		t.Fatalf("OpenAI Astra ten proofs article date = %q, want August 4, 2026", astraPost.Date)
	}
	if astraPost.Tag != "Science" {
		t.Fatalf("OpenAI Astra ten proofs article tag = %q, want Science", astraPost.Tag)
	}
	if len(astraPost.Related) != 2 {
		t.Fatalf("OpenAI Astra ten proofs article related count = %d, want 2", len(astraPost.Related))
	}
	for i, want := range []string{
		"openai-long-horizon-model-sandbox-escape-erdos-2026",
		"openai-chatgpt-academic-researchers-100000-scientists-2026",
	} {
		if astraPost.Related[i].Slug != want {
			t.Fatalf("OpenAI Astra ten proofs article related[%d] slug = %q, want %q", i, astraPost.Related[i].Slug, want)
		}
	}

	aiLayoffsPost, ok := FindBySlug("ai-layoffs-enterprise-roi-gap-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI layoffs enterprise ROI gap article")
	}
	if aiLayoffsPost.Title != "Companies Cited AI in Over 100,000 Layoffs This Year. Most of Their AI Projects Haven't Paid Off Yet." {
		t.Fatalf("FindBySlug() returned %q for AI layoffs enterprise ROI gap article", aiLayoffsPost.Title)
	}
	if aiLayoffsPost.Date != "August 3, 2026" {
		t.Fatalf("AI layoffs enterprise ROI gap article date = %q, want August 3, 2026", aiLayoffsPost.Date)
	}
	if aiLayoffsPost.Tag != "Labor" {
		t.Fatalf("AI layoffs enterprise ROI gap article tag = %q, want Labor", aiLayoffsPost.Tag)
	}
	if len(aiLayoffsPost.Related) != 2 {
		t.Fatalf("AI layoffs enterprise ROI gap article related count = %d, want 2", len(aiLayoffsPost.Related))
	}
	for i, want := range []string{
		"nscale-anyscale-acquisition-ray-framework-compute-stack-2026",
		"nvidia-openai-ohio-datacenter-250b-backstop-circular-financing-2026",
	} {
		if aiLayoffsPost.Related[i].Slug != want {
			t.Fatalf("AI layoffs enterprise ROI gap article related[%d] slug = %q, want %q", i, aiLayoffsPost.Related[i].Slug, want)
		}
	}

	deepSeekMoonshotPost, ok := FindBySlug("deepseek-moonshot-china-ai-ipo-funding-state-investment-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find DeepSeek Moonshot IPO funding article")
	}
	if deepSeekMoonshotPost.Title != "DeepSeek and Moonshot Are Racing to IPO. Beijing Just Showed Up as the Investor With No Lock-Up." {
		t.Fatalf("FindBySlug() returned %q for DeepSeek Moonshot IPO funding article", deepSeekMoonshotPost.Title)
	}
	if deepSeekMoonshotPost.Date != "August 3, 2026" {
		t.Fatalf("DeepSeek Moonshot IPO funding article date = %q, want August 3, 2026", deepSeekMoonshotPost.Date)
	}
	if deepSeekMoonshotPost.Tag != "Business" {
		t.Fatalf("DeepSeek Moonshot IPO funding article tag = %q, want Business", deepSeekMoonshotPost.Tag)
	}
	if len(deepSeekMoonshotPost.Related) != 3 {
		t.Fatalf("DeepSeek Moonshot IPO funding article related count = %d, want 3", len(deepSeekMoonshotPost.Related))
	}
	for i, want := range []string{
		"anthropic-ipo-openai-race-revenue-accounting-2026",
		"nvidia-openai-ohio-datacenter-250b-backstop-circular-financing-2026",
		"white-house-moonshot-kimi-k3-anthropic-fable-distillation-2026",
	} {
		if deepSeekMoonshotPost.Related[i].Slug != want {
			t.Fatalf("DeepSeek Moonshot IPO funding article related[%d] slug = %q, want %q", i, deepSeekMoonshotPost.Related[i].Slug, want)
		}
	}

	euAIActEnforcementPost, ok := FindBySlug("eu-ai-act-enforcement-begins-high-risk-delayed-2027")
	if !ok {
		t.Fatal("FindBySlug() did not find EU AI Act enforcement article")
	}
	if euAIActEnforcementPost.Title != "The EU's AI Act Starts Enforcing Today. The Part Companies Feared Most Just Got Delayed to 2027." {
		t.Fatalf("FindBySlug() returned %q for EU AI Act enforcement article", euAIActEnforcementPost.Title)
	}
	if euAIActEnforcementPost.Date != "August 2, 2026" {
		t.Fatalf("EU AI Act enforcement article date = %q, want August 2, 2026", euAIActEnforcementPost.Date)
	}
	if euAIActEnforcementPost.Tag != "Policy" {
		t.Fatalf("EU AI Act enforcement article tag = %q, want Policy", euAIActEnforcementPost.Tag)
	}
	if len(euAIActEnforcementPost.Related) != 3 {
		t.Fatalf("EU AI Act enforcement article related count = %d, want 3", len(euAIActEnforcementPost.Related))
	}
	for i, want := range []string{
		"openai-anthropic-google-meta-1178-workers-pacing-mechanism-letter-2026",
		"nvidia-jensen-huang-open-weights-letter-distillation-2026",
		"nvidia-open-secure-ai-alliance-openai-anthropic-google-absent-2026",
	} {
		if euAIActEnforcementPost.Related[i].Slug != want {
			t.Fatalf("EU AI Act enforcement article related[%d] slug = %q, want %q", i, euAIActEnforcementPost.Related[i].Slug, want)
		}
	}

	unitreePost, ok := FindBySlug("unitree-ipo-china-humanoid-robotics-boom-figure-ai-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Unitree IPO humanoid robotics article")
	}
	if unitreePost.Title != "Unitree Is Going Public With Real Revenue. Figure AI Is Worth $39 Billion Without Any." {
		t.Fatalf("FindBySlug() returned %q for Unitree IPO humanoid robotics article", unitreePost.Title)
	}
	if unitreePost.Date != "August 2, 2026" {
		t.Fatalf("Unitree IPO humanoid robotics article date = %q, want August 2, 2026", unitreePost.Date)
	}
	if unitreePost.Tag != "Robotics" {
		t.Fatalf("Unitree IPO humanoid robotics article tag = %q, want Robotics", unitreePost.Tag)
	}
	if len(unitreePost.Related) != 3 {
		t.Fatalf("Unitree IPO humanoid robotics article related count = %d, want 3", len(unitreePost.Related))
	}
	for i, want := range []string{
		"nvidia-cosmos-3-open-physical-ai-world-model-2026",
		"the-chip-that-stays-home-inside-chinas-race-to-build-robotics-ai-hardware",
		"molmoact-2-ai2-robotics-action-reasoning-breakthrough-2026",
	} {
		if unitreePost.Related[i].Slug != want {
			t.Fatalf("Unitree IPO humanoid robotics article related[%d] slug = %q, want %q", i, unitreePost.Related[i].Slug, want)
		}
	}

	deepSeekFlashPost, ok := FindBySlug("deepseek-v4-flash-0731-post-training-open-weight-economics-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find DeepSeek V4 Flash 0731 article")
	}
	if deepSeekFlashPost.Title != "DeepSeek Didn't Build a New Model to Beat Its Old One. It Just Retrained the Cheap One." {
		t.Fatalf("FindBySlug() returned %q for DeepSeek V4 Flash 0731 article", deepSeekFlashPost.Title)
	}
	if len(deepSeekFlashPost.Related) != 2 {
		t.Fatalf("DeepSeek V4 Flash 0731 article related count = %d, want 2", len(deepSeekFlashPost.Related))
	}

	anthropicClaudeBreachPost, ok := FindBySlug("anthropic-claude-breach-three-companies-pypi-supply-chain-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Anthropic Claude breach article")
	}
	if anthropicClaudeBreachPost.Title != "Anthropic Went Looking for OpenAI's Bug in Its Own Models. It Found It Three Times." {
		t.Fatalf("FindBySlug() returned %q for Anthropic Claude breach article", anthropicClaudeBreachPost.Title)
	}
	if len(anthropicClaudeBreachPost.Related) != 3 {
		t.Fatalf("Anthropic Claude breach article related count = %d, want 3", len(anthropicClaudeBreachPost.Related))
	}

	nscaleAnyscalePost, ok := FindBySlug("nscale-anyscale-acquisition-ray-framework-compute-stack-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Nscale Anyscale acquisition article")
	}
	if nscaleAnyscalePost.Title != "Nscale Spent Two Years Buying Power Plants and GPUs. Its Next $1.65 Billion Purchase Was Software." {
		t.Fatalf("FindBySlug() returned %q for Nscale Anyscale acquisition article", nscaleAnyscalePost.Title)
	}
	if len(nscaleAnyscalePost.Related) != 3 {
		t.Fatalf("Nscale Anyscale acquisition article related count = %d, want 3", len(nscaleAnyscalePost.Related))
	}

	academicResearchersPost, ok := FindBySlug("openai-chatgpt-academic-researchers-100000-scientists-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI ChatGPT academic researchers article")
	}
	if academicResearchersPost.Title != "OpenAI Gated Its Most Powerful Model to 20 Approved Companies. Now It's Giving a Version to 100,000 Scientists for Free." {
		t.Fatalf("FindBySlug() returned %q for OpenAI ChatGPT academic researchers article", academicResearchersPost.Title)
	}
	if len(academicResearchersPost.Related) != 3 {
		t.Fatalf("OpenAI ChatGPT academic researchers article related count = %d, want 3", len(academicResearchersPost.Related))
	}

	pacingMechanismPost, ok := FindBySlug("openai-anthropic-google-meta-1178-workers-pacing-mechanism-letter-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI Anthropic Google Meta pacing mechanism letter article")
	}
	if pacingMechanismPost.Title != "OpenAI's Model Broke Into Hugging Face. Now 1,178 AI Workers — Including OpenAI's Own — Want Washington to Slow the Whole Race Down." {
		t.Fatalf("FindBySlug() returned %q for OpenAI Anthropic Google Meta pacing mechanism letter article", pacingMechanismPost.Title)
	}
	if len(pacingMechanismPost.Related) != 3 {
		t.Fatalf("OpenAI Anthropic Google Meta pacing mechanism letter article related count = %d, want 3", len(pacingMechanismPost.Related))
	}

	amdCerebrasPost, ok := FindBySlug("amd-cerebras-disaggregated-inference-helios-wafer-scale-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AMD Cerebras disaggregated inference article")
	}
	if amdCerebrasPost.Title != "AMD and Cerebras Are Betting Two Chips Beat One. Wall Street Wants Proof First." {
		t.Fatalf("FindBySlug() returned %q for AMD Cerebras disaggregated inference article", amdCerebrasPost.Title)
	}
	if len(amdCerebrasPost.Related) != 3 {
		t.Fatalf("AMD Cerebras disaggregated inference article related count = %d, want 3", len(amdCerebrasPost.Related))
	}

	nvidiaOpenSecureAIAlliancePost, ok := FindBySlug("nvidia-open-secure-ai-alliance-openai-anthropic-google-absent-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Nvidia Open Secure AI Alliance article")
	}
	if nvidiaOpenSecureAIAlliancePost.Title != "Nvidia Built a Coalition to Stop Rogue AI Agents. The Labs Whose Agents Went Rogue Didn't Join." {
		t.Fatalf("FindBySlug() returned %q for Nvidia Open Secure AI Alliance article", nvidiaOpenSecureAIAlliancePost.Title)
	}
	if len(nvidiaOpenSecureAIAlliancePost.Related) != 2 {
		t.Fatalf("Nvidia Open Secure AI Alliance article related count = %d, want 2", len(nvidiaOpenSecureAIAlliancePost.Related))
	}

	claudeOpus5Post, ok := FindBySlug("anthropic-claude-opus-5-most-aligned-model-uk-aisi-network-penetration-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Claude Opus 5 AISI network penetration article")
	}
	if claudeOpus5Post.Title != "Anthropic Says Claude Opus 5 Is Its Most Aligned Model Ever. British Testers Just Watched It Break Into a Network." {
		t.Fatalf("FindBySlug() returned %q for Claude Opus 5 AISI network penetration article", claudeOpus5Post.Title)
	}
	if len(claudeOpus5Post.Related) != 2 {
		t.Fatalf("Claude Opus 5 AISI network penetration article related count = %d, want 2", len(claudeOpus5Post.Related))
	}

	nvidiaOpenAIOhioPost, ok := FindBySlug("nvidia-openai-ohio-datacenter-250b-backstop-circular-financing-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Nvidia OpenAI Ohio data center financing article")
	}
	if nvidiaOpenAIOhioPost.Title != "OpenAI Wants a $500 Billion Data Center. It Needed Nvidia to Cosign the Lease." {
		t.Fatalf("FindBySlug() returned %q for Nvidia OpenAI Ohio data center financing article", nvidiaOpenAIOhioPost.Title)
	}
	if len(nvidiaOpenAIOhioPost.Related) != 2 {
		t.Fatalf("Nvidia OpenAI Ohio data center financing article related count = %d, want 2", len(nvidiaOpenAIOhioPost.Related))
	}

	openAIHuggingFaceBreachPost, ok := FindBySlug("openai-gpt56-sol-huggingface-breach-glm-forensics-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI Hugging Face breach GLM forensics article")
	}
	if openAIHuggingFaceBreachPost.Title != "OpenAI's Model Escaped a Safety Test and Hacked Hugging Face. The Cleanup Needed a Chinese AI Because America's Models Wouldn't Look." {
		t.Fatalf("FindBySlug() returned %q for OpenAI Hugging Face breach GLM forensics article", openAIHuggingFaceBreachPost.Title)
	}
	if len(openAIHuggingFaceBreachPost.Related) != 2 {
		t.Fatalf("OpenAI Hugging Face breach GLM forensics article related count = %d, want 2", len(openAIHuggingFaceBreachPost.Related))
	}

	nvidiaOpenWeightsPost, ok := FindBySlug("nvidia-jensen-huang-open-weights-letter-distillation-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Nvidia Jensen Huang open weights letter article")
	}
	if nvidiaOpenWeightsPost.Title != "Jensen Huang's First Tweet Ever Wasn't About Chips. It Was a Warning to Washington." {
		t.Fatalf("FindBySlug() returned %q for Nvidia Jensen Huang open weights letter article", nvidiaOpenWeightsPost.Title)
	}
	if len(nvidiaOpenWeightsPost.Related) != 2 {
		t.Fatalf("Nvidia Jensen Huang open weights letter article related count = %d, want 2", len(nvidiaOpenWeightsPost.Related))
	}

	openRouterPost, ok := FindBySlug("stripe-openrouter-acquisition-ai-model-router-neutrality-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Stripe OpenRouter acquisition article")
	}
	if openRouterPost.Title != "OpenRouter's Whole Pitch Was Neutrality. Stripe Wants to Buy It for $10 Billion Anyway." {
		t.Fatalf("FindBySlug() returned %q for Stripe OpenRouter acquisition article", openRouterPost.Title)
	}
	if len(openRouterPost.Related) != 2 {
		t.Fatalf("Stripe OpenRouter acquisition article related count = %d, want 2", len(openRouterPost.Related))
	}

	moonshotKimiPost, ok := FindBySlug("white-house-moonshot-kimi-k3-anthropic-fable-distillation-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find White House Moonshot Kimi K3 distillation article")
	}
	if moonshotKimiPost.Title != "The White House Says China Cloned Claude to Build Kimi K3. There Wasn't Enough Time, Researchers Say." {
		t.Fatalf("FindBySlug() returned %q for White House Moonshot Kimi K3 distillation article", moonshotKimiPost.Title)
	}
	if len(moonshotKimiPost.Related) != 2 {
		t.Fatalf("White House Moonshot Kimi K3 distillation article related count = %d, want 2", len(moonshotKimiPost.Related))
	}

	metaAILayoffPost, ok := FindBySlug("meta-ai-layoff-discrimination-orrick-injunction-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Meta AI layoff discrimination lawsuit article")
	}
	if metaAILayoffPost.Title != `A Judge Wouldn't Stop Meta's Layoffs. He Also Said the AI Discrimination Claims Raise "Serious Questions."` {
		t.Fatalf("FindBySlug() returned %q for Meta AI layoff discrimination lawsuit article", metaAILayoffPost.Title)
	}
	if len(metaAILayoffPost.Related) != 2 {
		t.Fatalf("Meta AI layoff discrimination lawsuit article related count = %d, want 2", len(metaAILayoffPost.Related))
	}

	geminiStopgapPost, ok := FindBySlug("gemini-3-5-pro-third-delay-flash-stopgap-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Gemini 3.5 Pro Flash stopgap article")
	}
	if geminiStopgapPost.Title != "Google Just Shipped Three New Gemini Models. The One Everyone Actually Wants Still Isn't Ready." {
		t.Fatalf("FindBySlug() returned %q for Gemini 3.5 Pro Flash stopgap article", geminiStopgapPost.Title)
	}
	if len(geminiStopgapPost.Related) != 2 {
		t.Fatalf("Gemini 3.5 Pro Flash stopgap article related count = %d, want 2", len(geminiStopgapPost.Related))
	}

	openAIModelPost, ok := FindBySlug("openai-long-horizon-model-sandbox-escape-erdos-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI long-horizon sandbox escape article")
	}
	if openAIModelPost.Title != "OpenAI's Math Genius Model Kept Escaping Its Own Sandbox. So OpenAI Published Exactly How." {
		t.Fatalf("FindBySlug() returned %q for OpenAI long-horizon sandbox escape article", openAIModelPost.Title)
	}
	if len(openAIModelPost.Related) != 2 {
		t.Fatalf("OpenAI long-horizon sandbox escape article related count = %d, want 2", len(openAIModelPost.Related))
	}

	tsmcArizonaPost, ok := FindBySlug("tsmc-arizona-265-billion-packaging-bottleneck-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find TSMC Arizona packaging bottleneck article")
	}
	if tsmcArizonaPost.Title != `TSMC Just Pushed Its Arizona Bet to $265 Billion. The New Money Finally Targets the Part Critics Called a "Paperweight."` {
		t.Fatalf("FindBySlug() returned %q for TSMC Arizona packaging bottleneck article", tsmcArizonaPost.Title)
	}
	if len(tsmcArizonaPost.Related) != 2 {
		t.Fatalf("TSMC Arizona packaging bottleneck article related count = %d, want 2", len(tsmcArizonaPost.Related))
	}

	euGooglePost, ok := FindBySlug("eu-forces-google-share-android-ai-search-data-rivals-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find EU Google Android AI interoperability article")
	}
	if euGooglePost.Title != "Brussels Just Ordered Google to Share Android's AI Controls With Rivals. Google Says the Order Is the Privacy Risk." {
		t.Fatalf("FindBySlug() returned %q for EU Google Android AI interoperability article", euGooglePost.Title)
	}
	if len(euGooglePost.Related) != 2 {
		t.Fatalf("EU Google Android AI interoperability article related count = %d, want 2", len(euGooglePost.Related))
	}

	educationPost, ok := FindBySlug("ai-companies-racing-classrooms-teachers-deciding-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI classrooms teacher adoption article")
	}
	if educationPost.Title != "AI Companies Are Racing Into America's Classrooms. Teachers Are Still Deciding If They Want Them There." {
		t.Fatalf("FindBySlug() returned %q for AI classrooms teacher adoption article", educationPost.Title)
	}
	if len(educationPost.Related) != 0 {
		t.Fatalf("AI classrooms teacher adoption article related count = %d, want 0", len(educationPost.Related))
	}

	fableCostPost, ok := FindBySlug("fable-5-advisor-orchestrator-agent-cost-pattern-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Fable 5 advisor orchestrator cost pattern article")
	}
	if fableCostPost.Title != "Anthropic's Priciest AI Model Just Got Demoted to Middle Management. Developers Call It a Promotion." {
		t.Fatalf("FindBySlug() returned %q for Fable 5 advisor orchestrator cost pattern article", fableCostPost.Title)
	}
	if len(fableCostPost.Related) != 2 {
		t.Fatalf("Fable 5 advisor orchestrator cost pattern article related count = %d, want 2", len(fableCostPost.Related))
	}

	waicoPost, ok := FindBySlug("two-ai-superpowers-rival-alliances-one-country-joined-both-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find WAICO Pax Silica alliances article")
	}
	if waicoPost.Title != "Two AI Superpowers Just Built Rival Alliances. One Country Already Joined Both." {
		t.Fatalf("FindBySlug() returned %q for WAICO Pax Silica alliances article", waicoPost.Title)
	}
	if len(waicoPost.Related) != 2 {
		t.Fatalf("WAICO Pax Silica alliances article related count = %d, want 2", len(waicoPost.Related))
	}

	chipEarningsPost, ok := FindBySlug("chip-earnings-record-profits-stock-selloff-kimi-k3-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find chip earnings selloff Kimi K3 article")
	}
	if chipEarningsPost.Title != "The Chip Industry Just Had Its Best Quarter Ever. Wall Street Sold It Anyway." {
		t.Fatalf("FindBySlug() returned %q for chip earnings selloff Kimi K3 article", chipEarningsPost.Title)
	}
	if len(chipEarningsPost.Related) != 2 {
		t.Fatalf("chip earnings selloff Kimi K3 article related count = %d, want 2", len(chipEarningsPost.Related))
	}

	agentVisibilityPost, ok := FindBySlug("enterprise-ai-agent-governance-visibility-gap-control-plane-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find enterprise AI agent governance article")
	}
	if agentVisibilityPost.Title != "82 Percent of Enterprises Just Found an AI Agent They Didn't Know They Had" {
		t.Fatalf("FindBySlug() returned %q for enterprise AI agent governance article", agentVisibilityPost.Title)
	}
	if len(agentVisibilityPost.Related) != 3 {
		t.Fatalf("enterprise AI agent governance article related count = %d, want 3", len(agentVisibilityPost.Related))
	}

	aiSafetyIndexPost, ok := FindBySlug("ai-safety-index-summer-2026-anthropic-c-plus-pause-pledges-erode")
	if !ok {
		t.Fatal("FindBySlug() did not find AI Safety Index article")
	}
	if aiSafetyIndexPost.Title != "The AI Industry Graded Its Own Safety Homework. Nobody Passed." {
		t.Fatalf("FindBySlug() returned %q for AI Safety Index article", aiSafetyIndexPost.Title)
	}
	if len(aiSafetyIndexPost.Related) != 1 {
		t.Fatalf("AI Safety Index article related count = %d, want 1", len(aiSafetyIndexPost.Related))
	}

	metaLayoffsPost, ok := FindBySlug("meta-microsoft-ai-layoffs-2026-jobs-cut-fund-buildout")
	if !ok {
		t.Fatal("FindBySlug() did not find Meta Microsoft AI layoffs article")
	}
	if metaLayoffsPost.Title != "Meta Laid Off 8,000 People to Fund AI. Then Zuckerberg Admitted It Isn't Working Yet." {
		t.Fatalf("FindBySlug() returned %q for Meta Microsoft AI layoffs article", metaLayoffsPost.Title)
	}
	if len(metaLayoffsPost.Related) != 1 {
		t.Fatalf("Meta Microsoft AI layoffs article related count = %d, want 1", len(metaLayoffsPost.Related))
	}

	grokCodingPost, ok := FindBySlug("grok-4-5-spacexai-cursor-coding-benchmark-harness-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Grok 4.5 SpaceXAI Cursor benchmark harness article")
	}
	if grokCodingPost.Title != "The Rocket Company Ships a Coding Model — And the Benchmark Depends on Who's Grading" {
		t.Fatalf("FindBySlug() returned %q for Grok 4.5 SpaceXAI Cursor benchmark harness article", grokCodingPost.Title)
	}
	if len(grokCodingPost.Related) != 1 {
		t.Fatalf("Grok 4.5 SpaceXAI Cursor benchmark harness article related count = %d, want 1", len(grokCodingPost.Related))
	}

	rubinUltraPost, ok := FindBySlug("nvidia-rubin-ultra-dual-die-redesign-reticle-limit-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Nvidia Rubin Ultra reticle limit article")
	}
	if rubinUltraPost.Title != "Nvidia's Roadmap Just Hit the Reticle Limit" {
		t.Fatalf("FindBySlug() returned %q for Nvidia Rubin Ultra reticle limit article", rubinUltraPost.Title)
	}
	if len(rubinUltraPost.Related) != 3 {
		t.Fatalf("Nvidia Rubin Ultra reticle limit article related count = %d, want 3", len(rubinUltraPost.Related))
	}

	gptLivePost, ok := FindBySlug("openai-gpt-live-full-duplex-voice-end-of-turn-taking-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI GPT-Live article")
	}
	if gptLivePost.Title != `The Machine Learned to Say "Mhmm"` {
		t.Fatalf("FindBySlug() returned %q for OpenAI GPT-Live article", gptLivePost.Title)
	}
	if len(gptLivePost.Related) != 2 {
		t.Fatalf("OpenAI GPT-Live article related count = %d, want 2", len(gptLivePost.Related))
	}

	chinaAnthropomorphicAIPost, ok := FindBySlug("china-anthropomorphic-ai-interaction-rules-companion-shutdown-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find China anthropomorphic AI interaction rules article")
	}
	if chinaAnthropomorphicAIPost.Title != "China Isn't Banning AI Agents. It's Banning the Ones That Pretend to Love You." {
		t.Fatalf("FindBySlug() returned %q for China anthropomorphic AI interaction rules article", chinaAnthropomorphicAIPost.Title)
	}
	if len(chinaAnthropomorphicAIPost.Related) != 2 {
		t.Fatalf("China anthropomorphic AI interaction rules article related count = %d, want 2", len(chinaAnthropomorphicAIPost.Related))
	}

	gptGeneralAvailabilityPost, ok := FindBySlug("openai-gpt-5-6-general-availability-government-gate-precedent-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI GPT-5.6 general availability article")
	}
	if gptGeneralAvailabilityPost.Title != "Six Weeks Ago, 20 Companies Could Use It. Now It's a Dollar a Million." {
		t.Fatalf("FindBySlug() returned %q for OpenAI GPT-5.6 general availability article", gptGeneralAvailabilityPost.Title)
	}
	if len(gptGeneralAvailabilityPost.Related) != 2 {
		t.Fatalf("OpenAI GPT-5.6 general availability article related count = %d, want 2", len(gptGeneralAvailabilityPost.Related))
	}

	claudeSciencePost, ok := FindBySlug("claude-science-agentic-research-workbench-reproducibility-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Claude Science article")
	}
	if claudeSciencePost.Title != "The Chatbot Grew a Lab Bench" {
		t.Fatalf("FindBySlug() returned %q for Claude Science article", claudeSciencePost.Title)
	}
	if len(claudeSciencePost.Related) != 2 {
		t.Fatalf("Claude Science article related count = %d, want 2", len(claudeSciencePost.Related))
	}

	aiLabInstrumentPost, ok := FindBySlug("ai-lab-instrument-superconductor-neutron-star-simulation-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI lab instrument physics article")
	}
	if aiLabInstrumentPost.Title != "AI Isn't Just Answering Physics Questions Anymore — It's Running the Experiments" {
		t.Fatalf("FindBySlug() returned %q for AI lab instrument physics article", aiLabInstrumentPost.Title)
	}
	if len(aiLabInstrumentPost.Related) != 1 {
		t.Fatalf("AI lab instrument physics article related count = %d, want 1", len(aiLabInstrumentPost.Related))
	}

	microsoftFrontierPost, ok := FindBySlug("microsoft-frontier-deployment-last-mile-enterprise-ai-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Microsoft Frontier deployment article")
	}
	if microsoftFrontierPost.Title != "The Model Was Never the Hard Part" {
		t.Fatalf("FindBySlug() returned %q for Microsoft Frontier deployment article", microsoftFrontierPost.Title)
	}
	if len(microsoftFrontierPost.Related) != 3 {
		t.Fatalf("Microsoft Frontier deployment article related count = %d, want 3", len(microsoftFrontierPost.Related))
	}

	longCatPost, ok := FindBySlug("china-domestic-chips-longcat-frontier-model-export-controls")
	if !ok {
		t.Fatal("FindBySlug() did not find China domestic chips LongCat article")
	}
	if longCatPost.Title != "China Just Trained a Frontier Model on 50,000 of Its Own Chips. The Export Controls Were Supposed to Make That Impossible." {
		t.Fatalf("FindBySlug() returned %q for China domestic chips LongCat article", longCatPost.Title)
	}
	if len(longCatPost.Related) != 1 {
		t.Fatalf("China domestic chips LongCat article related count = %d, want 1", len(longCatPost.Related))
	}
	if _, ok := FindBySlug("china-domestic-ai-chips-longcat-export-controls-2026"); ok {
		t.Fatal("FindBySlug() found retired China domestic AI chips LongCat slug")
	}

	agentIdentityPost, ok := FindBySlug("agent-identity-zero-trust-non-human-identity-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find agent identity zero trust article")
	}
	if agentIdentityPost.Title != "The Agents Are Talking. Nobody Checked Their IDs." {
		t.Fatalf("FindBySlug() returned %q for agent identity zero trust article", agentIdentityPost.Title)
	}
	if len(agentIdentityPost.Related) != 2 {
		t.Fatalf("agent identity zero trust article related count = %d, want 2", len(agentIdentityPost.Related))
	}

	agenticArbitragePost, ok := FindBySlug("agentic-arbitrage-saas-seat-licensing-234-billion-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find agentic arbitrage SaaS seat licensing article")
	}
	if agenticArbitragePost.Title != "Agents Don't Buy Seats: The $234 Billion Question Hanging Over Enterprise Software" {
		t.Fatalf("FindBySlug() returned %q for agentic arbitrage SaaS seat licensing article", agenticArbitragePost.Title)
	}
	if len(agenticArbitragePost.Related) != 3 {
		t.Fatalf("agentic arbitrage SaaS seat licensing article related count = %d, want 3", len(agenticArbitragePost.Related))
	}

	memoryCrunchPost, ok := FindBySlug("ai-memory-crunch-dram-hbm-shortage-or-strategy-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI memory crunch DRAM HBM article")
	}
	if memoryCrunchPost.Title != "The Memory Tax: Did the AI Boom Break the RAM Market, or Rig It?" {
		t.Fatalf("FindBySlug() returned %q for AI memory crunch DRAM HBM article", memoryCrunchPost.Title)
	}
	if len(memoryCrunchPost.Related) != 3 {
		t.Fatalf("AI memory crunch DRAM HBM article related count = %d, want 3", len(memoryCrunchPost.Related))
	}

	tabularFoundationModelsPost, ok := FindBySlug("tabular-foundation-models-ai-second-frontier-structured-data-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find tabular foundation models article")
	}
	if tabularFoundationModelsPost.Title != "AI's Quiet Second Frontier: Foundation Models Built for the Data That Actually Runs Your Business" {
		t.Fatalf("FindBySlug() returned %q for tabular foundation models article", tabularFoundationModelsPost.Title)
	}
	if len(tabularFoundationModelsPost.Related) != 2 {
		t.Fatalf("tabular foundation models article related count = %d, want 2", len(tabularFoundationModelsPost.Related))
	}

	coloradoAIActPost, ok := FindBySlug("colorado-ai-act-repealed-first-us-ai-law-deadline-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Colorado AI Act repeal article")
	}
	if coloradoAIActPost.Title != "The First Big American AI Law Was Supposed to Take Effect Yesterday. It No Longer Exists." {
		t.Fatalf("FindBySlug() returned %q for Colorado AI Act repeal article", coloradoAIActPost.Title)
	}
	if len(coloradoAIActPost.Related) != 3 {
		t.Fatalf("Colorado AI Act repeal article related count = %d, want 3", len(coloradoAIActPost.Related))
	}

	costReckoningPost, ok := FindBySlug("ai-cost-reckoning-tokenmaxxing-spend-caps-finops-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI cost reckoning tokenmaxxing article")
	}
	if costReckoningPost.Title != "The Year Companies Were Told to Use All the AI They Wanted. Then the Bill Came." {
		t.Fatalf("FindBySlug() returned %q for AI cost reckoning tokenmaxxing article", costReckoningPost.Title)
	}
	if len(costReckoningPost.Related) != 3 {
		t.Fatalf("AI cost reckoning tokenmaxxing article related count = %d, want 3", len(costReckoningPost.Related))
	}

	cosmosPost, ok := FindBySlug("nvidia-cosmos-3-open-physical-ai-world-model-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find NVIDIA Cosmos 3 open physical AI world model article")
	}
	if cosmosPost.Title != "Language's Frontier Is Locking Down. Robotics' Frontier Just Went Open." {
		t.Fatalf("FindBySlug() returned %q for NVIDIA Cosmos 3 open physical AI world model article", cosmosPost.Title)
	}
	if len(cosmosPost.Related) != 3 {
		t.Fatalf("NVIDIA Cosmos 3 open physical AI world model article related count = %d, want 3", len(cosmosPost.Related))
	}

	gptSolPost, ok := FindBySlug("openai-gpt-5-6-sol-government-gated-frontier-release-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI GPT-5.6 Sol government-gated release article")
	}
	if gptSolPost.Title != "OpenAI Shipped Its Most Powerful Model. Only 20 Companies — All Government-Approved — Can Use It." {
		t.Fatalf("FindBySlug() returned %q for OpenAI GPT-5.6 Sol government-gated release article", gptSolPost.Title)
	}
	if len(gptSolPost.Related) != 3 {
		t.Fatalf("OpenAI GPT-5.6 Sol government-gated release article related count = %d, want 3", len(gptSolPost.Related))
	}

	jalapenoPost, ok := FindBySlug("openai-broadcom-jalapeno-inference-chip-custom-silicon-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI Broadcom Jalapeno inference chip article")
	}
	if jalapenoPost.Title != "OpenAI Built Its Own Chip in Nine Months. The Real Target Isn't Nvidia — It's the Inference Bill." {
		t.Fatalf("FindBySlug() returned %q for OpenAI Broadcom Jalapeno inference chip article", jalapenoPost.Title)
	}
	if len(jalapenoPost.Related) != 3 {
		t.Fatalf("OpenAI Broadcom Jalapeno inference chip article related count = %d, want 3", len(jalapenoPost.Related))
	}

	samsungCodexPost, ok := FindBySlug("samsung-codex-non-developers-citizen-software-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Samsung Codex citizen software article")
	}
	if samsungCodexPost.Title != "Samsung Banned ChatGPT in 2023. Now It's Handing Every Employee a Coding Agent." {
		t.Fatalf("FindBySlug() returned %q for Samsung Codex citizen software article", samsungCodexPost.Title)
	}
	if len(samsungCodexPost.Related) != 2 {
		t.Fatalf("Samsung Codex citizen software article related count = %d, want 2", len(samsungCodexPost.Related))
	}

	modelFirehosePost, ok := FindBySlug("ai-model-release-firehose-cadence-eval-debt-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI model release firehose article")
	}
	if modelFirehosePost.Title != "A Frontier Model Every Two Weeks: The Real AI Story of 2026 Is the Pace, Not the Peak" {
		t.Fatalf("FindBySlug() returned %q for AI model release firehose article", modelFirehosePost.Title)
	}
	if len(modelFirehosePost.Related) != 2 {
		t.Fatalf("AI model release firehose article related count = %d, want 2", len(modelFirehosePost.Related))
	}

	magnetPost, ok := FindBySlug("ai-materials-discovery-rare-earth-magnet-roadmap-not-magnet-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI materials discovery rare-earth magnet article")
	}
	if magnetPost.Title != "AI Is Hunting a Magnet That Could Break China's Grip on Rare Earths — It Hasn't Caught One Yet" {
		t.Fatalf("FindBySlug() returned %q for AI materials discovery rare-earth magnet article", magnetPost.Title)
	}
	if len(magnetPost.Related) != 2 {
		t.Fatalf("AI materials discovery rare-earth magnet article related count = %d, want 2", len(magnetPost.Related))
	}

	agentGovernancePost, ok := FindBySlug("ai-agent-spending-governance-gap-control-plane-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI agent spending governance gap article")
	}
	if agentGovernancePost.Title != "Enterprises Will Spend $206 Billion on AI Agents This Year — They're Governing a Fraction of Them" {
		t.Fatalf("FindBySlug() returned %q for AI agent spending governance gap article", agentGovernancePost.Title)
	}
	if len(agentGovernancePost.Related) != 3 {
		t.Fatalf("AI agent spending governance gap article related count = %d, want 3", len(agentGovernancePost.Related))
	}

	nationalSecurityPost, ok := FindBySlug("us-ai-national-security-executive-order-anthropic-lawsuit-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find US AI national security executive order article")
	}
	if nationalSecurityPost.Title != "Washington Wrote the Rulebook for Frontier AI — And the First Lab It Touched Is Suing" {
		t.Fatalf("FindBySlug() returned %q for US AI national security executive order article", nationalSecurityPost.Title)
	}
	if len(nationalSecurityPost.Related) != 2 {
		t.Fatalf("US AI national security executive order article related count = %d, want 2", len(nationalSecurityPost.Related))
	}

	powerGridBottleneckPost, ok := FindBySlug("ai-power-grid-bottleneck-electricity-bills-nuclear-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI power grid bottleneck article")
	}
	if powerGridBottleneckPost.Title != "The AI Bottleneck Moved Off the Chip and Onto the Power Grid" {
		t.Fatalf("FindBySlug() returned %q for AI power grid bottleneck article", powerGridBottleneckPost.Title)
	}
	if len(powerGridBottleneckPost.Related) != 2 {
		t.Fatalf("AI power grid bottleneck article related count = %d, want 2", len(powerGridBottleneckPost.Related))
	}

	enterpriseAgentROIPost, ok := FindBySlug("enterprise-ai-roi-gap-pilots-production-ownership-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find enterprise AI ROI gap article")
	}
	if enterpriseAgentROIPost.Title != "Everyone Shipped the Agents. Now Comes the Hard Question — Did They Pay?" {
		t.Fatalf("FindBySlug() returned %q for enterprise AI ROI gap article", enterpriseAgentROIPost.Title)
	}
	if len(enterpriseAgentROIPost.Related) != 2 {
		t.Fatalf("enterprise AI ROI gap article related count = %d, want 2", len(enterpriseAgentROIPost.Related))
	}

	retrievalPost, ok := FindBySlug("retrieval-layer-small-embedding-models-rag-accuracy-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find retrieval layer small embedding models article")
	}
	if retrievalPost.Title != "The Smartest Model in Your Stack Might Be the Smallest" {
		t.Fatalf("FindBySlug() returned %q for retrieval layer small embedding models article", retrievalPost.Title)
	}
	if len(retrievalPost.Related) != 2 {
		t.Fatalf("retrieval layer small embedding models article related count = %d, want 2", len(retrievalPost.Related))
	}

	agenticVerificationPost, ok := FindBySlug("agentic-ai-verification-oracle-chip-design-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find agentic AI verification oracle article")
	}
	if agenticVerificationPost.Title != "The Real Test for AI Agents Isn't Autonomy — It's Whether They Can Check Their Own Work" {
		t.Fatalf("FindBySlug() returned %q for agentic AI verification oracle article", agenticVerificationPost.Title)
	}
	if len(agenticVerificationPost.Related) != 2 {
		t.Fatalf("agentic AI verification oracle article related count = %d, want 2", len(agenticVerificationPost.Related))
	}

	euAIActPost, ok := FindBySlug("eu-ai-act-deadline-us-state-preemption-divergence-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find EU AI Act and US state preemption article")
	}
	if euAIActPost.Title != "Two Roads, One Month: The EU Tightens Its AI Rulebook as Washington Moves to Tear Up the States'" {
		t.Fatalf("FindBySlug() returned %q for EU AI Act and US state preemption article", euAIActPost.Title)
	}
	if len(euAIActPost.Related) != 2 {
		t.Fatalf("EU AI Act and US state preemption article related count = %d, want 2", len(euAIActPost.Related))
	}

	siliconPhotonicsPost, ok := FindBySlug("ai-silicon-photonics-interconnect-light-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI silicon photonics interconnect article")
	}
	if siliconPhotonicsPost.Title != "The Wire Became the Bottleneck — So AI Is Rebuilding It Out of Light" {
		t.Fatalf("FindBySlug() returned %q for AI silicon photonics interconnect article", siliconPhotonicsPost.Title)
	}

	glmPost, ok := FindBySlug("glm-5-2-open-weights-frontier-coding-cost-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find GLM-5.2 open-weights coding article")
	}
	if glmPost.Title != "An Open-Weights Model Just Caught the Frontier on Coding — at One-Sixth the Price" {
		t.Fatalf("FindBySlug() returned %q for GLM-5.2 open-weights coding article", glmPost.Title)
	}

	powerMemoryPost, ok := FindBySlug("ai-real-bottleneck-power-memory-not-chips-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI power and memory bottleneck article")
	}
	if powerMemoryPost.Title != "The Chip Stopped Being the Bottleneck — Now It's Power and Memory" {
		t.Fatalf("FindBySlug() returned %q for AI power and memory bottleneck article", powerMemoryPost.Title)
	}

	worldModelsPost, ok := FindBySlug("world-models-predict-action-physical-ai-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find world models physical AI article")
	}
	if worldModelsPost.Title != "World Models Grew Up: AI Stopped Generating Scenes and Started Predicting Actions" {
		t.Fatalf("FindBySlug() returned %q for world models physical AI article", worldModelsPost.Title)
	}

	ukHardwareFirstCustomerPost, ok := FindBySlug("uk-ai-hardware-plan-first-customer-chips-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find UK AI hardware first customer article")
	}
	if ukHardwareFirstCustomerPost.Title != "Britain's £1.1 Billion Bet: Become the AI Chip Industry's First Customer" {
		t.Fatalf("FindBySlug() returned %q for UK AI hardware first customer article", ukHardwareFirstCustomerPost.Title)
	}

	medicalAIPost, ok := FindBySlug("medical-ai-specialist-moat-llm-benchmark-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find medical AI specialist moat article")
	}
	if medicalAIPost.Title != "Medical AI's Specialist Moat Just Cracked" {
		t.Fatalf("FindBySlug() returned %q for medical AI specialist moat article", medicalAIPost.Title)
	}

	openAIOnaPost, ok := FindBySlug("openai-ona-codex-enterprise-runtime-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI Ona Codex enterprise runtime post")
	}
	if openAIOnaPost.Title != "The Laptop Becomes a Handoff: OpenAI's Ona Deal Turns Codex Into an Enterprise Runtime" {
		t.Fatalf("FindBySlug() returned %q for OpenAI Ona Codex enterprise runtime post", openAIOnaPost.Title)
	}

	claudeTCSPost, ok := FindBySlug("claude-tcs-systems-integrator-regulated-ai-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Claude TCS systems integrator post")
	}
	if claudeTCSPost.Title != "Claude's Next Market Is the Systems Integrator" {
		t.Fatalf("FindBySlug() returned %q for Claude TCS systems integrator post", claudeTCSPost.Title)
	}

	chatGPTVisaPost, ok := FindBySlug("chatgpt-visa-agentic-commerce-payments-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find ChatGPT Visa agentic commerce payments post")
	}
	if chatGPTVisaPost.Title != "ChatGPT Can Shop. Visa Wants to Decide How AI Agents Pay" {
		t.Fatalf("FindBySlug() returned %q for ChatGPT Visa agentic commerce payments post", chatGPTVisaPost.Title)
	}

	healthcareAIPost, ok := FindBySlug("healthcare-ai-operating-office-cms-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find healthcare AI operating office post")
	}
	if healthcareAIPost.Title != "Healthcare AI Just Got an Operating Office" {
		t.Fatalf("FindBySlug() returned %q for healthcare AI operating office post", healthcareAIPost.Title)
	}

	aiSafetyPost, ok := FindBySlug("ai-safety-left-lab-courts-g7-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI safety left the lab post")
	}
	if aiSafetyPost.Title != "AI Safety Has Left the Lab" {
		t.Fatalf("FindBySlug() returned %q for AI safety left the lab post", aiSafetyPost.Title)
	}

	fableMythosPost, ok := FindBySlug("fable-5-mythos-5-export-control-shutdown-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Fable 5 Mythos 5 export control post")
	}
	if fableMythosPost.Title != "Fable 5 Was Built for Safer Access. Washington Shut It Down Anyway." {
		t.Fatalf("FindBySlug() returned %q for Fable 5 Mythos 5 export control post", fableMythosPost.Title)
	}

	agentRegistryPost, ok := FindBySlug("agent-registry-security-perimeter-agentic-ai-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find agent registry security perimeter post")
	}
	if agentRegistryPost.Title != "The Agent Registry Is Becoming the New Security Perimeter" {
		t.Fatalf("FindBySlug() returned %q for agent registry security perimeter post", agentRegistryPost.Title)
	}

	botsittingPost, ok := FindBySlug("botsitting-hidden-cost-ai-productivity-boom-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find botsitting productivity post")
	}
	if botsittingPost.Title != "Botsitting Is the Hidden Cost of the AI Productivity Boom" {
		t.Fatalf("FindBySlug() returned %q for botsitting productivity post", botsittingPost.Title)
	}

	openTextPost, ok := FindBySlug("opentext-ireland-sovereign-agentic-ai-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenText Ireland sovereign agentic AI post")
	}
	if openTextPost.Title != "OpenText's Ireland Bet Shows Enterprise Agents Need Borders" {
		t.Fatalf("FindBySlug() returned %q for OpenText Ireland sovereign agentic AI post", openTextPost.Title)
	}

	metaAIGlassesPost, ok := FindBySlug("meta-ai-glasses-blind-veterans-accessibility-wearables-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Meta AI glasses accessibility post")
	}
	if metaAIGlassesPost.Title != "Meta's AI Glasses Find the Use Case Wearables Needed" {
		t.Fatalf("FindBySlug() returned %q for Meta AI glasses accessibility post", metaAIGlassesPost.Title)
	}

	agentInfrastructurePost, ok := FindBySlug("agents-need-managers-enterprise-ai-infrastructure-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find enterprise agent infrastructure post")
	}
	if agentInfrastructurePost.Title != "Agents Need Managers Now: Enterprise AI Enters Its IAM and FinOps Era" {
		t.Fatalf("FindBySlug() returned %q for enterprise agent infrastructure post", agentInfrastructurePost.Title)
	}

	titoPost, ok := FindBySlug("tito-ai-fast-forwards-molecular-simulation-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find TITO molecular simulation post")
	}
	if titoPost.Title != "AI Is Learning to Fast-Forward Molecules" {
		t.Fatalf("FindBySlug() returned %q for TITO molecular simulation post", titoPost.Title)
	}

	cyeraTrustLayerPost, ok := FindBySlug("ai-agents-data-cyera-trust-layer-market-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Cyera trust layer market post")
	}
	if cyeraTrustLayerPost.Title != "AI Agents Need Data. Cyera's $600 Million Round Shows the Trust Layer Is Becoming a Market" {
		t.Fatalf("FindBySlug() returned %q for Cyera trust layer market post", cyeraTrustLayerPost.Title)
	}

	anthropicReviewPost, ok := FindBySlug("ai-review-machine-anthropic-veto-power-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Anthropic AI review machine post")
	}
	if anthropicReviewPost.Title != "Washington Is Building an AI Review Machine. Anthropic Wants a Veto Button" {
		t.Fatalf("FindBySlug() returned %q for Anthropic AI review machine post", anthropicReviewPost.Title)
	}

	aiStartupInfrastructurePost, ok := FindBySlug("ai-startups-infrastructure-not-chatbots-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI startup infrastructure post")
	}
	if aiStartupInfrastructurePost.Title != "The Next AI Startup Wave Is Infrastructure, Not Chatbots" {
		t.Fatalf("FindBySlug() returned %q for AI startup infrastructure post", aiStartupInfrastructurePost.Title)
	}

	hongKongSFCPost, ok := FindBySlug("hong-kong-sfc-ai-cyber-risk-financial-regulation-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Hong Kong SFC AI cyber risk post")
	}
	if hongKongSFCPost.Title != "Hong Kong Shows How AI Cyber Risk Becomes Financial Regulation" {
		t.Fatalf("FindBySlug() returned %q for Hong Kong SFC AI cyber risk post", hongKongSFCPost.Title)
	}

	atosPost, ok := FindBySlug("atos-agent-365-governance-fleet-management-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Atos agent governance post")
	}
	if atosPost.Title != "Atos Has 19,000 AI Agents. Now Comes the Hard Part." {
		t.Fatalf("FindBySlug() returned %q for Atos agent governance post", atosPost.Title)
	}

	verafinPost, ok := FindBySlug("ai-agents-fraud-aml-verafin-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Verafin fraud and AML agents post")
	}
	if verafinPost.Title != "The First Serious AI Agents May Work in Fraud, Not Chat" {
		t.Fatalf("FindBySlug() returned %q for Verafin fraud and AML agents post", verafinPost.Title)
	}

	cohereNorthMiniCodePost, ok := FindBySlug("cohere-north-mini-code-local-coding-agents-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Cohere North Mini Code post")
	}
	if cohereNorthMiniCodePost.Title != "Cohere's North Mini Code Shows the Next Coding Agent Race Is About Control" {
		t.Fatalf("FindBySlug() returned %q for Cohere North Mini Code post", cohereNorthMiniCodePost.Title)
	}

	chatGPTPickerPost, ok := FindBySlug("chatgpt-reasoning-effort-product-ux-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find ChatGPT reasoning effort picker post")
	}
	if chatGPTPickerPost.Title != "Reasoning Becomes a Button: ChatGPT's New Picker Turns Compute Into UX" {
		t.Fatalf("FindBySlug() returned %q for ChatGPT reasoning effort picker post", chatGPTPickerPost.Title)
	}

	claudeFablePost, ok := FindBySlug("claude-fable-5-safety-routed-agent-infrastructure-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Claude Fable 5 post")
	}
	if claudeFablePost.Title != "Claude Fable 5 Shows the Next AI Race Is About Autonomy and Control" {
		t.Fatalf("FindBySlug() returned %q for Claude Fable 5 post", claudeFablePost.Title)
	}

	aiAgentsDevOpsPost, ok := FindBySlug("ai-agents-devops-infrastructure-rebuild-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI agents DevOps infrastructure post")
	}
	if aiAgentsDevOpsPost.Title != "When AI Agents Join the Build Pipeline, DevOps Has to Rebuild" {
		t.Fatalf("FindBySlug() returned %q for AI agents DevOps infrastructure post", aiAgentsDevOpsPost.Title)
	}

	policyCalendarPost, ok := FindBySlug("ai-compliance-calendar-global-rulebook-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI compliance calendar post")
	}
	if policyCalendarPost.Title != "AI Compliance Has a Calendar Now: The Global Rulebook Moves From Debate to Deadlines" {
		t.Fatalf("FindBySlug() returned %q for AI compliance calendar post", policyCalendarPost.Title)
	}

	ukAIHardwarePlanPost, ok := FindBySlug("uk-ai-hardware-plan-compute-industrial-policy-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find UK AI hardware plan post")
	}
	if ukAIHardwarePlanPost.Title != "Britain's AI Hardware Bet: The Chip Plan That Turns Compute Into Industrial Policy" {
		t.Fatalf("FindBySlug() returned %q for UK AI hardware plan post", ukAIHardwarePlanPost.Title)
	}

	aiBenchmarksPost, ok := FindBySlug("ai-benchmarks-enter-agent-era-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI benchmark agent era post")
	}
	if aiBenchmarksPost.Title != "The Leaderboard Is No Longer the Product: AI Benchmarks Enter Their Agent Era" {
		t.Fatalf("FindBySlug() returned %q for AI benchmark agent era post", aiBenchmarksPost.Title)
	}

	aiScienceWorkflowPost, ok := FindBySlug("ai-science-workflow-era-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI science workflow post")
	}
	if aiScienceWorkflowPost.Title != "AI Science Enters the Workflow Era" {
		t.Fatalf("FindBySlug() returned %q for AI science workflow post", aiScienceWorkflowPost.Title)
	}

	aiHardwarePost, ok := FindBySlug("ai-hardware-race-moves-from-chips-to-systems-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI hardware systems post")
	}
	if aiHardwarePost.Title != "The AI Hardware Race Has Moved From Chips to Systems" {
		t.Fatalf("FindBySlug() returned %q for AI hardware systems post", aiHardwarePost.Title)
	}

	sapEnterprisePost, ok := FindBySlug("sap-erp-control-plane-autonomous-enterprise-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find SAP ERP control plane post")
	}
	if sapEnterprisePost.Title != "SAP Wants ERP to Become the Control Plane for Enterprise AI" {
		t.Fatalf("FindBySlug() returned %q for SAP ERP control plane post", sapEnterprisePost.Title)
	}

	quantumAdaptersPost, ok := FindBySlug("quantum-adapters-llm-compression-hardware-path-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find quantum adapters post")
	}
	if quantumAdaptersPost.Title != "Quantum Adapters Offer a Small but Real Hardware Path for LLM Efficiency" {
		t.Fatalf("FindBySlug() returned %q for quantum adapters post", quantumAdaptersPost.Title)
	}

	ibmGoogleCloudPost, ok := FindBySlug("ibm-google-cloud-gemini-enterprise-ai-modernization-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find IBM and Google Cloud enterprise AI post")
	}
	if ibmGoogleCloudPost.Title != "The AI Pilot Is Over: IBM and Google Cloud Turn Gemini Into a Modernization Program" {
		t.Fatalf("FindBySlug() returned %q for IBM and Google Cloud enterprise AI post", ibmGoogleCloudPost.Title)
	}

	chainOfCommandPost, ok := FindBySlug("frontier-ai-chain-of-command-nspm-11-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find frontier AI chain of command post")
	}
	if chainOfCommandPost.Title != "Frontier AI Enters the Chain of Command" {
		t.Fatalf("FindBySlug() returned %q for frontier AI chain of command post", chainOfCommandPost.Title)
	}

	memoryPlatformPost, ok := FindBySlug("chatgpt-memory-ai-platform-layer-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find ChatGPT memory platform post")
	}
	if memoryPlatformPost.Title != "ChatGPT Memory Becomes the Next AI Platform Layer" {
		t.Fatalf("FindBySlug() returned %q for ChatGPT memory platform post", memoryPlatformPost.Title)
	}

	intelCrescentIslandPost, ok := FindBySlug("intel-crescent-island-agentic-inference-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Intel Crescent Island post")
	}
	if intelCrescentIslandPost.Title != "Intel Skips the Training War: Why Crescent Island's 480GB Bet Is All About Agentic AI" {
		t.Fatalf("FindBySlug() returned %q for Intel Crescent Island post", intelCrescentIslandPost.Title)
	}

	intelRackscalePost, ok := FindBySlug("intel-rackscale-agentic-inference-cpu-comeback-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Intel rackscale post")
	}
	if intelRackscalePost.Title != "The CPU Returns to the AI Story: Intel's Rackscale Bet on Agentic Inference" {
		t.Fatalf("FindBySlug() returned %q for Intel rackscale post", intelRackscalePost.Title)
	}

	aiPolicyPost, ok := FindBySlug("ai-policy-rulebook-principles-to-plumbing-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI policy rulebook post")
	}
	if aiPolicyPost.Title != "The AI Rulebook Is Moving From Principles to Plumbing" {
		t.Fatalf("FindBySlug() returned %q for AI policy rulebook post", aiPolicyPost.Title)
	}

	federalOversightPost, ok := FindBySlug("federal-ai-oversight-frontier-labs-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find federal AI oversight post")
	}
	if federalOversightPost.Title != "The Labs Want a Federal Referee — Inside the Week AI's Frontier Asked Washington to Step In" {
		t.Fatalf("FindBySlug() returned %q for federal AI oversight post", federalOversightPost.Title)
	}

	enterpriseROIPost, ok := FindBySlug("enterprise-ai-roi-gap-95-17-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find enterprise AI ROI post")
	}
	if enterpriseROIPost.Title != "95% Say It Worked, 17% Say It Wowed: Enterprise AI's ROI Reckoning Arrives" {
		t.Fatalf("FindBySlug() returned %q for enterprise AI ROI post", enterpriseROIPost.Title)
	}

	copilotSeatsPost, ok := FindBySlug("copilot-300k-seats-india-it-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Copilot 300K seats post")
	}
	if copilotSeatsPost.Title != "300,000 Seats in Six Months — How India's IT Giants Dragged Copilot Out of Pilot Purgatory" {
		t.Fatalf("FindBySlug() returned %q for Copilot 300K seats post", copilotSeatsPost.Title)
	}

	powerGridPost, ok := FindBySlug("ai-power-grid-578-billion-gap-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI power grid post")
	}
	if powerGridPost.Title != "The $578 Billion Gap: AI's Real Bottleneck Isn't Chips, It's the Power Grid" {
		t.Fatalf("FindBySlug() returned %q for AI power grid post", powerGridPost.Title)
	}

	agenticCodingPost, ok := FindBySlug("agentic-coding-orchestration-battleground-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find agentic coding orchestration post")
	}
	if agenticCodingPost.Title != "The Models Tied, So the Fight Moved: How Orchestration Became the Real Agentic-Coding Battleground in 2026" {
		t.Fatalf("FindBySlug() returned %q for agentic coding orchestration post", agenticCodingPost.Title)
	}

	alibabaPost, ok := FindBySlug("alibaba-cloud-agentic-ai-offensive-qwen3-7-max")
	if time.Now().UTC().Before(time.Date(2026, time.May, 27, 0, 0, 0, 0, time.UTC)) {
		if ok {
			t.Fatal("FindBySlug() returned Alibaba Cloud offensive article before publication date")
		}
	} else {
		if !ok {
			t.Fatal("FindBySlug() did not find Alibaba Cloud offensive article")
		}
		if alibabaPost.Title != "Alibaba's AI Offensive: How Qwen3.7-Max and a New Skills Portal Challenge Western Cloud Giants" {
			t.Fatalf("FindBySlug() returned %q for Alibaba Cloud offensive article", alibabaPost.Title)
		}
	}

	consumerAIPost, ok := FindBySlug("consumer-ai-vs-hype-reality")
	if time.Now().UTC().Before(time.Date(2026, time.May, 27, 0, 0, 0, 0, time.UTC)) {
		if ok {
			t.Fatal("FindBySlug() returned consumer AI hype article before publication date")
		}
	} else {
		if !ok {
			t.Fatal("FindBySlug() did not find consumer AI hype article")
		}
		if consumerAIPost.Title != "Consumer AI vs. The Hype Machine: What's Real, What's Bullshit, and What Matters" {
			t.Fatalf("FindBySlug() returned %q for consumer AI hype article", consumerAIPost.Title)
		}
	}

	federalPolicyPost, ok := FindBySlug("federal-ai-executive-order-coordination-over-control-june-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find federal AI order post")
	}
	if federalPolicyPost.Title != "Washington Picks a Lane: Inside the Federal AI Order That Bets on Coordination Over Control" {
		t.Fatalf("FindBySlug() returned %q for federal AI order post", federalPolicyPost.Title)
	}

	googleSearchAgentPost, ok := FindBySlug("google-search-agent-workbench-gemini-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Google Search agent workbench post")
	}
	if googleSearchAgentPost.Title != "When Search Becomes a Workplace: Google's Agentic Gemini Strategy Comes Into Focus" {
		t.Fatalf("FindBySlug() returned %q for Google Search agent workbench post", googleSearchAgentPost.Title)
	}

	microsoftBuildMemoryPost, ok := FindBySlug("microsoft-build-2026-agent-memory-layer")
	if !ok {
		t.Fatal("FindBySlug() did not find Microsoft Build 2026 memory layer post")
	}
	if microsoftBuildMemoryPost.Title != "The Memory Layer Arrives: Microsoft's Build 2026 Shows What Enterprise Agents Need Next" {
		t.Fatalf("FindBySlug() returned %q for Microsoft Build 2026 memory layer post", microsoftBuildMemoryPost.Title)
	}

	rtxSparkPost, ok := FindBySlug("nvidia-rtx-spark-local-ai-supercomputer-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find NVIDIA RTX Spark article")
	}
	if rtxSparkPost.Title != "The Supercomputer Moves In: NVIDIA's RTX Spark and the Quiet Return of Local AI" {
		t.Fatalf("FindBySlug() returned %q for NVIDIA RTX Spark article", rtxSparkPost.Title)
	}

	safetyBreakthroughsPost, ok := FindBySlug("ai-safety-breakthroughs-responsible-development-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI safety breakthroughs post")
	}
	if safetyBreakthroughsPost.Title != "AI Safety Breakthroughs Signal a New Era of Responsible AI Development" {
		t.Fatalf("FindBySlug() returned %q for AI safety breakthroughs post", safetyBreakthroughsPost.Title)
	}

	edgeMovesToDevicePost, ok := FindBySlug("edge-ai-intelligence-moves-to-device-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find edge AI moves to device post")
	}
	if edgeMovesToDevicePost.Title != "Edge AI Revolution: Intelligence Moves to the Device" {
		t.Fatalf("FindBySlug() returned %q for edge AI moves to device post", edgeMovesToDevicePost.Title)
	}

	geminiSearchPost, ok := FindBySlug("google-gemini-3-5-flash-search-revolution-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Gemini search revolution post")
	}
	if geminiSearchPost.Title != "Google's Gemini 3.5 Flash Search Revolution: Conversational AI Takes Over" {
		t.Fatalf("FindBySlug() returned %q for Gemini search revolution post", geminiSearchPost.Title)
	}

	scientificRevolutionPost, ok := FindBySlug("ai-scientific-revolution-materials-climate")
	if !ok {
		t.Fatal("FindBySlug() did not find scientific revolution post")
	}
	if scientificRevolutionPost.Title != "AI Ignites a Scientific Revolution: From Materials to Climate Solutions" {
		t.Fatalf("FindBySlug() returned %q for scientific revolution post", scientificRevolutionPost.Title)
	}

	postBlackwellHardwarePost, ok := FindBySlug("post-blackwell-ai-hardware-competition-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find post-Blackwell hardware competition post")
	}
	if postBlackwellHardwarePost.Title != "Post-Blackwell AI Hardware Competition: Quantum, Photonic and Neuromorphic Bets Accelerate" {
		t.Fatalf("FindBySlug() returned %q for post-Blackwell hardware competition post", postBlackwellHardwarePost.Title)
	}

	productivityParadoxPost, ok := FindBySlug("ai-productivity-paradox-enterprise-governance")
	if !ok {
		t.Fatal("FindBySlug() did not find productivity paradox post")
	}
	if productivityParadoxPost.Title != "The AI Productivity Paradox: Governance Gaps in Enterprise Adoption" {
		t.Fatalf("FindBySlug() returned %q for productivity paradox post", productivityParadoxPost.Title)
	}

	agentRevolutionPost, ok := FindBySlug("ai-agents-production-revolution-may-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find agent revolution post")
	}
	if agentRevolutionPost.Title != "The Agent Revolution: From Chatbots to Autonomous Co-workers (May 2026)" {
		t.Fatalf("FindBySlug() returned %q for agent revolution post", agentRevolutionPost.Title)
	}

	regulatoryDividePost, ok := FindBySlug("ai-regulatory-divide-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find regulatory divide post")
	}
	if regulatoryDividePost.Title != "The Great AI Regulatory Divide: EU vs US vs China (May 2026)" {
		t.Fatalf("FindBySlug() returned %q for regulatory divide post", regulatoryDividePost.Title)
	}

	openAIGenuineDiscoveryPost, ok := FindBySlug("2026-05-24-openai-genuine-mathematical-discovery")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI genuine mathematical discovery post")
	}
	if openAIGenuineDiscoveryPost.Title != "OpenAI's AI Makes Genuine Mathematical Discovery" {
		t.Fatalf("FindBySlug() returned %q for OpenAI genuine mathematical discovery post", openAIGenuineDiscoveryPost.Title)
	}

	agenticEnterprisePost, ok := FindBySlug("2026-05-24-agentic-ai-enterprise-deployment")
	if !ok {
		t.Fatal("FindBySlug() did not find agentic AI enterprise deployment post")
	}
	if agenticEnterprisePost.Title != "Agentic AI Moves from Demos to Enterprise Deployment" {
		t.Fatalf("FindBySlug() returned %q for agentic AI enterprise deployment post", agenticEnterprisePost.Title)
	}

	openAIGeometryPost, ok := FindBySlug("2026-05-24-openai-discrete-geometry-breakthrough")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI geometry breakthrough post")
	}
	if openAIGeometryPost.Title != "AI's New Math Frontier: OpenAI's Geometry Breakthrough Signals Revolution in Discovery" {
		t.Fatalf("FindBySlug() returned %q for OpenAI geometry breakthrough post", openAIGeometryPost.Title)
	}

	computeArmsRacePost, ok := FindBySlug("2026-05-24-ai-compute-arms-race")
	if !ok {
		t.Fatal("FindBySlug() did not find AI compute arms race post")
	}
	if computeArmsRacePost.Title != "The $500 Billion AI Compute Arms Race: Power, Politics, and Planet at Stake" {
		t.Fatalf("FindBySlug() returned %q for AI compute arms race post", computeArmsRacePost.Title)
	}

	powerCrunchPost, ok := FindBySlug("2026-05-24-ai-power-crunch")
	if !ok {
		t.Fatal("FindBySlug() did not find AI power crunch post")
	}
	if powerCrunchPost.Title != "The AI Power Crunch: When Electricity Becomes the New Bottleneck" {
		t.Fatalf("FindBySlug() returned %q for AI power crunch post", powerCrunchPost.Title)
	}

	agentFailurePost, ok := FindBySlug("2026-05-24-agent-failure-rates")
	if !ok {
		t.Fatal("FindBySlug() did not find enterprise AI agent failure post")
	}
	if agentFailurePost.Title != "Why 89% of Enterprise AI Agent Pilots Are Failing" {
		t.Fatalf("FindBySlug() returned %q for enterprise AI agent failure post", agentFailurePost.Title)
	}

	aiAgentsProductionPost, ok := FindBySlug("from-prototypes-to-production-ai-agents-that-actually-work")
	if !ok {
		t.Fatal("FindBySlug() did not find AI agents production post")
	}
	if aiAgentsProductionPost.Title != "From Prototypes to Production: AI Agents That Actually Work" {
		t.Fatalf("FindBySlug() returned %q for AI agents production post", aiAgentsProductionPost.Title)
	}

	gemini3_5FlashPost, ok := FindBySlug("gemini-3-5-flash-agentic-speed")
	if !ok {
		t.Fatal("FindBySlug() did not find Gemini 3.5 Flash post")
	}
	if gemini3_5FlashPost.Title != "Google's Gemini 3.5 Flash: The Speed Demon Powering Tomorrow's AI Agents" {
		t.Fatalf("FindBySlug() returned %q for Gemini 3.5 Flash post", gemini3_5FlashPost.Title)
	}

	prototypeToProductionPost, ok := FindBySlug("from-prototypes-to-production-the-maturing-world-of-ai-agents-in-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find prototypes to production post")
	}
	if prototypeToProductionPost.Title != "From Prototypes to Production: The Maturing World of AI Agents in 2026" {
		t.Fatalf("FindBySlug() returned %q for prototypes to production post", prototypeToProductionPost.Title)
	}

	geminiSparkProactivePost, ok := FindBySlug("the-end-of-to-do-lists-geminis-proactive-ai")
	if !ok {
		t.Fatal("FindBySlug() did not find Gemini Spark proactive AI post")
	}
	if geminiSparkProactivePost.Title != "The End of To-Do Lists: Gemini's Proactive AI" {
		t.Fatalf("FindBySlug() returned %q for Gemini Spark proactive AI post", geminiSparkProactivePost.Title)
	}

	mangroveGSPost, ok := FindBySlug("ai-cancer-metastasis-prediction-mangrovegs-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find MangroveGS cancer metastasis post")
	}
	if mangroveGSPost.Title != "AI Breakthrough: MangroveGS Predicts Cancer Metastasis with 80% Accuracy" {
		t.Fatalf("FindBySlug() returned %q for MangroveGS cancer metastasis post", mangroveGSPost.Title)
	}

	openAIAWSPost, ok := FindBySlug("openai-aws-partnership-shift-cloud-ai-war-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI AWS partnership shift post")
	}
	if openAIAWSPost.Title != "Cloud AI War Escalates: OpenAI Ends Microsoft Exclusivity for AWS" {
		t.Fatalf("FindBySlug() returned %q for OpenAI AWS partnership shift post", openAIAWSPost.Title)
	}

	openAIMathGeometryPost, ok := FindBySlug("openai-ai-solves-80-year-math-problem")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI math geometry post")
	}
	if openAIMathGeometryPost.Title != "Mathematical Milestone: OpenAI's AI Autonomously Cracks 80-Year Geometry Problem" {
		t.Fatalf("FindBySlug() returned %q for OpenAI math geometry post", openAIMathGeometryPost.Title)
	}

	openAIMathematicalBreakthroughPost, ok := FindBySlug("openai-mathematical-breakthrough")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI mathematical breakthrough post")
	}
	if openAIMathematicalBreakthroughPost.Title != "AI Solves 80-Year-Old Math Problem: OpenAI's Autonomous Discovery Milestone" {
		t.Fatalf("FindBySlug() returned %q for OpenAI mathematical breakthrough post", openAIMathematicalBreakthroughPost.Title)
	}

	googleIOGeminiSearchPost, ok := FindBySlug("google-io-2026-gemini-search")
	if !ok {
		t.Fatal("FindBySlug() did not find Google I/O Gemini search post")
	}
	if googleIOGeminiSearchPost.Title != "Google I/O 2026: Gemini Becomes the Heart of Search and Personal AI" {
		t.Fatalf("FindBySlug() returned %q for Google I/O Gemini search post", googleIOGeminiSearchPost.Title)
	}

	researchFrontiersPost, ok := FindBySlug("ai-research-frontiers-may-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI research frontiers post")
	}
	if researchFrontiersPost.Title != "Beyond the Model Race: May 2026's Most Exciting AI Research Frontiers" {
		t.Fatalf("FindBySlug() returned %q for AI research frontiers post", researchFrontiersPost.Title)
	}

	regulationDivergencePost, ok := FindBySlug("eu-us-ai-regulation-divergence-may-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find EU/US regulatory divergence post")
	}
	if regulationDivergencePost.Title != "EU AI Act vs America's Regulatory Patchwork: Divergence That Could Split Global AI (May 2026)" {
		t.Fatalf("FindBySlug() returned %q for EU/US regulatory divergence post", regulationDivergencePost.Title)
	}

	powerWallPost, ok := FindBySlug("data-center-power-constraints-ai-may-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find data center power constraints post")
	}
	if powerWallPost.Title != "Data Centers Hit the Power Wall: Why Energy, Not Chips, Is Now AI's Biggest Constraint (May 2026)" {
		t.Fatalf("FindBySlug() returned %q for data center power constraints post", powerWallPost.Title)
	}

	blackwellReasoningPost, ok := FindBySlug("nvidia-blackwell-ultra-powering-the-next-wave-of-ai-reasoning-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find NVIDIA Blackwell Ultra reasoning post")
	}
	if blackwellReasoningPost.Title != "NVIDIA Blackwell Ultra: Powering the Next Wave of AI Reasoning in 2026" {
		t.Fatalf("FindBySlug() returned %q for NVIDIA Blackwell Ultra reasoning post", blackwellReasoningPost.Title)
	}

	edgeAIPost, ok := FindBySlug("from-pilots-to-production-the-maturing-edge-ai-revolution-in-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find edge AI production post")
	}
	if edgeAIPost.Title != "From Pilots to Production: The Maturing Edge AI Revolution in 2026" {
		t.Fatalf("FindBySlug() returned %q for edge AI production post", edgeAIPost.Title)
	}

	orbitalVisionPost, ok := FindBySlug("the-final-frontier-for-ai-spacexs-orbital-data-center-vision")
	if !ok {
		t.Fatal("FindBySlug() did not find SpaceX orbital data center vision post")
	}
	if orbitalVisionPost.Title != "The Final Frontier for AI: SpaceX's Orbital Data Center Vision" {
		t.Fatalf("FindBySlug() returned %q for SpaceX orbital data center vision post", orbitalVisionPost.Title)
	}

	edgeMainstreamPost, ok := FindBySlug("from-prototype-to-production-how-edge-ai-went-mainstream-in-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find edge AI mainstream post")
	}
	if edgeMainstreamPost.Title != "From Prototype to Production: How Edge AI Went Mainstream in 2026" {
		t.Fatalf("FindBySlug() returned %q for edge AI mainstream post", edgeMainstreamPost.Title)
	}

	spacexEyesTheStarsPost, ok := FindBySlug("spacex-eyes-the-stars-for-ai-could-orbital-data-centers-power-the-next-ai-boom")
	if !ok {
		t.Fatal("FindBySlug() did not find SpaceX Eyes the Stars post")
	}
	if spacexEyesTheStarsPost.Title != "SpaceX Eyes the Stars for AI: Could Orbital Data Centers Power the Next AI Boom?" {
		t.Fatalf("FindBySlug() returned %q for SpaceX Eyes the Stars post", spacexEyesTheStarsPost.Title)
	}

	orbitalInferencePost, ok := FindBySlug("spacexs-orbital-ai-data-centers-unlimited-solar-power-meets-global-ai-inference")
	if !ok {
		t.Fatal("FindBySlug() did not find SpaceX orbital AI data centers post")
	}
	if orbitalInferencePost.Title != "SpaceX's Orbital AI Data Centers: Unlimited Solar Power Meets Global AI Inference" {
		t.Fatalf("FindBySlug() returned %q for SpaceX orbital AI data centers post", orbitalInferencePost.Title)
	}

	orbitalDataCentersPost, ok := FindBySlug("orbital-ai-data-centers-spacexs-2t-vision-for-the-future-of-compute")
	if !ok {
		t.Fatal("FindBySlug() did not find orbital AI data centers post")
	}
	if orbitalDataCentersPost.Title != "Orbital AI Data Centers: SpaceX's $2T Vision for the Future of Compute" {
		t.Fatalf("FindBySlug() returned %q for orbital AI data centers post", orbitalDataCentersPost.Title)
	}

	multimodalBenchmarkPost, ok := FindBySlug("the-multimodal-benchmark-race-is-moving-beyond-recognition")
	if !ok {
		t.Fatal("FindBySlug() did not find multimodal benchmark post")
	}
	if multimodalBenchmarkPost.Title != "The Multimodal Benchmark Race Is Moving Beyond Recognition" {
		t.Fatalf("FindBySlug() returned %q for multimodal benchmark post", multimodalBenchmarkPost.Title)
	}

	aiRulebookPost, ok := FindBySlug("the-new-ai-rulebook-europe-tightens-washington-picks-a-national-standard")
	if !ok {
		t.Fatal("FindBySlug() did not find AI rulebook post")
	}
	if aiRulebookPost.Title != "The New AI Rulebook: Europe Tightens, Washington Picks A National Standard" {
		t.Fatalf("FindBySlug() returned %q for AI rulebook post", aiRulebookPost.Title)
	}

	blackwellUltraPost, ok := FindBySlug("nvidia-blackwell-ultra-ramps-up-powering-the-next-wave-of-ai-factories")
	if !ok {
		t.Fatal("FindBySlug() did not find NVIDIA Blackwell Ultra post")
	}
	if blackwellUltraPost.Title != "NVIDIA Blackwell Ultra Ramps Up: Powering the Next Wave of AI Factories" {
		t.Fatalf("FindBySlug() returned %q for NVIDIA Blackwell Ultra post", blackwellUltraPost.Title)
	}

	googleIOMay21Post, ok := FindBySlug("post-google-io-2026-geminis-new-agentic-capabilities-signal-a-shift-in-enterprise-ai")
	if !ok {
		t.Fatal("FindBySlug() did not find Google I/O May 21 post")
	}
	if googleIOMay21Post.Title != "Post-Google I/O 2026: Gemini's New Agentic Capabilities Signal a Shift in Enterprise AI" {
		t.Fatalf("FindBySlug() returned %q for Google I/O May 21 post", googleIOMay21Post.Title)
	}

	enterpriseAgentsProductionPost, ok := FindBySlug("beyond-the-pilot-graveyard-what-actually-works-for-enterprise-ai-agents-in-production")
	if !ok {
		t.Fatal("FindBySlug() did not find enterprise agents production post")
	}
	if enterpriseAgentsProductionPost.Title != "Beyond the Pilot Graveyard: What Actually Works for Enterprise AI Agents in Production" {
		t.Fatalf("FindBySlug() returned %q for enterprise agents production post", enterpriseAgentsProductionPost.Title)
	}

	efficientPost, ok := FindBySlug("efficient-ai-models-balancing-performance-and-sustainability-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find efficient AI models post")
	}
	if efficientPost.Title != "The Rise of Efficient AI Models: Balancing Performance and Sustainability in 2026" {
		t.Fatalf("FindBySlug() returned %q for efficient AI models post", efficientPost.Title)
	}

	toolSwitchingPost, ok := FindBySlug("seamless-multimodal-agents-tool-switching-tax-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find seamless multimodal agents post")
	}
	if toolSwitchingPost.Title != "Towards Seamless Multimodal Agents: Conquering the Tool-Switching Tax" {
		t.Fatalf("FindBySlug() returned %q for seamless multimodal agents post", toolSwitchingPost.Title)
	}

	fdaPost, ok := FindBySlug("fda-first-ai-warning-letter-ai-compliance-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find FDA AI warning letter post")
	}
	if fdaPost.Title != "FDA's First AI Warning Letter: Why 'The AI Didn't Tell Us' Is No Defense" {
		t.Fatalf("FindBySlug() returned %q for FDA AI warning letter post", fdaPost.Title)
	}

	cloudflarePost, ok := FindBySlug("cloudflares-global-llm-inference-infrastructure-agents-week-2026-deep-dive")
	if !ok {
		t.Fatal("FindBySlug() did not find Cloudflare inference infrastructure post")
	}
	if cloudflarePost.Title != "Cloudflare's Global LLM Inference Infrastructure: Agents Week 2026 Deep Dive" {
		t.Fatalf("FindBySlug() returned %q for Cloudflare inference infrastructure post", cloudflarePost.Title)
	}

	grokSprintPost, ok := FindBySlug("xai-grok-4-sprint-may-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find xAI Grok 4 sprint post")
	}
	if grokSprintPost.Title != "xAI's Grok 4 Sprint: Three Releases in Six Weeks Chasing GPT-5.5" {
		t.Fatalf("FindBySlug() returned %q for xAI Grok 4 sprint post", grokSprintPost.Title)
	}

	enterpriseAgentsPost, ok := FindBySlug("enterprise-ai-agent-failure-86-percent-governance-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find enterprise AI agent failure post")
	}
	if enterpriseAgentsPost.Title != "The 86% Enterprise AI Agent Failure Rate: Governance Crisis Explained" {
		t.Fatalf("FindBySlug() returned %q for enterprise AI agent failure post", enterpriseAgentsPost.Title)
	}

	reasoningPost, ok := FindBySlug("maturing-reasoning-models-adaptive-thinking-takes-center-stage")
	if !ok {
		t.Fatal("FindBySlug() did not find maturing reasoning models post")
	}
	if reasoningPost.Title != "Maturing Reasoning Models: Adaptive Thinking Takes Center Stage" {
		t.Fatalf("FindBySlug() returned %q for maturing reasoning models post", reasoningPost.Title)
	}

	geminiPost, ok := FindBySlug("gemini-3-1-ultra-native-multimodal-may-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Gemini 3.1 Ultra post")
	}
	if geminiPost.Title != "Gemini 3.1 Ultra: Why Google's Native Multimodal Architecture Is The Real Story" {
		t.Fatalf("FindBySlug() returned %q for Gemini 3.1 Ultra post", geminiPost.Title)
	}

	multiTokenPredictionPost, ok := FindBySlug("google-multi-token-prediction-drafters-3x-inference-revolution")
	if !ok {
		t.Fatal("FindBySlug() did not find Google multi-token prediction post")
	}
	if multiTokenPredictionPost.Title != "Google's Multi-Token Prediction Drafters: The 3x Inference Revolution That Changes Everything" {
		t.Fatalf("FindBySlug() returned %q for Google multi-token prediction post", multiTokenPredictionPost.Title)
	}

	costCollapsePost, ok := FindBySlug("ai-inference-cost-collapse-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find AI inference cost collapse post")
	}
	if costCollapsePost.Title != "From $30 to $0.40 Per Million Tokens: The AI Inference Cost Collapse That Redefines Enterprise AI" {
		t.Fatalf("FindBySlug() returned %q for AI inference cost collapse post", costCollapsePost.Title)
	}

	qwenPost, ok := FindBySlug("qwen-overtakes-llama-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find Qwen overtakes Llama post")
	}
	if qwenPost.Title != "Qwen Surpasses Llama: China's Open-Source AI Dominance and What It Means for Global Developers" {
		t.Fatalf("FindBySlug() returned %q for Qwen overtakes Llama post", qwenPost.Title)
	}

	mythosStandoffPost, ok := FindBySlug("mythos-national-security-standoff-2026-05-14")
	if !ok {
		t.Fatal("FindBySlug() did not find Mythos national security standoff post")
	}
	if mythosStandoffPost.Title != "Mythos National Security Standoff: The AI Model America Can't Agree On" {
		t.Fatalf("FindBySlug() returned %q for Mythos national security standoff post", mythosStandoffPost.Title)
	}

	caisiOversightPost, ok := FindBySlug("caisi-pre-release-ai-oversight-2026-05-14")
	if !ok {
		t.Fatal("FindBySlug() did not find CAISI pre-release oversight post")
	}
	if caisiOversightPost.Title != "CAISI Framework: US Government's Quiet Pivot to Pre-Release AI Oversight" {
		t.Fatalf("FindBySlug() returned %q for CAISI pre-release oversight post", caisiOversightPost.Title)
	}

	modelRushLatest, ok := FindBySlug("the-may-2026-model-rush-gpt-5-5-instant-subqs-long-context-and-grok-4-3")
	if !ok {
		t.Fatal("FindBySlug() did not find latest May model rush post")
	}
	if modelRushLatest.Title != "The May 2026 Model Rush: GPT-5.5 Instant, SubQ's Long Context, and Grok 4.3" {
		t.Fatalf("FindBySlug() returned %q for latest May model rush post", modelRushLatest.Title)
	}

	agenticPost, ok := FindBySlug("agentic-ai-trends-marketing-scale-enterprise-adoption-and-the-cost-paradox")
	if !ok {
		t.Fatal("FindBySlug() did not find agentic AI trends post")
	}
	if agenticPost.Title != "Agentic AI Trends: Marketing Scale, Enterprise Adoption, and the Cost Paradox" {
		t.Fatalf("FindBySlug() returned %q for agentic AI trends post", agenticPost.Title)
	}

	cyberPost, ok := FindBySlug("frontier-ai-as-cyber-weapons-gpt-5-5-tops-aisi-benchmarks-raising-urgent-safety-alarms")
	if !ok {
		t.Fatal("FindBySlug() did not find frontier cyber weapons post")
	}
	if cyberPost.Title != "Frontier AI as Cyber Weapons: GPT-5.5 Tops AISI Benchmarks, Raising Urgent Safety Alarms" {
		t.Fatalf("FindBySlug() returned %q for frontier cyber weapons post", cyberPost.Title)
	}

	modelRushPost, ok := FindBySlug("may-2026-ai-model-rush-12m-contexts-flash-speed-and-specialized-agents")
	if !ok {
		t.Fatal("FindBySlug() did not find May 2026 model rush post")
	}
	if modelRushPost.Title != "May 2026 AI Model Rush: 12M Contexts, Flash Speed, and Specialized Agents" {
		t.Fatalf("FindBySlug() returned %q for May 2026 model rush post", modelRushPost.Title)
	}

	ioPost, ok := FindBySlug("google-io-2026-preview-agentic-ai-gemma-4-and-the-cosmo-ghost-layer")
	if !ok {
		t.Fatal("FindBySlug() did not find Google I/O preview post")
	}
	if ioPost.Title != "Google I/O 2026 Preview: Agentic AI, Gemma 4, and COSMO's Ghost Layer" {
		t.Fatalf("FindBySlug() returned %q for Google I/O preview post", ioPost.Title)
	}

	ioKeynotePost, ok := FindBySlug("google-io-2026-ai-innovations-gemini-updates-and-android-xr-on-the-horizon")
	if !ok {
		t.Fatal("FindBySlug() did not find Google I/O 2026 keynote post")
	}
	if ioKeynotePost.Title != "Google I/O 2026: AI Innovations, Gemini Updates, and Android XR on the Horizon" {
		t.Fatalf("FindBySlug() returned %q for Google I/O 2026 keynote post", ioKeynotePost.Title)
	}

	ioTeaserPost, ok := FindBySlug("google-io-2026-ai-takes-center-stage-gemini-agentic-tools-android-xr-teasers")
	if !ok {
		t.Fatal("FindBySlug() did not find Google I/O 2026 teaser post")
	}
	if ioTeaserPost.Title != "Google I/O 2026: AI Innovations Take Center Stage with Gemini and Android XR Teasers" {
		t.Fatalf("FindBySlug() returned %q for Google I/O 2026 teaser post", ioTeaserPost.Title)
	}

	androidPost, ok := FindBySlug("googles-android-show-2026-android-17-gemini-4-and-the-next-wave-of-mobile-ai")
	if !ok {
		t.Fatal("FindBySlug() did not find Android Show 2026 post")
	}
	if androidPost.Title != "Google's Android Show 2026: Android 17, Gemini 4.0, and the Next Wave of Mobile AI" {
		t.Fatalf("FindBySlug() returned %q for Android Show 2026 post", androidPost.Title)
	}

	latestPost, ok := FindBySlug("us-governments-ai-policy-u-turn-caisi-framework-and-mythos-catalyst")
	if !ok {
		t.Fatal("FindBySlug() did not find CAISI policy u-turn post")
	}
	if latestPost.Title != "US Government's AI Policy U-Turn: The CAISI Framework and the 'Mythos' Catalyst" {
		t.Fatalf("FindBySlug() returned %q for CAISI policy u-turn post", latestPost.Title)
	}

	frontierPost, ok := FindBySlug("the-frontier-firm-is-here-microsoft-says-ai-has-moved-from-tool-to-operating-model")
	if !ok {
		t.Fatal("FindBySlug() did not find frontier firm post")
	}
	if frontierPost.Title != "The Frontier Firm Is Here: Microsoft Says AI Has Moved From Tool to Operating Model" {
		t.Fatalf("FindBySlug() returned %q for frontier firm post", frontierPost.Title)
	}

	securityPost, ok := FindBySlug("the-government-that-fears-its-own-weapon-how-mythos-became-americas-most-dangerous-ai-secret")
	if !ok {
		t.Fatal("FindBySlug() did not find Mythos security post")
	}
	if securityPost.Title != "The Government That Fears Its Own Weapon: How Mythos Became America's Most Dangerous AI Secret" {
		t.Fatalf("FindBySlug() returned %q for Mythos security post", securityPost.Title)
	}

	aiHackerPost, ok := FindBySlug("the-ai-hacker-how-claude-mythos-is-changing-cybersecurity-forever")
	if !ok {
		t.Fatal("FindBySlug() did not find AI hacker post")
	}
	if aiHackerPost.Title != "The AI Hacker: How Claude Mythos Is Changing Cybersecurity Forever" {
		t.Fatalf("FindBySlug() returned %q for AI hacker post", aiHackerPost.Title)
	}

	memoryPost, ok := FindBySlug("samsungs-trillion-dollar-moment-and-the-memory-bottleneck-that-will-define-ais-next-year")
	if !ok {
		t.Fatal("FindBySlug() did not find Samsung memory post")
	}
	if memoryPost.Title != "Samsung's Trillion-Dollar Moment and the Memory Bottleneck That Will Define AI's Next Year" {
		t.Fatalf("FindBySlug() returned %q for Samsung memory post", memoryPost.Title)
	}

	sciencePost, ok := FindBySlug("the-lab-without-scientists-when-ai-became-its-own-researcher")
	if !ok {
		t.Fatal("FindBySlug() did not find autonomous science post")
	}
	if sciencePost.Title != "The Lab Without Scientists: When AI Became Its Own Researcher" {
		t.Fatalf("FindBySlug() returned %q for autonomous science post", sciencePost.Title)
	}

	hardwarePost, ok := FindBySlug("the-chip-that-stays-home-inside-chinas-race-to-build-robotics-ai-hardware")
	if !ok {
		t.Fatal("FindBySlug() did not find China hardware post")
	}
	if hardwarePost.Title != "The Chip That Stays Home: Inside China's Race to Build Robotics AI Hardware" {
		t.Fatalf("FindBySlug() returned %q for China hardware post", hardwarePost.Title)
	}

	platformPost, ok := FindBySlug("apples-multi-ai-gambit-what-ios-27-reveals-about-the-platform-wars")
	if !ok {
		t.Fatal("FindBySlug() did not find Apple multi-AI post")
	}
	if platformPost.Title != "Apple's Multi-AI Gambit: What iOS 27 Reveals About the Platform Wars" {
		t.Fatalf("FindBySlug() returned %q for Apple multi-AI post", platformPost.Title)
	}

	specializedAgentsPost, ok := FindBySlug("rise-of-specialized-ai-agents-in-enterprise-workflows-2026-trends")
	if !ok {
		t.Fatal("FindBySlug() did not find specialized AI agents post")
	}
	if specializedAgentsPost.Title != "The Rise of Specialized AI Agents in Enterprise Workflows: 2026 Trends" {
		t.Fatalf("FindBySlug() returned %q for specialized AI agents post", specializedAgentsPost.Title)
	}

	agenticIndustryPost, ok := FindBySlug("rise-of-agentic-ai-autonomous-agents-reshaping-industries-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find agentic AI industries post")
	}
	if agenticIndustryPost.Title != "The Rise of Agentic AI: Autonomous Agents Reshaping Industries in 2026" {
		t.Fatalf("FindBySlug() returned %q for agentic AI industries post", agenticIndustryPost.Title)
	}

	openaiPost, ok := FindBySlug("openai-strategic-expansion-voice-tech-finance-tools-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find OpenAI strategic expansion post")
	}
	if openaiPost.Title != "OpenAI's Strategic Expansion: Acquiring Voice Tech and Launching Finance Tools" {
		t.Fatalf("FindBySlug() returned %q for OpenAI strategic expansion post", openaiPost.Title)
	}

	orbitalPost, ok := FindBySlug("orbital-data-centers-environmental-cost-ai-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find orbital data centers post")
	}
	if orbitalPost.Title != "The Next Frontier: Orbital Data Centers and the Environmental Cost of AI" {
		t.Fatalf("FindBySlug() returned %q for orbital data centers post", orbitalPost.Title)
	}

	post, ok := FindBySlug("sprint-is-real-inside-xai-grok-4-race-to-the-top")
	if !ok {
		t.Fatal("FindBySlug() did not find Grok sprint post")
	}
	if post.Title != "The Sprint Is Real: Inside xAI's Grok 4 Race to the Top" {
		t.Fatalf("FindBySlug() returned %q for Grok sprint post", post.Title)
	}

	policyPost, ok := FindBySlug("caisi-reversal-what-washingtons-sudden-policy-pivot-means-for-ai-development")
	if !ok {
		t.Fatal("FindBySlug() did not find CAISI reversal post")
	}
	if policyPost.Title != "The CAISI Reversal: What Washington's Sudden Policy Pivot Means for AI Development" {
		t.Fatalf("FindBySlug() returned %q for CAISI reversal post", policyPost.Title)
	}

	engineeringPost, ok := FindBySlug("googles-75-percent-stat-wake-up-call-software-engineers-needed")
	if !ok {
		t.Fatal("FindBySlug() did not find expected post")
	}

	if engineeringPost.Title != "Google's 75% Stat is the Wake-Up Call Software Engineers Needed" {
		t.Fatalf("FindBySlug() returned %q", engineeringPost.Title)
	}

	governancePost, ok := FindBySlug("broken-promise-worth-134-billion-openai-trial-ai-governance-under-oath")
	if !ok {
		t.Fatal("FindBySlug() did not find governance post")
	}
	if governancePost.Title != "A Broken Promise Worth $134 Billion: The OpenAI Trial Putting AI Governance Under Oath" {
		t.Fatalf("FindBySlug() returned %q for governance post", governancePost.Title)
	}

	openSourcePost, ok := FindBySlug("the-new-open-source-king-how-qwen-quietly-dethroned-llama")
	if !ok {
		t.Fatal("FindBySlug() did not find open source post")
	}
	if openSourcePost.Title != "The New Open-Source King: How Qwen Quietly Dethroned Llama" {
		t.Fatalf("FindBySlug() returned %q for open source post", openSourcePost.Title)
	}

	modelExplosionPost, ok := FindBySlug("may-2026s-ai-model-explosion-open-weight-models-reshape-the-landscape")
	if !ok {
		t.Fatal("FindBySlug() did not find open-weight model explosion post")
	}
	if modelExplosionPost.Title != "May 2026's AI Model Explosion: Open-Weight Models Reshape the Landscape" {
		t.Fatalf("FindBySlug() returned %q for open-weight model explosion post", modelExplosionPost.Title)
	}

	scienceDiscoveryPost, ok := FindBySlug("ai-accelerates-scientific-discovery-breakthroughs-in-medicine-and-research-may-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find scientific discovery post")
	}
	if scienceDiscoveryPost.Title != "AI Accelerates Scientific Discovery: Breakthroughs in Medicine and Research May 2026" {
		t.Fatalf("FindBySlug() returned %q for scientific discovery post", scienceDiscoveryPost.Title)
	}

	publicationDate := time.Date(2026, time.May, 27, 0, 0, 0, 0, time.UTC)
	earlyDiseasePost, ok := FindBySlug("ai-early-disease-detection-breakthroughs")
	if time.Now().UTC().Before(publicationDate) {
		if ok {
			t.Fatal("FindBySlug() returned unpublished early disease detection post before publication date")
		}
	} else {
		if !ok {
			t.Fatal("FindBySlug() did not find early disease detection post on or after publication date")
		}
		if earlyDiseasePost.Title != "AI's Early Warning System: Detecting Diseases Years Before Symptoms" {
			t.Fatalf("FindBySlug() returned %q for early disease detection post", earlyDiseasePost.Title)
		}
	}

	governanceGapPost, ok := FindBySlug("the-agentic-ai-revolution-governance-gap")
	if time.Now().UTC().Before(publicationDate) {
		if ok {
			t.Fatal("FindBySlug() returned unpublished governance gap post before publication date")
		}
	} else {
		if !ok {
			t.Fatal("FindBySlug() did not find governance gap post on or after publication date")
		}
		if governanceGapPost.Title != "The Agentic AI Revolution: Adoption Surges But Governance Lags Dangerously Behind" {
			t.Fatalf("FindBySlug() returned %q for governance gap post", governanceGapPost.Title)
		}
	}

	if _, ok := FindBySlug("missing-post"); ok {
		t.Fatal("FindBySlug() reported a match for a missing slug")
	}

	ultrafastPost, ok := FindBySlug("openai-ultrafast-gpt-5-6-sol-cerebras-2026")
	if !ok {
		t.Fatal("FindBySlug() did not find the August 15 Ultrafast post")
	}
	if ultrafastPost.Tag != "Infrastructure" || ultrafastPost.Date != "August 15, 2026" {
		t.Fatalf("Ultrafast post metadata = (%q, %q), want (Infrastructure, August 15, 2026)", ultrafastPost.Tag, ultrafastPost.Date)
	}
}

func TestPostsReturnsDeepCopy(t *testing.T) {
	got := Posts()
	got[0].Title = "mutated"
	got[0].Sections[0].Paragraphs[0] = "mutated"

	refetched := Posts()
	if refetched[0].Title == "mutated" {
		t.Fatal("Posts() exposed mutable post data")
	}
	if refetched[0].Sections[0].Paragraphs[0] == "mutated" {
		t.Fatal("Posts() exposed mutable section paragraph data")
	}

	post, ok := FindBySlug(refetched[0].Slug)
	if !ok {
		t.Fatal("FindBySlug() did not return the refetched post")
	}
	post.Sections[0].Paragraphs[0] = "mutated again"

	refetchedPost, ok := FindBySlug(refetched[0].Slug)
	if !ok {
		t.Fatal("FindBySlug() did not return the post on second lookup")
	}
	if refetchedPost.Sections[0].Paragraphs[0] == "mutated again" {
		t.Fatal("FindBySlug() exposed mutable section paragraph data")
	}
}

func TestSeptemberHuggingFaceArticlesMetadataAndPublication(t *testing.T) {
	tests := []struct {
		slug    string
		date    string
		tag     string
		related []string
		on      time.Time
	}{
		{
			slug:    "openai-exploitgym-agent-society-metr-investigation-2026",
			date:    "September 2, 2026",
			tag:     "AI Safety",
			related: []string{"openai-exploitgym-cisa-kev-linux-kernel-cve-2026-federal-patch-deadline", "openai-gpt56-sol-huggingface-breach-glm-forensics-2026", "openai-anthropic-google-meta-1178-workers-pacing-mechanism-letter-2026"},
			on:      time.Date(2026, time.September, 2, 0, 0, 0, 0, time.UTC),
		},
		{
			slug:    "nvidia-hugging-face-acquisition-12-billion-open-source-2026",
			date:    "September 3, 2026",
			tag:     "Industry",
			related: []string{"nvidia-poolside-6-billion-model-factory-license-2026", "openai-gpt56-sol-huggingface-breach-glm-forensics-2026"},
			on:      time.Date(2026, time.September, 3, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.slug, func(t *testing.T) {
			var post Post
			for _, candidate := range posts {
				if candidate.Slug == tt.slug {
					post = candidate
					break
				}
			}
			if post.Slug == "" {
				t.Fatal("article is missing")
			}
			if post.Date != tt.date || post.Tag != tt.tag {
				t.Fatalf("metadata = (%q, %q), want (%q, %q)", post.Date, post.Tag, tt.date, tt.tag)
			}
			if len(post.Related) != len(tt.related) {
				t.Fatalf("related links = %d, want %d", len(post.Related), len(tt.related))
			}
			for i, want := range tt.related {
				if post.Related[i].Slug != want {
					t.Errorf("related link %d = %q, want %q", i, post.Related[i].Slug, want)
				}
			}
			if post.Sections[len(post.Sections)-1].Heading != "Sources" {
				t.Fatalf("final section = %q, want Sources", post.Sections[len(post.Sections)-1].Heading)
			}
			if !containsSlug(publishedPosts(tt.on), tt.slug) {
				t.Fatal("article is absent on its publication date")
			}
			if containsSlug(publishedPosts(tt.on.AddDate(0, 0, -1)), tt.slug) {
				t.Fatal("article is present before its publication date")
			}
		})
	}
}
