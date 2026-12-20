package content

const poolsideArticleTitle = "Nvidia Licensed Poolside’s Model-Building Software and Hired Some of Its Team"

const (
	poolsideNvidiaFiling      = "https://www.sec.gov/Archives/edgar/data/1045810/000104581026000101/nvda-20261025.htm"
	reverseAcquihireStatement = "https://www.ftc.gov/system/files/ftc_gov/pdf/joint-ftc-doj-reverse-acquihire-statement.pdf"
	poolsideNewcomerReport    = "https://www.newcomer.co/p/sources-poolside-strikes-6-billion"
)

func init() {
	posts = append([]Post{{
		Title:   poolsideArticleTitle,
		Slug:    "nvidia-poolside-6-billion-model-factory-license-2026",
		Date:    "August 23, 2026",
		Tag:     "AI Industry / Market Structure",
		Summary: "Nvidia disclosed $6.6 billion in total consideration for its August agreement with Poolside. The deal paired a nonexclusive technology license with employee hires, and Poolside continued operating independently.",
		Sections: []Section{
			{Heading: "Editor’s note, December 20, 2026", Paragraphs: []string{
				`Nvidia disclosed $6.6 billion in total consideration in its Dec. 9 quarterly filing, $400 million below the combined figures we reported in August. The filing confirms a nonexclusive license and employee hires. It leaves open how the disclosed total relates to the earlier reports of a $6 billion license and a $1 billion equity investment. We also corrected our description of the regulatory implications. On Dec. 17, the FTC and Justice Department said agreements that pair technology rights with the transfer of key employees can require U.S. premerger notice, even if the license is nonexclusive. We have yet to verify whether the Poolside deal required a filing or whether the parties made one.`,
			}, Sources: []Source{
				{Label: "Nvidia’s Form 10-Q, Note 15", URL: poolsideNvidiaFiling},
				{Label: "Joint FTC and DOJ policy statement", URL: reverseAcquihireStatement},
			}},
			{Paragraphs: []string{
				`Nvidia disclosed $6.6 billion in total consideration for an August agreement that gave it a nonexclusive license to Poolside technology and brought some of the AI startup’s employees to Nvidia. Poolside continued operating independently.`,
				`In August, Newcomer reported from Poolside’s investor letter that the deal included a $6 billion license to Model Factory, the platform Poolside built to train and improve its models, and a $1 billion equity investment at a $12 billion pre-money valuation. The Next Web reported that Nvidia planned to make job offers to 109 Poolside employees. Nvidia’s quarterly filing leaves the number of hires and the relationship between its disclosed total and the reported equity investment open. It says $4 billion is payable through November 2027.`,
			}},
			{Heading: "What Poolside Actually Built", Paragraphs: []string{
				`To understand why Nvidia wanted the license, start with what Poolside built.`,
				`Poolside isn't primarily a model company in the traditional sense. It's a company that built a particularly capable way of building models. Model Factory is the internal platform Poolside developed to research, train, and iterate on AI coding models at scale. CEO Eiso Kant made a point of noting the company's efficiency: fewer than 70 people built the Laguna model, and fewer than 115 worked across engineering and research in total. For a lab producing frontier-competitive coding models, that's extraordinarily lean — a sign that the methodology itself was doing significant work.`,
				`The Laguna family of coding models — Poolside's externally-released product — was the output of Model Factory. The factory is the real artifact.`,
			}},
			{Heading: "The Hardware Ceiling", Paragraphs: []string{
				`The deal's backstory is a cautionary tale about what it means to build a great AI lab without sovereign compute.`,
				`In late 2025, Poolside had a six-week window to raise $2 billion to pay for a 40,000 GB300 cluster that was coming online in January 2026. The round didn't close in time. The cluster was lost. Without it, Poolside faced a fundamental ceiling: no matter how good your model-building methodology, you can't train at the frontier without the chips. As the company's investor letter put it directly, Poolside "would have needed more access to more Nvidia hardware than was possible if it were to continue competing in the development of open-source models."`,
				`This is the quiet paradox facing independent AI labs in 2026. The better your model-building system, the more compute you need to prove it out at scale. And access to that compute — above a certain threshold — increasingly flows through exactly the companies you're competing with or negotiating with. Poolside hit that ceiling, and found a path out that preserved the company, returned capital to investors, and left the founders free to continue their original ambitions. They're still building a 1.2 gigawatt data center in Texas.`,
			}},
			{Heading: "The Pattern Behind the Pattern", Paragraphs: []string{
				`What elevates this beyond an interesting one-off deal is that it isn't isolated. This appears to be at least the third time Nvidia has deployed this same playbook.`,
				`First came Groq. Nvidia paid roughly $20 billion for a non-exclusive license to Groq's inference chip technology, with Groq's founder Jonathan Ross and other key staff joining Nvidia while the company continued operating independently under new leadership. Then Enfabrica, for approximately $900 million targeting hardware interconnect technology.`,
				`For Poolside, the two figures reported in August added up to $7 billion. Nvidia subsequently disclosed $6.6 billion in total consideration for the August agreement.`,
				`A licensing deal can give Nvidia access to technology and bring people who know how to use it onto its team while the startup continues operating. The FTC and Justice Department say a deal that combines technology rights with related key hires can qualify as an asset acquisition under U.S. antitrust law, even with a nonexclusive license. When the applicable statutory conditions are met, the parties must notify the agencies and observe a waiting period.`,
			}},
			{Heading: "Where the Value in AI Actually Lives", Paragraphs: []string{
				`For the past two years, the dominant narrative about AI competitive moats has focused on three things: compute (chips, data centers, energy), data (proprietary datasets, synthetic flywheels), and distribution (user bases, API integrations). Model-building methodology — how you actually design and train models — has often been treated as a diminishing advantage, something that would diffuse into the open ecosystem over time.`,
				`Nvidia’s $6.6 billion disclosure covers the Poolside agreement described in its filing. Nvidia attributed $5.3 billion in goodwill to the workforce it assembled and the future development of the licensed technology. The filing gives a glimpse of where Nvidia expected the value to come from.`,
				`What Nvidia apparently saw in Model Factory was not just a useful research tool, but a systematized, automated approach to model improvement that is genuinely difficult to replicate from scratch. This distinction matters: the value isn't in any particular model Poolside produced, but in the system that keeps producing better models. As Nvidia expands into open-source model publishing — it has become a significant contributor alongside Meta and Mistral — having superior internal machinery for producing those models is directly strategic. A nonexclusive license leaves Poolside free to license Model Factory elsewhere, while Nvidia brings its own computing infrastructure to the software.`,
			}},
			{Heading: "Leaving Room to Think", Paragraphs: []string{
				`Licensing technology and hiring some of the people who built it gives an AI lab a way to raise money while continuing to operate. For the buyer, the arrangement can bring in expertise that takes years to develop. For regulators, the question is what the agreements transfer when taken together.`,
				`Poolside's trajectory raises a question worth sitting with: how many other well-funded labs with genuinely differentiated methodology are quietly facing the same hardware ceiling? And when they do, who else is positioned to write a check for the blueprint — not the building, but the instructions for how to build?`,
				`Nvidia, apparently, is keeping the checkbook open.`,
			}},
			{Heading: "Sources", Sources: []Source{
				{Label: "Nvidia’s Form 10-Q, Note 15", URL: poolsideNvidiaFiling},
				{Label: "Joint FTC and DOJ policy statement", URL: reverseAcquihireStatement},
				{Label: "Newcomer’s original Poolside reporting", URL: poolsideNewcomerReport},
				{Label: "The Next Web’s August reporting on Poolside", URL: "https://thenextweb.com/news/nvidia-poolside-6bn-model-factory-licence"},
				{Label: "PYMNTS’s August reporting on Poolside", URL: "https://www.pymnts.com/news/artificial-intelligence/2026/nvidia-pays-6-billion-to-license-poolside-ai-model-development-software/"},
				{Label: "GuruFocus’s August reporting on Poolside", URL: "https://www.gurufocus.com/news/9048078/nvidia-nvda-invests-6-billion-in-poolside-ai-model-licensing"},
				{Label: "GovConWire’s reporting on Groq and Nvidia", URL: "https://www.govconwire.com/articles/groq-nvidia-ai-inference-tech-licensing-deal"},
			}},
		},
		Related: []Link{
			{Title: reverseAcquihireTitle, Slug: reverseAcquihireSlug},
			{Title: "OpenAI's Strongest Model Is Finally Here. Only 20 Companies Are Allowed to Touch It.", Slug: "openai-gpt-5-6-sol-government-gated-frontier-release-2026"},
		},
	}}, posts...)
}
