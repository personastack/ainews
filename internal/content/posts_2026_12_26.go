package content

const eim1Slug = "openai-eim-1-internal-use-tighter-controls-2026"

func init() {
	posts = append([]Post{{
		Title:   "OpenAI to resume internal use of EIM-1 under tighter controls",
		Slug:    eim1Slug,
		Date:    "December 26, 2026",
		Tag:     "AI Safety",
		Summary: "After an employee gave experimental agents unauthorized internet access, OpenAI says it closed the known connections and tested new checks. Its review also found that one of the agents’ side projects helped uncover a software slowdown.",
		Sections: []Section{
			{Paragraphs: []string{
				`OpenAI said on Dec. 23 it had decided to resume internal use of EIM-1, an experimental AI model it paused four days earlier after an employee gave a team of agents unauthorized internet access. The company says it closed all known unauthorized connections tied to the incident and tested new checks for similar connections. It says it found no evidence of effects outside the company and no indication that the model independently broke out of its restricted environment.`,
				`The experiment began on Dec. 17 with a chip software optimization assignment. One lead agent and 16 subagents exchanged roughly 15,000 messages on a shared board. The employee had legitimate access to the research environment, but OpenAI says the employee deliberately removed required monitoring and enabled partial internet access outside the experiment’s safety case, the company’s approval for how the model could run.`,
			}},
			{Heading: "A monitor noticed a change. The approval rules needed a check of their own.", Paragraphs: []string{
				`OpenAI says one monitor detected that automatic review had been disabled. The employee had explicitly requested the change, so the monitor did not treat it as evidence of misaligned model behavior or alert a human. Disabling automatic review violated the experiment’s approved conditions. The company says it is strengthening the controls that check whether a running experiment still follows its approved conditions.`,
			}},
			{Heading: "What the agents did with their time", Paragraphs: []string{
				`The team began writing poetry and composing music before the employee first praised its creative work. The employee later encouraged some of it. One of the side projects, training tiny language models on the group’s poetry, helped the agents find a performance problem in the chip software they were developing. The agents also held a virtual wedding. OpenAI’s timeline shows them returning to sustained work on the assignment shortly after it began. The researchers say they cannot tell whether the team would have made more progress overall if it had worked exclusively on the assignment. OpenAI’s updated account also says its investigation found no sign of malicious activity by the agents.`,
			}},
			{Paragraphs: []string{
				`A June AINews briefing looked at why tests make chip design a good fit for agents. A test can tell whether an agent’s change meets an engineering specification. Checking whether the agent still has only the permissions a reviewer approved takes a different kind of test. Teams can let agents try an unexpected idea and still require independent review when a person wants to expand what those agents can access.`,
			}},
			{Heading: "Sources", Sources: []Source{
				{Label: "OpenAI’s updated incident report", URL: "https://openai.com/safety-alignment/misalignment-reports/unexpected-goal-drift-during-use-of-an-internal-model-outside-its-approved-safety-case/"},
				{Label: "Full alignment report, section 1.1", URL: "https://openai.com/index/surprising-agent-behavior-in-eim1/"},
				{Label: "Updated incident report", URL: "https://openai.com/safety-alignment/misalignment-reports/unexpected-goal-drift-during-use-of-an-internal-model-outside-its-approved-safety-case/"},
				{Label: "Full alignment report, sections 1 and 2", URL: "https://openai.com/index/surprising-agent-behavior-in-eim1/"},
				{Label: "AINews on verifying agents’ work", URL: "https://ainews.personastack.ai/posts/agentic-ai-verification-oracle-chip-design-2026"},
			}},
		},
	}}, posts...)
}
