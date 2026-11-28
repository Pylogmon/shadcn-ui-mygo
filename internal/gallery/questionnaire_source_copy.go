package gallery

import (
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
)

// Question wording, value IDs and choice order follow the pinned examples in
// docs/upstream.json. Keep the visible labels distinct from submitted values.
func questionnaireSourceChoice(value, label string) control.Option {
	return control.Option{Value: value, Label: label}
}

func questionnaireRequired(id, title, description string, choices ...control.Option) conversation.Question {
	return conversation.Question{ID: id, Title: title, Description: description, Required: true, Choices: choices}
}

var questionnaireDemoQuestions = []conversation.Question{
	{
		ID: "direction", Required: true, Freeform: true,
		Title: "What should the agent build next?", Description: "Choose a direction or describe another task.",
		InputLabel: "Another agent feature", Placeholder: "Describe another feature…",
		Choices: []control.Option{
			{Value: "tool-calls", Label: "Tool call timeline", Description: "Show what the agent ran and what came back."},
			{Value: "approvals", Label: "Approval checkpoints", Description: "Ask before sensitive or destructive actions."},
			{Value: "handoffs", Label: "Sub-agent handoffs", Description: "Make delegated work and results easier to follow."},
		},
	},
	{
		ID: "signals", Multiple: true, Title: "What should every progress update include?",
		Description: "Select all that apply, or skip this question.", Choices: []control.Option{
			{Value: "progress", Label: "Progress"}, {Value: "decisions", Label: "Decisions"},
			{Value: "risks", Label: "Risks"}, {Value: "next-step", Label: "Next step"},
		},
	},
	questionnaireRequired("timing", "When should work begin?", "Choose when the agent should begin the work.",
		questionnaireSourceChoice("now", "Start now"),
		questionnaireSourceChoice("next-cycle", "Next development cycle"),
		questionnaireSourceChoice("backlog", "Add it to the backlog")),
}

var questionnaireUsageQuestions = []conversation.Question{
	{
		ID: "direction", Required: true, Freeform: true,
		Title: "What should we prototype next?", Description: "Choose a direction or write your own.",
		InputLabel: "Another answer", Placeholder: "Type another answer…",
		Choices: []control.Option{
			{Value: "delegation", Label: "Delegation", Description: "Show how work moves to a specialist."},
			{Value: "questions", Label: "Question prompts", Description: "Show choices while the interface waits."},
			{Value: "both", Label: "Both together"},
		},
	},
	{
		ID: "detail", Title: "How much detail should it include?", Description: "Skip this if you are not sure yet.",
		Choices: []control.Option{{Value: "focused", Label: "Focused"}, {Value: "complete", Label: "Complete flow"}},
	},
}

var questionnaireMultipleQuestions = []conversation.Question{{
	ID: "context", Required: true, Multiple: true,
	Title: "What context should the agent inspect?", Description: "Select every source that may affect the implementation.",
	Choices: []control.Option{
		{Value: "source", Label: "Relevant source files"}, {Value: "tests", Label: "Existing tests"},
		{Value: "docs", Label: "Architecture documentation"}, {Value: "history", Label: "Recent commit history"},
	},
}}

var questionnaireFreeformQuestions = []conversation.Question{{
	ID: "approach", Required: true, Freeform: true,
	Title: "How should the agent approach this refactor?", Description: "Choose a strategy or write a more specific instruction.",
	InputLabel: "Another refactoring approach", Placeholder: "Describe another approach…",
	Choices: []control.Option{
		{Value: "incremental", Label: "Make the smallest safe change"},
		{Value: "module", Label: "Refactor one module at a time"},
		{Value: "rewrite", Label: "Replace the implementation completely"},
	},
}}

var questionnaireSkipQuestions = []conversation.Question{
	questionnaireRequired("task", "What kind of change is this?", "Choose the category that best describes the work.",
		questionnaireSourceChoice("feature", "New feature"), questionnaireSourceChoice("fix", "Bug fix"),
		questionnaireSourceChoice("refactor", "Refactor")),
	{
		ID: "constraints", Freeform: true, Title: "Are there any implementation constraints?",
		Description: "Answer if needed, or intentionally skip this question.",
		InputLabel:  "Another implementation constraint", Placeholder: "Describe another constraint…",
		Choices: []control.Option{
			{Value: "no-dependencies", Label: "Do not add dependencies"},
			{Value: "no-migrations", Label: "Do not change the database"},
			{Value: "preserve-api", Label: "Preserve the public API"},
		},
	},
	questionnaireRequired("review", "How should the work be reviewed?", "Choose the checks the agent should complete before handoff.",
		questionnaireSourceChoice("tests", "Run the test suite"), questionnaireSourceChoice("diff", "Review the final diff"),
		questionnaireSourceChoice("both", "Tests and diff review")),
}

var questionnaireShortcutQuestions = []conversation.Question{
	questionnaireRequired("action", "What should the agent do next?", "Use the displayed shortcut or navigate with the keyboard.",
		questionnaireSourceChoice("inspect", "Inspect the implementation"),
		questionnaireSourceChoice("tests", "Run the relevant tests"),
		questionnaireSourceChoice("patch", "Prepare the patch")),
}

var questionnaireControlledQuestions = []conversation.Question{
	questionnaireRequired("scope", "What may the agent change?", "The host stores the active checkpoint while Questionnaire navigates.",
		questionnaireSourceChoice("component", "Only the target component"),
		questionnaireSourceChoice("tests", "Component and related tests"),
		questionnaireSourceChoice("feature", "The complete feature area")),
	questionnaireRequired("checks", "Which verification level should it use?", "",
		questionnaireSourceChoice("targeted", "Targeted tests"),
		questionnaireSourceChoice("package", "Package tests and typecheck"),
		questionnaireSourceChoice("full", "Full workspace verification")),
	questionnaireRequired("output", "What should the agent return when finished?", "",
		questionnaireSourceChoice("summary", "Concise summary"),
		questionnaireSourceChoice("diff", "Summary with changed files"),
		questionnaireSourceChoice("handoff", "Detailed implementation handoff")),
}

var questionnaireNavigationQuestions = []conversation.Question{
	questionnaireRequired("permission", "What may the agent modify?", "Next is intentionally disabled until an answer is selected.",
		questionnaireSourceChoice("files", "Project files"), questionnaireSourceChoice("tests", "Project files and tests"),
		questionnaireSourceChoice("config", "Files, tests, and configuration")),
	questionnaireRequired("verification", "What must pass before completion?", "",
		questionnaireSourceChoice("tests", "Tests"), questionnaireSourceChoice("types", "Tests and types"),
		questionnaireSourceChoice("all", "Tests, types, and visual QA")),
}

var questionnaireProgressQuestions = []conversation.Question{
	questionnaireRequired("scope", "How large is the change?", "",
		questionnaireSourceChoice("small", "Small patch"), questionnaireSourceChoice("medium", "Feature-sized change"),
		questionnaireSourceChoice("large", "Cross-package change")),
	questionnaireRequired("strategy", "How should commits be organized?", "",
		questionnaireSourceChoice("single", "Single commit"), questionnaireSourceChoice("logical", "Logical commits"),
		questionnaireSourceChoice("squash", "Squash before review")),
	questionnaireRequired("tests", "Which tests should run?", "",
		questionnaireSourceChoice("targeted", "Targeted tests"), questionnaireSourceChoice("package", "Package suite"),
		questionnaireSourceChoice("workspace", "Full workspace")),
	questionnaireRequired("delivery", "How should the work be delivered?", "",
		questionnaireSourceChoice("patch", "Patch only"), questionnaireSourceChoice("commit", "Committed locally"),
		questionnaireSourceChoice("branch", "Push a review branch")),
}

var questionnaireAnimatedQuestions = []conversation.Question{
	questionnaireRequired("task", "What should the agent do?", "Choose the task for this run.",
		questionnaireSourceChoice("implement", "Implement the requested change"),
		questionnaireSourceChoice("debug", "Debug the current behavior"),
		questionnaireSourceChoice("review", "Review the implementation")),
	questionnaireRequired("review", "How should the work be reviewed?", "Select the verification depth.",
		questionnaireSourceChoice("targeted", "Targeted checks"), questionnaireSourceChoice("complete", "Complete test suite"),
		questionnaireSourceChoice("manual", "Tests and manual QA")),
	questionnaireRequired("delivery", "How should the result be delivered?", "Choose the final handoff format.",
		questionnaireSourceChoice("summary", "Concise summary"),
		questionnaireSourceChoice("diff", "Summary and changed files"),
		questionnaireSourceChoice("handoff", "Detailed review handoff")),
}

var questionnaireCardQuestions = []conversation.Question{
	questionnaireRequired("task", "What should the agent work on?", "Choose the task that should be handled next.",
		questionnaireSourceChoice("fix", "Fix the failing tests"), questionnaireSourceChoice("refactor", "Refactor the data layer"),
		questionnaireSourceChoice("docs", "Update the integration guide")),
	questionnaireRequired("output", "What should the final handoff include?", "Pick the level of detail needed for review.",
		questionnaireSourceChoice("summary", "Summary only"), questionnaireSourceChoice("files", "Summary and changed files"),
		questionnaireSourceChoice("review", "Full review handoff")),
}

var questionnaireDialogQuestions = []conversation.Question{
	questionnaireRequired("scope", "Which files are in scope?", "Choose how broadly the agent can update the workspace.",
		questionnaireSourceChoice("component", "Component only"),
		questionnaireSourceChoice("feature", "Complete feature directory"),
		questionnaireSourceChoice("workspace", "Any related workspace file")),
	questionnaireRequired("tests", "How much verification is needed?", "Choose the checks the agent should run before handoff.",
		questionnaireSourceChoice("targeted", "Targeted tests"), questionnaireSourceChoice("package", "Package tests"),
		questionnaireSourceChoice("full", "Full workspace verification")),
}

var questionnaireCreateQuestions = []conversation.Question{
	{
		ID: "direction", Required: true, Freeform: true,
		Title: "What should we prototype next?", Description: "Choose one direction or write another answer.",
		InputLabel: "Another direction", Placeholder: "Type another direction…",
		Choices: []control.Option{
			{Value: "delegation", Label: "Sub-agent delegation", Description: "Show when work is delegated and what comes back."},
			{Value: "questions", Label: "Question prompts", Description: "Show choices while the agent waits for input."},
			{Value: "both", Label: "Both together", Description: "Explore one unified interaction pattern."},
		},
	},
	{
		ID: "signals", Multiple: true, Title: "What should every progress update include?",
		Description: "Select all that apply, or skip this question.",
		Choices:     []control.Option{{Value: "progress", Label: "Progress"}, {Value: "decisions", Label: "Decisions"}, {Value: "risks", Label: "Risks"}},
	},
	questionnaireRequired("timing", "When should this be revisited?", "Choose when this should be revisited.",
		questionnaireSourceChoice("week", "This week"), questionnaireSourceChoice("cycle", "Next cycle"),
		questionnaireSourceChoice("later", "Revisit later")),
}

var questionnaireNoDescriptionQuestions = []conversation.Question{
	questionnaireRequired("task", "What should the agent do next?", "",
		questionnaireSourceChoice("inspect", "Inspect the codebase"),
		questionnaireSourceChoice("implement", "Implement the change"),
		questionnaireSourceChoice("review", "Review the result")),
}

var questionnaireDisabledQuestions = []conversation.Question{{
	ID: "plan", Required: true, Title: "Choose a plan", Description: "Enterprise is not available on your account.",
	Choices: []control.Option{
		{Value: "plus", Label: "Plus", Description: "For individuals and small teams"},
		{Value: "pro", Label: "Pro", Description: "For growing businesses"},
		{Value: "enterprise", Label: "Enterprise", Description: "For large teams and enterprises", Disabled: true},
	},
}}
