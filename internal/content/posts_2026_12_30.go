package content

const tinyASRSlug = "telegram-tinyasr-apache-2-offline-transcription"

func init() {
	posts = append([]Post{{
		Title:   "Telegram’s TinyASR switches to Apache 2.0",
		Slug:    tinyASRSlug,
		Date:    "December 30, 2026",
		Tag:     "Open Source",
		Summary: "Developers can add offline transcription with a download of roughly 30–38 MiB per pack. In the maintainer’s tests, the same Hindi pack made nearly three times as many errors per reference word on phone recordings as on read speech.",
		Sections: []Section{
			{Paragraphs: []string{
				`Telegram’s TinyASR speech recognition library and model weights switched to Apache 2.0 on December 29, giving developers a permissively licensed option for transcribing audio on a phone, desktop or in a browser. The weights first appeared on December 17. On December 29 the maintainer replaced the code repository’s GPLv3 license, and the Telegram Messenger model repository also switched to Apache 2.0. The Apache license permits redistribution subject to conditions such as including a copy of the license.`,
			}},
			{
				LeadParagraph: `<strong>Licensing note.</strong> As of Dec. 30, <code>tinyasr</code> 0.1.0 was still the only release on crates.io. Its manifest declares <code>GPL-3.0-or-later</code>, and the archive includes the GPLv3 license text. The upstream GitHub source and Telegram’s Hugging Face model weights switched to Apache 2.0 on Dec. 29.`,
				Paragraphs: []string{
					`TinyASR splits recognition across 38 downloadable packs that cover 75 languages and script variants, according to the model card. Most packs are roughly 30–38 MiB compressed. They use four-bit weights to keep the download small. A separate model of about 4 MiB identifies the spoken language. The library can show partial text as speech arrives and then run a second pass over a finished recording. A messaging app could use that second pass to caption a downloaded voice note on the device after it has installed the relevant pack.`,
				},
			},
			{Heading: "The same pack, two kinds of speech", Paragraphs: []string{
				`TinyASR’s 30.4 MiB Hindi pack posted a word error rate of 10.37% on FLEURS, where speakers read prepared sentences, and 30.97% on Gram Vaani, a corpus of spontaneous telephone recordings in regional varieties of Hindi. Word error rate counts substitutions, deletions and insertions per reference word. The difference shows how far the same model’s score can move between datasets. The two collections also differ in recording conditions and speakers, so the comparison gives no estimate of how much of the gap comes from the phone channel alone.`,
				`On the English FLEURS row, the maintainer reports 7.77% for TinyASR. Whisper Tiny scored 14.15%, Whisper Base 11.67%, and Whisper Small 6.69% in the same table. The TinyASR run used full recordings and sampled up to 400 clips per benchmark. Those figures measure the accuracy of the resulting text under that setup. A good test for a voice-note feature would use recordings made on the phones the app supports, including background noise and language switching. With networking disabled after the packs are installed, measure how long it takes for final text to appear and how many corrections a reader would need to make.`,
			}},
			{Heading: "Sources", Sources: []Source{
				{Label: "Code license change", URL: "https://github.com/dkaraush/tinyasr/commit/ded454fb88"},
				{Label: "Model release history", URL: "https://huggingface.co/TelegramMessenger/TinyASR/commits/main"},
				{Label: "Published tinyasr 0.1.0 crate", URL: "https://crates.io/crates/tinyasr/0.1.0"},
				{Label: "Apache 2.0 terms", URL: "https://www.apache.org/licenses/LICENSE-2.0"},
				{Label: "Model card and pack inventory", URL: "https://huggingface.co/TelegramMessenger/TinyASR"},
				{Label: "Library and browser demo", URL: "https://github.com/dkaraush/tinyasr"},
				{Label: "Maintainer benchmark", URL: "https://dkaraush.github.io/tinyasr/benchmark.html"},
				{Label: "FLEURS dataset", URL: "https://huggingface.co/datasets/google/fleurs"},
				{Label: "Gram Vaani corpus paper", URL: "https://www.isca-archive.org/interspeech_2022/bhanushali22_interspeech.pdf"},
				{Label: "Maintainer benchmark and test settings", URL: "https://dkaraush.github.io/tinyasr/benchmark.html"},
			}},
		},
	}}, posts...)
}
