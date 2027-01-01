package content

const (
	kandinsky3DSlug    = "kandinsky3d-mesh-before-materials"
	kimiFlashCacheSlug = "kimi-k3-2-flash-api-prompt-cache-pricing"
)

func init() {
	posts = append([]Post{{
		Title:   "Kandinsky3D lets artists fix the mesh before adding materials",
		Slug:    kandinsky3DSlug,
		Date:    "January 1, 2027",
		Tag:     "Models",
		Summary: "Sber released separate models for generating a 3D shape and texturing it. Its benchmark shows a trade-off between speed, memory and visual preference, while leaving artists’ cleanup time unmeasured.",
		Sections: []Section{
			{Paragraphs: []string{
				`Sber announced the release of Kandinsky3D’s code and weights on December 30, giving artists a way to turn a reference image into a 3D asset in two separate passes. The first builds the mesh. The second applies materials to a mesh the artist can inspect or edit first. That break matters if a thin feature disappears or a surface needs repair before the asset goes into a game, a render or a slicer.`,
				`The geometry model starts with a rough shape, then uses 32,768 sample points on its surface to refine it. It estimates where the surface lies at a grid resolution of 2048³, then extracts the triangles. The texture model takes the source image and a mesh, preserves how the mesh’s faces connect, and assigns base color, metallic properties and roughness. It exports the result as a GLB file.`,
			}},
			{Heading: "What the comparisons measured", Paragraphs: []string{
				`On about 900 internal object images, Sber reported a median geometry generation time of 105.6 seconds and peak GPU memory of 37.4 GiB for Kandinsky3D on an Nvidia H100. TRELLIS.2 took 24.8 seconds and peaked at 49.1 GiB. The timings stop at the mesh, before materials or manual edits. In a visual comparison of the resulting shapes, five people rated each pair. Kandinsky3D was the most common choice for 59.4% of objects, and TRELLIS.2 for 19.4%. The other objects were most often rated as having two good or two bad outputs.`,
				`Sber also ran a dragon mesh through Bambu Studio. The slicer flagged zero non-manifold edges, one kind of mesh connectivity error, for Kandinsky3D and Direct3D-V3. It flagged 278 for TRELLIS.2. That check covered one object and one kind of flaw. Elsewhere in the release, Sber shows a transparent gearbox cover that the model omitted altogether.`,
				`Sber lists its code and both sets of weights under Apache 2.0. The geometry pipeline also needs Meta’s DINOv3 ViT-H+ image encoder, which requires separate access on Hugging Face. With the mesh and materials available separately, the next practical test is to give artists the same reference images and time how long it takes them to get an asset they can use.`,
			}},
			{Heading: "Sources", Sources: []Source{
				{Label: "Sber’s release", URL: "https://habr.com/ru/companies/sberbank/articles/1126662/"},
				{Label: "Geometry model", URL: "https://huggingface.co/ai-forever/Kandinsky3D-geo"},
				{Label: "Texturing workflow", URL: "https://github.com/ai-forever/Kandinsky3D#texture-a-mesh"},
				{Label: "Texture model", URL: "https://huggingface.co/ai-forever/Kandinsky3D-tex"},
				{Label: "Geometry benchmark", URL: "https://github.com/ai-forever/Kandinsky3D#geometry-benchmarks"},
				{Label: "Sber’s evaluation method", URL: "https://habr.com/ru/companies/sberbank/articles/1126662/"},
				{Label: "Dragon comparison", URL: "https://github.com/ai-forever/Kandinsky3D#high-detail-clean-topology"},
				{Label: "Sber’s examples and limitations", URL: "https://habr.com/ru/companies/sberbank/articles/1126662/"},
				{Label: "Code and setup", URL: "https://github.com/ai-forever/Kandinsky3D#before-you-start"},
				{Label: "Geometry weights", URL: "https://huggingface.co/ai-forever/Kandinsky3D-geo"},
				{Label: "Texture weights", URL: "https://huggingface.co/ai-forever/Kandinsky3D-tex"},
				{Label: "DINOv3 access", URL: "https://huggingface.co/facebook/dinov3-vith16plus-pretrain-lvd1689m"},
			}},
		},
	}, {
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
