package question

import (
	"strings"
	"testing"
)

func TestGenerateTIU(t *testing.T) {
	items := GenerateTIU(20, 42)
	if len(items) != 20 {
		t.Fatalf("expected 20, got %d", len(items))
	}
	seen := map[string]bool{}
	for _, it := range items {
		if it.CategoryCode != "TIU" || len(it.Options) != 5 || len(it.CorrectKey) != 1 || !strings.Contains("ABCDE", it.CorrectKey) {
			t.Fatalf("invalid generated item: %+v", it)
		}
		texts := map[string]bool{}
		for _, o := range it.Options {
			texts[o["text"]] = true
		}
		if len(texts) != 5 {
			t.Fatalf("duplicate options in %q", it.Stem)
		}
		if seen[it.Stem] {
			t.Fatalf("duplicate stem %q", it.Stem)
		}
		seen[it.Stem] = true
	}
}
