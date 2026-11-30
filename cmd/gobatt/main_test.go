package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gobatt/gobatt/internal/catalog"
)

func TestCLI(t *testing.T) {
	for _, tc := range []struct {
		args string
		code int
		want string
	}{{"list", 0, "auth-password"}, {"version", 0, catalog.Version}, {"", 2, "usage"}, {"bad", 2, "unknown"}, {"help", 0, "prefetch"}, {"list stray", 2, "unexpected"}} {
		var out bytes.Buffer
		if got := run(t.Context(), append(strings.Fields(tc.args), "--json"), &out, &out); got != tc.code {
			t.Fatalf("%q exit %d", tc.args, got)
		}
		var r result
		if err := json.Unmarshal(out.Bytes(), &r); err != nil || !strings.Contains(r.Summary, tc.want) || r.Code != tc.code {
			t.Fatalf("%q: %s", tc.args, &out)
		}
	}
	var out bytes.Buffer
	if run(t.Context(), []string{"version"}, &out, &out) != 0 || !strings.Contains(out.String(), "lockset") {
		t.Fatal(&out)
	}
}

func TestActionableCommandErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range []string{"", "bogus", "new", "list unknown", "show unknown", "add", "remove", "doctor extra", "check extra", "prefetch extra", "upgrade --bad", "help extra", "version extra", "add jobs", "remove jobs", "check", "doctor", "upgrade"} {
		var out, diagnostics bytes.Buffer
		code := run(t.Context(), strings.Fields(args), &out, &diagnostics)
		lines := strings.Split(strings.TrimSpace(diagnostics.String()), "\n")
		if code != 2 || out.Len() != 0 || len(lines) > 3 {
			t.Fatalf("%q exit %d stdout=%q stderr=%q", args, code, out.String(), diagnostics.String())
		}
		for _, line := range lines {
			if !strings.Contains(line, "`") {
				t.Fatalf("%q has no actionable error: %q", args, line)
			}
		}
		if args == "add jobs" && !strings.Contains(diagnostics.String(), "no gobatt.toml") {
			t.Fatal(&diagnostics)
		}
	}
}
