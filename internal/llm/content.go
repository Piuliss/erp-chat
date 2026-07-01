package llm

import (
	"regexp"
	"strings"
)

// Tag names used by providers that embed chain-of-thought inside assistant content.
const (
	tagRedactedThinking = "redacted_thinking"
	tagThink            = "think"
	tagThinking         = "thinking"
)

// reasoningBlockPatterns strip known reasoning wrappers from visible assistant text.
// Matching is by tag shape, not model id, so new models using the same tags work
// without code changes.
var reasoningBlockPatterns = []*regexp.Regexp{
	blockPattern(tagRedactedThinking),
	blockPattern(tagThink),
	blockPattern(tagThinking),
}

func blockPattern(tag string) *regexp.Regexp {
	open := "<" + tag + ">"
	close := "</" + tag + ">"
	return regexp.MustCompile("(?s)" + regexp.QuoteMeta(open) + ".*?" + regexp.QuoteMeta(close))
}

// NormalizeCompletionContent returns user-facing assistant text by removing
// embedded reasoning blocks and trimming whitespace.
func NormalizeCompletionContent(content string) string {
	s := content
	for _, re := range reasoningBlockPatterns {
		s = re.ReplaceAllString(s, "")
	}
	return strings.TrimSpace(s)
}
