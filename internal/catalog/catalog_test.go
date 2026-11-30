package catalog

import (
	"slices"
	"testing"
)

func TestRelease(t *testing.T) {
	l, err := Lock(Current)
	if err != nil || l.Go != "1.27.4" || l.Modules["github.com/jackc/pgx/v5"] == "" {
		t.Fatalf("lockset: %v", err)
	}
	entries, err := List()
	if err != nil || len(entries) < 20 {
		t.Fatalf("catalog: %v, %d", err, len(entries))
	}
	order, err := Resolve(entries, []string{"auth-password", "rag"})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, b := range order {
		names = append(names, b.Name)
	}
	if !slices.Equal(names, []string{"jobs", "mail", "auth-password", "ai", "blobs", "rag"}) {
		t.Fatal(names)
	}
	for _, n := range []string{"unknown", "mcp"} {
		if _, err = Resolve(entries, []string{n}); err == nil {
			t.Fatal(n)
		}
	}
}

func TestInvalidGraph(t *testing.T) {
	for _, b := range []Battery{{Name: "a", Kind: "code", Requires: []string{"a"}}, {Name: "a", Kind: "code", Conflicts: []string{"a"}}} {
		if _, err := Resolve([]Battery{b}, []string{"a"}); err == nil {
			t.Fatal(b)
		}
	}
}
