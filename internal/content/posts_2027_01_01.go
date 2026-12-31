package content

const kimiFlashCacheSlug = "kimi-k3-2-flash-api-prompt-cache-pricing"

func init() {
	posts = append([]Post{{
		Title:   "Kimi K3.2 Flash reaches the API. When does the longer cache pay off?",
		Slug:    kimiFlashCacheSlug,
		Date:    "January 1, 2027",
		Tag:     "Models",
		Summary: "Moonshot’s pay-as-you-go API charges $0.006 per million cached input tokens. How often a prompt repeats determines whether a one-hour cache saves money.",
		Sections: []Section{
			{Paragraphs: []string{
				`Moonshot AI has added Kimi K3.2 Flash to its pay-as-you-go API after putting the model in its apps and coding tools in December. The API accepts images and video and lists a context window of 1,048,576 tokens. Its pricing gives developers a concrete way to test a common workload: asking a series of questions against the same large set of documents.`,
				`Moonshot charges $0.30 per million uncached input tokens and $1.20 per million output tokens. If a request begins with the same token sequence as a previous one, the API can reuse the cached portion and charge $0.006 per million tokens for it. Writing that prefix costs $0.30 per million for the default five-minute cache or $0.60 for the one-hour option. A hit renews the entry for the same duration. Put the shared material at the start of the request and the changing question at the end so it can reuse as much of the prefix as possible.`,
				`Suppose three requests arrive 20 minutes apart and each starts with the same 100,000 cache-eligible tokens. The five-minute entry expires between requests, so three writes cost $0.09. With the one-hour option, one write and two hits cost $0.0612. If there are only two requests, the five-minute option costs $0.06 for that prefix and the one-hour option costs $0.0606. Those figures cover the shared prefix only. Fresh input, generated output and any taxes add to the bill.`,
				`For document extraction, the next test is how much it costs to get a usable answer. Run both settings on the same documents with known answers. Keep the model’s reasoning effort fixed, since Flash defaults to its highest setting. Check which fields came back correctly and divide spending on all attempts, including retries, by the number of documents that met the accuracy threshold. That number shows whether the cache is cutting the cost of work your pipeline can actually use.`,
			}},
			{Heading: "Sources", Sources: []Source{
				{Label: "December platform changelog", URL: "https://platform.kimi.com/docs/changelog"},
				{Label: "API model list", URL: "https://platform.kimi.ai/docs/models"},
				{Label: "API pricing", URL: "https://platform.kimi.ai/docs/pricing/chat"},
				{Label: "Cache billing and matching", URL: "https://platform.kimi.ai/docs/guide/context-caching"},
				{Label: "API pricing", URL: "https://platform.kimi.ai/docs/pricing/chat"},
				{Label: "Cache renewal rules", URL: "https://platform.kimi.ai/docs/guide/context-caching"},
				{Label: "Flash API guide", URL: "https://platform.kimi.ai/docs/guide/kimi-k3-2-flash-quickstart"},
			}},
		},
	}}, posts...)
}
