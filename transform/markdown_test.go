package transform

import (
	"strings"
	"testing"
)

func TestMarkdownTransformer(t *testing.T) {
	tests := []struct {
		name       string
		input      Node
		want       string
		wantAbsent string
	}{
		{name: "basic article", input: Node{Attributes: Attributes{Title: "Hello world"}}, want: "title: Hello world"},
		{name: "empty title", input: Node{Attributes: Attributes{Title: ""}}, want: "title: "},
		{name: "body content", input: Node{Attributes: Attributes{Body: Body{Value: "<p>my content</p>"}}}, want: "<p>my content</p>"},
		{name: "empty body content", input: Node{Attributes: Attributes{Body: Body{Value: ""}}}, wantAbsent: "<p>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transformer := MarkdownTransformer{}
			result, err := transformer.Transform(tt.input)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result == "" {
				t.Error("expected non-empty result")
			}

			if tt.want != "" && !strings.Contains(result, tt.want) {
				t.Errorf("expected content in output, got: \n%s", result)
			}

			if tt.wantAbsent != "" && strings.Contains(result, tt.wantAbsent) {
				t.Errorf("expected %q to be absent, got:\n%s", tt.wantAbsent, result)
			}

			t.Log(result)
		})
	}

}
