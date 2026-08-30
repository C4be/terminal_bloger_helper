package llm

import "testing"

func TestNormalizeBaseURL(t *testing.T) {
	t.Parallel()

	got, err := NormalizeBaseURL("https://example.com/v1/")
	if err != nil {
		t.Fatalf("normalize URL: %v", err)
	}
	if got != "https://example.com/v1" {
		t.Errorf("URL = %q", got)
	}

	for _, invalid := range []string{"example.com", "file:///tmp/socket", "https://user:pass@example.com", "https://example.com?v=1"} {
		if _, err := NormalizeBaseURL(invalid); err == nil {
			t.Errorf("NormalizeBaseURL(%q) unexpectedly succeeded", invalid)
		}
	}
}
