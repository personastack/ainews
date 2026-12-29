package content

const skHynixHBM4ESlug = "sk-hynix-32gb-hbm4e-production-customer-qualification"

func init() {
	posts = append([]Post{{
		Title:   "SK hynix starts production of its 32GB HBM4E memory",
		Slug:    skHynixHBM4ESlug,
		Date:    "December 29, 2026",
		Tag:     "Hardware",
		Summary: "The eight-layer stack gives accelerator makers production-grade parts to qualify. Actual system capacity and bandwidth will depend on how those customers use it.",
		Sections: []Section{
			{Paragraphs: []string{
				`SK hynix said Dec. 27 that it had begun mass production of a 32GB version of HBM4E, its latest generation of high-bandwidth memory for AI accelerators. The early start will give customers production-grade stacks for qualification, the testing that checks whether a part meets the performance and reliability requirements of a particular design. SK hynix said it would scale output with demand. Its announcement gave no production volumes, named customers or system shipment dates.`,
				`Each stack contains eight DRAM dies with 32 gigabits of capacity apiece. Together they hold 32 gigabytes. In June, SK hynix sent customers samples of a taller 12-layer stack with 48GB. The company says customer demand led it to put the eight-layer version into production first and that it plans to offer both as standard products.`,
				`Capacity determines how much model data and cached attention state an accelerator can keep in memory. Bandwidth determines how quickly it can move that data. Both matter when serving language models. Longer prompts or more simultaneous requests can fill the attention cache, while the speed of reading model weights and cached state can limit output-token generation.`,
				`SK hynix reports speeds above 16 gigabits per second per data pin and more than 20% better power efficiency compared with its HBM4 generation. The first figure is the rate for one data pin. To work out the stack's peak bandwidth, a system designer also needs the number of data pins in use. The company gave no test conditions or precise definition of its efficiency measure, so the power impact on an accelerator remains an open question.`,
				`The next milestone for buyers is a named accelerator with qualified HBM4E and published memory specifications. To see what the new memory changes for an AI service, compare generation speed and energy per token on the same model at the same precision, context length and request load.`,
			}},
			{Heading: "Sources", Sources: []Source{
				{Label: "SK hynix production announcement", URL: "https://news.skhynix.com/en/mass-production-hbm4e/"},
				{Label: "June sampling announcement", URL: "https://news.skhynix.com/en/sk-hynix-ships-samples-of-12-layer-next-gen-hbm4e-2/"},
				{Label: "NVIDIA inference engineering guide", URL: "https://developer.nvidia.com/blog/mastering-llm-techniques-inference-optimization/"},
			}},
		},
	}}, posts...)
}
