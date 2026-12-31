package content

const epochLaptopModelGapSlug = "epoch-ai-laptop-model-gap-coding-factual-recall"
const inclusionAIAirPreviewSlug = "inclusionai-llada3-air-preview-self-speculative-decoding"

func init() {
	posts = append([]Post{{
		Title:   "InclusionAI’s new vision model drafts and checks its own tokens",
		Slug:    inclusionAIAirPreviewSlug,
		Date:    "December 31, 2026",
		Tag:     "Models",
		Summary: "Ant Group’s open-weight preview shows how one checkpoint can speed up text generation, and why a faster model step tells only part of the story for a tool-using agent.",
		Sections: []Section{
			{Paragraphs: []string{
				`Ant Group’s InclusionAI released the weights for LLaDA3.0-Air-Preview on December 30 under the MIT license. The model accepts images and text and replies in text. It can propose several output tokens at once and check those proposals using the same model. InclusionAI reports that general requests completed 3.27× as fast as with conventional decoding on the same checkpoint. Its agent tests show how that gain changes depending on when you stop the clock.`,
				`Conventional autoregressive decoding chooses one token at a time, using the preceding text to choose the next. InclusionAI trained one model both to predict the next token and to fill in missing stretches of text. In its self-speculative mode, the model uses block diffusion to draft several positions in parallel. A single autoregressive pass then verifies the candidates against their preceding context. When the draft is accurate, a round can advance the answer by several tokens without running a separate drafting model.`,
				`InclusionAI timed samples from 16 benchmarks using the same BF16 checkpoint in both modes. Vision-language requests completed 2.58× as fast across four benchmarks. Across six agent benchmarks, decoding alone ran 3.35× as fast. When InclusionAI timed the broader model step, the reported speedup averaged 2.44×. A finished agent task can also include waiting for a search service, a database or a sandbox. The team measured speed and quality separately, so these ratios leave open how much acceleration a deployment would see at the same answer quality.`,
				`The documented SGLang setup gives developers a starting point for measuring that gap. The full snapshot takes about 233 GiB of disk space, and the example runs on four GPUs with one active request. SGLang’s tokens-per-forward-pass metric counts both drafting and verification passes and excludes prompt processing. The number shows how much text each pass yields. To see how that translates into a faster service, track tokens per second and total request time as concurrency rises. For an assistant that searches documents, time the search separately and check whether the faster run still finds the right evidence.`,
			}},
			{Heading: "Sources", Sources: []Source{
				{Label: "Weight release", URL: "https://huggingface.co/inclusionAI/LLaDA3.0-Air-Preview/commit/04c7c7c0e05ca6d352e6e69b7ec72f3a5acca951"},
				{Label: "Model card and timing results", URL: "https://huggingface.co/inclusionAI/LLaDA3.0-Air-Preview#self-spec-speedups"},
				{Label: "Weight license", URL: "https://huggingface.co/inclusionAI/LLaDA3.0-Air-Preview/blob/153b6250295304060e8cd0087d092165ed7e0101/LICENSE"},
				{Label: "Architecture and training", URL: "https://huggingface.co/inclusionAI/LLaDA3.0-Air-Preview#architecture"},
				{Label: "Timing table and evaluation notes", URL: "https://huggingface.co/inclusionAI/LLaDA3.0-Air-Preview#self-spec-speedups"},
				{Label: "Serving instructions", URL: "https://huggingface.co/inclusionAI/LLaDA3.0-Air-Preview#quick-start"},
				{Label: "SGLang measurement notes", URL: "https://github.com/AsaHIXx/sglang/blob/d3506c46fcf6362205f06a840058de0072a613b7/examples/llada3/README.md"},
			}},
		},
	}, {
		Title:   "How far behind is laptop AI? It depends on the job",
		Slug:    epochLaptopModelGapSlug,
		Date:    "December 31, 2026",
		Tag:     "Research",
		Summary: "Epoch AI found that small open-weight models trailed earlier frontier scores by roughly five to six months on two software benchmarks and 28.5 months on a test of factual recall without lookup.",
		Sections: []Section{
			{Paragraphs: []string{
				`On two software benchmarks, the best small open-weight model in Epoch AI’s December snapshot reached scores that had led the field roughly five to six months earlier. On a test of factual recall without lookup, the best small model reached a score that had last led more than two years earlier. The difference gives teams weighing a laptop-based assistant a reason to test those jobs separately.`,
			}},
			{Heading: "What the gaps measure", Paragraphs: []string{
				`Epoch AI compared the best available open-weight model under 40 billion parameters on each benchmark with earlier leaders. It counted back from December 21 to the last day a leader with a score the smaller model could match or beat was still on top. That put the lag at five months on FrontierCode-AA 2.0, which grades proposed changes to real open-source repositories, and 6.4 months on Terminal-Bench 4.1, which tests command-line tasks. Epoch treats five months as a lower bound because several frontier models from the period lack published FrontierCode scores.`,
				`The corresponding gap was 28.5 months on SimpleQA Verified, a set of 1,000 short factual questions. The top small model in the snapshot answered 12.9% correctly under Epoch’s scoring. The result applies to recall without lookup. A system that can search documentation or query a knowledge base would need its own test.`,
				`Epoch also estimated a broader lag using its Capabilities Index, which combines results across benchmarks and adjusts for their difficulty. It fitted trends to record scores in each model group. The smaller-model trend took an estimated 11.2 months on average to reach the same score as the overall frontier trend since January 2024, with a 90% confidence interval of 9.8 to 12.2 months. The fitted gap grew from 6.3 months in January 2024 to 16.2 in December 2026. The December figure projects the smaller-model trend beyond the observed data.`,
			}},
			{Heading: "What to test on your own machine", Paragraphs: []string{
				`To check whether the models were practical to run locally, Epoch tried three configurations on a 48 GB M5 Pro MacBook Pro. All three completed the coding portion of one task within the allotted hour. That demonstration used specific model files and runtimes. The benchmark comparison used the parameter cutoff to define its group.`,
				`For a local assistant pilot, give the models a few real changes from your repository and track whether the patches pass tests, survive review and save time. Then ask questions you regularly look up and score the answers against trusted references. Give each model access to the same documents in a separate trial. The result that matters is how well the setup handles the work you would actually give it.`,
			}},
			{Heading: "Sources", Sources: []Source{
				{Label: "Epoch AI’s December 22 analysis", URL: "https://epoch.ai/data-insights/laptop-open-models-eci-gap"},
				{Label: "Epoch AI’s comparison", URL: "https://epoch.ai/data-insights/laptop-open-models-eci-gap"},
				{Label: "FrontierCode-AA 2.0", URL: "https://artificialanalysis.ai/evaluations/frontiercode-2-0"},
				{Label: "Terminal-Bench 4.1", URL: "https://artificialanalysis.ai/evaluations/terminalbench-4-1"},
				{Label: "Epoch AI’s comparison", URL: "https://epoch.ai/data-insights/laptop-open-models-eci-gap"},
				{Label: "SimpleQA Verified methodology", URL: "https://epoch.ai/benchmarks/simple-qa-verified"},
				{Label: "Epoch AI’s analysis", URL: "https://epoch.ai/data-insights/laptop-open-models-eci-gap"},
				{Label: "Index methodology", URL: "https://epoch.ai/data/eci-documentation/methodology"},
				{Label: "Epoch AI’s laptop trial and study limitations", URL: "https://epoch.ai/data-insights/laptop-open-models-eci-gap"},
			}},
		},
	}}, posts...)
}
