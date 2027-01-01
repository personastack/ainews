package content

const tencentHy41FlashSlug = "tencent-hy4-1-flash-desktop-agent-cost"

func init() {
	posts = append([]Post{{
		Title:   "Tencent’s desktop agent keeps the same token prices. What does a finished job cost?",
		Slug:    tencentHy41FlashSlug,
		Date:    "January 2, 2027",
		Tag:     "Agents",
		Summary: "Tencent says Hy4.1 flash improved on its previous desktop-agent model. A January WorkBuddy trial and downloadable weights give teams two ways to test the claim, with different costs to measure.",
		Sections: []Section{
			{Paragraphs: []string{
				`Imagine asking a desktop agent to reconcile a spreadsheet against a folder of invoices. It can fill most of the cells and still leave you with a job you can’t sign off on. Tencent says its updated Hy4.1 flash model gets further on desktop tasks at the same token prices as its predecessor. The company released the model on December 24 and says it will be free to try in WorkBuddy through January 31. That gives teams a January window to see how often the agent hands back work they can actually use.`,
				`Tencent lists the same TokenHub rates for Hy4.1 flash as for Hy4 flash. Per million tokens, that’s ¥0.50 for regular input, ¥2 for output and ¥0.02 for input served from cache. WorkBuddy is the desktop product. TokenHub is the separately metered API, where developers can connect the model to their own applications. Two attempts to finish the same job can use different amounts of input and output even at identical rates.`,
			}},
			{Heading: "What Tencent measured", Paragraphs: []string{
				`Tencent says Hy4.1 flash scored 74.9% on OSWorld 2.1, an increase of 6.8 percentage points over Hy4 flash. The benchmark has agents work in real applications and checks the state they leave behind. Some tasks can earn partial credit. Tencent calls its number a success rate and leaves the scoring rule, task selection and number of attempts unspecified in the release. That leaves the share of jobs it completed in full undetermined. Tencent also says coordination across apps and specialized work still need improvement.`,
			}},
			{Heading: "What running it yourself takes", Paragraphs: []string{
				`Tencent released two sets of model weights. The BF16 weight files add up to about 441 GB. The smaller variant is about 215 GB and uses 4-bit weights for its experts, the parts of the model selectively called on for each token, alongside 8-bit floating-point attention projections. Tencent reports about 220 billion stored parameters and roughly 12 billion active per token. The lower figure describes how much of the model participates in a step. The checkpoint still has to hold the weights for all the experts. Both downloads use Tencent’s custom Hy License 1.0.`,
				`Budget host memory separately. The vLLM team’s NVIDIA recipe keeps about 127 GB of learned token-sequence tables in host RAM by default. It reports testing up to 131,072 tokens in that setup. The checkpoint supports 1,048,576 positions, and the resources needed at longer lengths depend on the serving configuration.`,
			}},
			{Heading: "What to count in a pilot", Paragraphs: []string{
				`Pick a few recurring jobs and write down the acceptance checks before the agent starts. For the invoice example, check whether every total matches, every row points to the right source and the file lands where the next person expects it. Run the same jobs several times with the same time and action limits. Keep partial results visible, along with retries and review time. For API runs, divide the token bill for all attempts by the number of outputs that pass every check. That gives you a cost per finished job you can compare with the process you already use.`,
			}},
			{Heading: "Sources", Sources: []Source{
				{Label: "Tencent’s December 24 launch, TokenHub rates and WorkBuddy trial", URL: "https://developer.cloud.tencent.com/article/2820650"},
				{Label: "Tencent model card and reported OSWorld result", URL: "https://huggingface.co/tencent/Hy4.1-flash"},
				{Label: "OSWorld 2.1 release", URL: "https://github.com/xlang-ai/OSWorld-V2/releases/tag/osworld-v2.1"},
				{Label: "OSWorld scoring methodology", URL: "https://arxiv.org/pdf/2606.29537"},
				{Label: "Pinned BF16 files", URL: "https://huggingface.co/tencent/Hy4.1-flash/tree/e08355106a4203e212bc512c809912a28d2509ff"},
				{Label: "Pinned INT4 files", URL: "https://huggingface.co/tencent/Hy4.1-flash-INT4/tree/511b3709fccd1889fbc2f5abb8b957fbdbaf1872"},
				{Label: "Tencent Hy License 1.0", URL: "https://huggingface.co/tencent/Hy4.1-flash/resolve/e08355106a4203e212bc512c809912a28d2509ff/LICENSE"},
				{Label: "vLLM serving recipe and memory notes", URL: "https://recipes.vllm.ai/tencent/Hy4.1-flash"},
			}},
		},
	}}, posts...)
}
