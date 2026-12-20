package content

const (
	reverseAcquihireTitle = "AI license-and-hire deals can trigger U.S. merger filings"
	reverseAcquihireSlug  = "ftc-doj-reverse-acquihire-hsr-guidance-2026"
)

func init() {
	posts = append([]Post{{
		Title:   reverseAcquihireTitle,
		Slug:    reverseAcquihireSlug,
		Date:    "December 21, 2026",
		Tag:     "Policy",
		Summary: "The FTC and Justice Department say a nonexclusive license can be part of a reportable asset acquisition when the deal brings over key employees who know the technology.",
		Sections: []Section{
			{Paragraphs: []string{
				`A company can license an AI startup’s software, hire the people who know how to use it, and leave the startup open for business. U.S. antitrust agencies say that arrangement can still require advance notice. In guidance issued Dec. 17, the Federal Trade Commission and Justice Department said they will look at what the agreements transfer together, even when the license is nonexclusive.`,
				`The agencies call these deals reverse acquihires. They say a transfer of technology rights paired with a transfer of key staff who know that technology will ordinarily count as an asset acquisition. If the deal meets the applicable thresholds and other statutory requirements, the Hart–Scott–Rodino Act requires the parties to notify regulators before completing it and observe a waiting period. The guidance covers deals that combine the two transfers.`,
				`The FTC described one case in which a large technology company licensed technology and hired key people from a company working on superintelligence. The parties initially filed no premerger notice and later submitted filings after FTC staff recommended enforcement action. The FTC described the case without naming either company.`,
			}},
			{Heading: "What Nvidia disclosed about Poolside", Paragraphs: []string{
				`Separately, Nvidia said in its Dec. 9 quarterly filing that it signed a nonexclusive license with Poolside in August and hired some of its employees. Nvidia put total consideration at $6.6 billion, with $4 billion payable through November 2027. The total is $400 million below the two figures AINews cited in August, when Newcomer reported a $6 billion license and a $1 billion equity investment. Note 15 leaves open whether the reported investment is included and how the figures fit together. Whether the deal required a premerger filing and whether the parties made one remain unverified. HSR submissions are generally confidential.`,
				`Poolside built Model Factory to train models, test changes, and measure which experiments improved them. Access to the platform gives a licensee the tools. Hiring the people who built it can bring the judgment to decide which experiments are worth running. That combination is what the agencies say they’ll examine.`,
			}},
			{Heading: "Sources", Sources: []Source{
				{Label: "Joint FTC and DOJ policy statement", URL: reverseAcquihireStatement},
				{Label: "Justice Department announcement", URL: "https://www.justice.gov/opa/pr/justice-department-and-federal-trade-commission-issue-joint-statement-hsr-reportability"},
				{Label: "FTC announcement and unnamed case", URL: "https://www.ftc.gov/news-events/news/press-releases/2026/12/ftc-doj-issue-antitrust-policy-statement-reverse-acquihires"},
				{Label: "Nvidia’s Form 10-Q, Note 15", URL: poolsideNvidiaFiling},
				{Label: "Newcomer’s original Poolside reporting", URL: poolsideNewcomerReport},
				{Label: "FTC confidentiality FAQ", URL: "https://www.ftc.gov/about-ftc/bureaus-offices/bureau-competition/confidentiality/frequently-asked-questions-confidential-treatment-information-submitted-ftc"},
				{Label: "Poolside’s Model Factory overview", URL: "https://poolside.ai/blog/introducing-the-model-factory"},
			}},
		},
		Related: []Link{
			{Title: poolsideArticleTitle, Slug: "nvidia-poolside-6-billion-model-factory-license-2026"},
		},
	}}, posts...)
}
