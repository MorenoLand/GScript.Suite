package script

import "testing"

func TestHighlight(t *testing.T) {
	src := "// comment\nfunction onCreated() {\n  if (playerenters) message(\"Hello\");\n  x = 1.5;\n}\n"
	tokens := Highlight(src)
	if len(tokens) == 0 {
		t.Fatal("no tokens")
	}
	scopes := map[string]bool{}
	for _, tok := range tokens {
		scopes[string(tok.Scope)] = true
		if tok.Start < 0 || tok.End <= tok.Start {
			t.Fatalf("bad token %+v", tok)
		}
	}
	for _, want := range []string{"comment", "keyword", "function.call", "string", "number.float", "operator", "delimiter"} {
		if !scopes[want] {
			t.Fatalf("missing scope %s in %v", want, scopes)
		}
	}
}
