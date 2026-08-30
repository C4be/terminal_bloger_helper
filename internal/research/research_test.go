package research

import (
	"io"
	"net"
	"net/http"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func TestParseSearchResults(t *testing.T) {
	t.Parallel()

	root, err := html.Parse(strings.NewReader(`
<html><body><div class="result results_links">
  <a class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fexample.com%2Farticle">Example title</a>
  <a class="result__snippet">Useful <b>snippet</b></a>
</div></body></html>`))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}

	results := parseSearchResults(root, 5)
	if len(results) != 1 {
		t.Fatalf("results = %d, want 1", len(results))
	}
	if results[0].URL != "https://example.com/article" || results[0].Title != "Example title" || results[0].Snippet != "Useful snippet" {
		t.Errorf("unexpected result: %+v", results[0])
	}
}

func TestExtractDocumentSkipsPageChrome(t *testing.T) {
	t.Parallel()

	root, err := html.Parse(strings.NewReader(`
<html><head><title>Article</title><style>hidden</style></head><body>
<nav>navigation</nav><main><h1>Heading</h1><p>Readable text.</p><script>bad()</script></main>
</body></html>`))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}

	title, text := extractDocument(root)
	if title != "Article" {
		t.Errorf("title = %q", title)
	}
	if text != "Heading Readable text." {
		t.Errorf("text = %q", text)
	}
}

func TestExtractURLs(t *testing.T) {
	t.Parallel()

	got := ExtractURLs("read https://example.com/a, then https://example.com/a", "https://example.org/b.")
	if len(got) != 2 || got[0] != "https://example.com/a" || got[1] != "https://example.org/b" {
		t.Errorf("URLs = %v", got)
	}
}

func TestPrivateIPsAreRejected(t *testing.T) {
	t.Parallel()

	for _, address := range []string{"127.0.0.1", "10.0.0.1", "::1"} {
		if isPublicIP(net.ParseIP(address)) {
			t.Errorf("%s unexpectedly considered public", address)
		}
	}
}

func TestGatherReportsSearchProgress(t *testing.T) {
	t.Parallel()

	fixture := `<html><body><div class="result"><a class="result__a" href="https://example.com/article">Article</a><span class="result__snippet">Snippet</span></div></body></html>`
	client := NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Header: make(http.Header), Body: io.NopCloser(strings.NewReader(fixture))}, nil
	})})
	client.searchURL = "https://search.test/html/"
	client.maxPages = 0
	var progress []string
	report := client.Gather(t.Context(), []string{"first query", "second query"}, nil, func(message string) {
		progress = append(progress, message)
	})

	if report.QueriesAttempted != 2 || report.QueriesSucceeded != 2 || report.SearchResults != 1 {
		t.Errorf("unexpected report: %+v", report)
	}
	if len(progress) < 5 || !strings.Contains(progress[len(progress)-1], "Исследование завершено") {
		t.Errorf("unexpected progress: %v", progress)
	}
	if !strings.Contains(report.Material, "Поисковых запросов: 2") {
		t.Errorf("material does not contain summary: %s", report.Material)
	}
}

func TestExtractDocumentUsesMetaDescription(t *testing.T) {
	t.Parallel()

	root, err := html.Parse(strings.NewReader(`<html><head><title>Video</title><meta property="og:description" content="Useful video details"></head><body></body></html>`))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	_, text := extractDocument(root)
	if text != "Useful video details" {
		t.Errorf("text = %q", text)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}
