package catalog

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

func TestRelease(t *testing.T) {
	l, err := Lock(Current)
	if err != nil || l.Go == "" || l.Modules["github.com/jackc/pgx/v5"] == "" {
		t.Fatalf("lockset: %v", err)
	}
	entries, err := List()
	if err != nil || len(entries) < 20 {
		t.Fatalf("catalog: %v, %d", err, len(entries))
	}
	order, err := Resolve(entries, []string{"auth-password", "retrieval"})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, b := range order {
		names = append(names, b.Name)
	}
	if !slices.Equal(names, []string{"jobs", "mail", "auth-password", "ai", "vector", "retrieval"}) {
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

func TestRecipeInventory(t *testing.T) {
	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	lock, err := Lock(Current)
	if err != nil {
		t.Fatal(err)
	}
	files, err := Render("example.test/catalog", "catalog", Current, nil)
	if err != nil {
		t.Fatal(err)
	}
	var code, recipes, hold int
	for _, b := range entries {
		if _, err := Files.ReadFile("batteries/" + b.Name + "/curation.md"); err != nil {
			t.Fatal(err)
		}
		for _, m := range slices.Concat(b.Modules, b.Escalations) {
			if lock.Modules[m] == "" {
				t.Fatalf("%s missing pin for %s", b.Name, m)
			}
		}
		if len(b.Escalations) > 0 && b.Kind != "recipe-only" {
			t.Fatalf("%s: only recipe-only entries declare escalations", b.Name)
		}
		switch b.Kind {
		case "code":
			code++
			if b.Scaling == "" {
				t.Fatalf("%s declares no multi-instance behaviour", b.Name)
			}
		case "hold":
			hold++
		case "recipe-only":
			recipes++
			p := ".agents/skills/gobatt/recipes/" + b.Name + "/extend.md"
			if len(files[p]) == 0 || bytes.Count(files[p], []byte("\n")) > 60 {
				t.Fatal(p)
			}
		default:
			t.Fatal(b.Kind)
		}
	}
	if code != 11 || recipes != 18 || hold != 1 {
		t.Fatalf("%d code, %d recipe-only, %d hold", code, recipes, hold)
	}
}

func TestStandaloneMail(t *testing.T) {
	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	order, err := Resolve(entries, []string{"mail"})
	if err != nil || len(order) != 1 {
		t.Fatalf("mail closure: %v %v", order, err)
	}
}

func TestPublishedLocksetRoundTrip(t *testing.T) {
	for _, id := range []string{"2026.10.0", "2026.11.5"} {
		t.Run(id, func(t *testing.T) {
			original, err := Files.ReadFile("locksets/" + id + ".json")
			if err != nil {
				t.Fatal(err)
			}
			lock, err := Lock(id)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(lock)
			if err != nil {
				t.Fatal(err)
			}
			var before, after map[string]any
			if err := json.Unmarshal(original, &before); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(encoded, &after); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, after) {
				t.Fatal("published lockset keys or values changed on round trip")
			}
		})
	}
}
