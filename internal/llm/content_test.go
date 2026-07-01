package llm

import "testing"

func taggedBlock(tag, body string) string {
	return "<" + tag + ">" + body + "</" + tag + ">"
}

func TestNormalizeCompletionContent(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "plain text unchanged",
			in:   "Hello world",
			want: "Hello world",
		},
		{
			name: "minimax redacted thinking",
			in: "<think>\nThe user wants OK.\n</think>\n\nOK",
			want: "OK",
		},
		{
			name: "think tags",
			in:   taggedBlock("think", "\nreasoning\n") + "\n\nAnswer",
			want: "Answer",
		},
		{
			name: "thinking tags",
			in:   "<thinking>step</thinking>\nResult",
			want: "Result",
		},
		{
			name: "empty after strip",
			in:   "<think>only thinking</think>",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeCompletionContent(tt.in)
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
