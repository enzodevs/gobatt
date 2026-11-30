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
		if got := run(t.Context(), append(strings.Fields(tc.args), "--json"), &out); got != tc.code {
			t.Fatalf("%q exit %d", tc.args, got)
		}
		var r result
		if err := json.Unmarshal(out.Bytes(), &r); err != nil || !strings.Contains(r.Summary, tc.want) || r.Code != tc.code {
			t.Fatalf("%q: %s", tc.args, &out)
		}
	}
	var out bytes.Buffer
	if run(t.Context(), []string{"version"}, &out) != 0 || !strings.Contains(out.String(), "lockset") {
		t.Fatal(&out)
	}
}
