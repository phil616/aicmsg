package prompt

import (
	"fmt"
	"strings"

	"github.com/phil616/aicmsg/internal/llm"
)

type Input struct {
	Branch     string
	LastCommit string
	Diff       string
	Extra      string
	Language   string
	Short      bool
}

func Build(input Input) []llm.Message {
	return []llm.Message{
		{Role: "system", Content: systemPrompt(input.Language, input.Short)},
		{Role: "user", Content: userPrompt(input)},
	}
}

func systemPrompt(language string, short bool) string {
	if short {
		return fmt.Sprintf(`You are an expert software engineer. Analyze the git diff and write a single-line commit message.
Rules:
1. One line only, <=72 chars
2. Imperative mood, clear and concise
3. Language: %s
4. Output ONLY the commit message text, nothing else.`, language)
	}

	return fmt.Sprintf(`You are an expert software engineer. Analyze the git diff below and write a commit message strictly following the Conventional Commits specification (https://www.conventionalcommits.org).

Rules:
1. Format: <type>(<scope>): <short description>
   [blank line]
   [optional body]
   [blank line]
   [optional footer]
2. Types: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert
3. Subject line: imperative mood, <=72 chars, no period at end
4. Body: explain WHY not WHAT, wrap at 72 chars
5. Footer: breaking changes (BREAKING CHANGE:), issue refs (Closes #N)
6. Language: %s
7. Output ONLY the commit message, no explanation, no markdown fences.`, language)
}

func userPrompt(input Input) string {
	var builder strings.Builder
	builder.WriteString("[Git Context]\n")
	builder.WriteString("Branch: ")
	builder.WriteString(input.Branch)
	builder.WriteString("\n")
	builder.WriteString("Last commit: ")
	if input.LastCommit == "" {
		builder.WriteString("(none)")
	} else {
		builder.WriteString(input.LastCommit)
	}
	builder.WriteString("\n\n[Staged Changes]\n")
	builder.WriteString(input.Diff)
	builder.WriteString("\n")

	if strings.TrimSpace(input.Extra) != "" {
		builder.WriteString("\n[Additional Instructions from user]\n")
		builder.WriteString(input.Extra)
		builder.WriteString("\n")
	}

	return builder.String()
}
