package content

const openMOSSSlug = "openmoss-eta-rl-27b-robot-simulation-transfer-2026"

func init() {
	posts = append([]Post{{
		Title:   "OpenMOSS’s simulation-trained robot agent gets mixed results on real hardware",
		Slug:    openMOSSSlug,
		Date:    "December 28, 2026",
		Tag:     "Robotics",
		Summary: "ETA-RL-27B completed 26 of 30 trials on a Franka arm. On a dual-arm robot it managed two successes in ten trials each at moving rings and uncapping a bottle.",
		Sections: []Section{
			{Paragraphs: []string{
				`In tests reported by its developers, OpenMOSS’s new robot agent cleared a table in all ten attempts and stacked plates in all ten on a Franka Research 3 arm. On a dual-arm AgileX PiPER, it completed a two-ring puzzle twice in ten tries and uncapped a bottle twice in ten. The same model ran on both robots after its robotics training in simulation.`,
				`OpenMOSS and the Shanghai Innovation Institute released the 27-billion-parameter model, ETA-RL-27B, on Dec. 26 UTC under the Apache 2.0 license. They started with Qwen3.8-27B and fine-tuned it across 186 simulated tasks. Automated checks gave the agent feedback on whether it achieved the required outcome. The team says that stage used zero human demonstrations and that it applied no further training on either physical robot.`,
				`The full Franka result was 26 successes in 30 trials, including six of ten attempts to fit a block into a shaped slot. The base Qwen model completed four of 30 under the same conditions. On the PiPER, the new model placed objects in a basket in seven of ten trials, one more than the base model. Each hardware success required a human operator to confirm the final state. Because the robots ran different tasks, their scores leave open how much of the difference came from the hardware and how much came from the task.`,
				`The team’s larger simulator test gives a different measure. With clarified instructions and success criteria available, the agent passed 1,736 of 2,190 runs across 438 tasks, or 79.27%. In paired tests with the criteria hidden, it scored 79.73% with clarified instructions and 68.24% with the benchmarks’ original prompts. A clarification could specify how far a door had to open without telling the robot how to grasp it. That makes the wording part of what the benchmark measures.`,
				`The trials show that robotics fine-tuning in simulation can carry over to physical tasks. With ten attempts per task, the next question is how often the same model succeeds when objects, starting positions and robot setups change.`,
			}},
			{Heading: "Sources", Sources: []Source{
				{Label: "OpenMOSS technical report", URL: "https://openmoss.ai/OpenETA-RL/ETA0-RL.pdf"},
				{Label: "ETA-RL-27B model card", URL: "https://huggingface.co/OpenMOSS-Team/ETA-RL-27B"},
				{Label: "Checkpoint upload history", URL: "https://huggingface.co/OpenMOSS-Team/ETA-RL-27B/commits/main"},
			}},
		},
	}}, posts...)
}
