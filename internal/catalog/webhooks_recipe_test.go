package catalog

import (
	"strings"
	"testing"
)

func TestTenantSigningSecretRecipe(t *testing.T) {
	body, err := Files.ReadFile("batteries/webhooks/recipes/inbox.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range []string{"encrypted at rest", "secret-manager references", "never log"} {
		if !strings.Contains(string(body), rule) {
			t.Errorf("tenant signing secret guidance missing: %s", rule)
		}
	}
}
