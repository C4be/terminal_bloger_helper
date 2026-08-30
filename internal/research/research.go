// Package research performs bounded web search and readable-page extraction.
package research

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/temoto/robotstxt"
	"golang.org/x/net/html"
)

const (
	defaultSearchURL  = "https://html.duckduckgo.com/html/"
	defaultUserAgent  = "terminal-bloger-helper/0.1"
	maxSearchBody     = 2 << 20
	maxRobotsBody     = 128 << 10
	defaultPageBytes  = 512 << 10
	defaultTextRunes  = 4_000
	defaultMaxResults = 10
	defaultMaxTotal   = 30
	defaultMaxPages   = 8
)

var urlPattern = regexp.MustCompile(`https?://[^\s<>()\[\]{}"']+`)

// Result is one search-engine result.
type Result struct {
	Title   string
	URL     string
	Snippet string
}

// Document contains bounded readable text extracted from one page.
type Document struct {
	Title string
	URL   string
	Text  string
}

// Report summarizes the observable research work and contains material for
// the language model.
type Report struct {
	Material         string
	QueriesAttempted int
	QueriesSucceeded int
	SearchResults    int
	PagesAttempted   int
	PagesParsed      int
	Failures         int
}

// ProgressFunc receives user-facing progress messages. It may be nil.
type ProgressFunc func(message string)

// Client searches DuckDuckGo's HTML endpoint and fetches public pages.
type Client struct {
	httpClient *http.Client
	searchURL  string
	userAgent  string
	maxResults int
	maxTotal   int
	maxPages   int
	maxBytes   int64
	maxRunes   int
}

// NewClient creates a bounded research client.
func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}

	return &Client{
		httpClient: httpClient,
		searchURL:  defaultSearchURL,
		userAgent:  defaultUserAgent,
		maxResults: defaultMaxResults,
		maxTotal:   defaultMaxTotal,
		maxPages:   defaultMaxPages,
		maxBytes:   defaultPageBytes,
		maxRunes:   defaultTextRunes,
	}
}

// ExtractURLs finds explicit HTTP(S) links in user input.
func ExtractURLs(values ...string) []string {
	seen := make(map[string]struct{})
	var links []string
	for _, value := range values {
		for _, match := range urlPattern.FindAllString(value, -1) {
			match = strings.TrimRight(match, ".,;:!?)]}")
			if _, ok := seen[match]; ok {
				continue
			}
			seen[match] = struct{}{}
			links = append(links, match)
		}
	}
	return links
}

// Gather runs multiple searches, fetches a balanced selection of explicit and
// discovered pages, and returns source-labelled text for an LLM prompt.
func (c *Client) Gather(ctx context.Context, queries []string, explicitURLs []string, progress ProgressFunc) Report {
	report := Report{}
	var notes []string
	var results []Result
	var resultGroups [][]Result
	seenResults := make(map[string]struct{})
	for _, query := range queries {
		query = strings.TrimSpace(query)
		if query == "" {
			continue
		}
		report.QueriesAttempted++
		notify(progress, fmt.Sprintf("Поиск %d: %s", report.QueriesAttempted, query))
		found, err := c.Search(ctx, query)
		if err != nil {
			notes = append(notes, fmt.Sprintf("Поиск %q недоступен: %v", query, err))
			notify(progress, fmt.Sprintf("Поиск %d завершился ошибкой: %v", report.QueriesAttempted, err))
			resultGroups = append(resultGroups, nil)
			continue
		}
		report.QueriesSucceeded++
		group := make([]Result, 0, len(found))
		for _, result := range found {
			if _, exists := seenResults[result.URL]; exists {
				continue
			}
			seenResults[result.URL] = struct{}{}
			group = append(group, result)
			if len(results) < c.maxTotal {
				results = append(results, result)
			}
		}
		resultGroups = append(resultGroups, group)
		notify(progress, fmt.Sprintf("Поиск %d: найдено %d новых ссылок", report.QueriesAttempted, len(group)))
	}
	report.SearchResults = len(results)

	pageURLs := deduplicateURLs(explicitURLs)
	for round := 0; len(pageURLs) < c.maxPages; round++ {
		added := false
		for _, group := range resultGroups {
			if round >= len(group) {
				continue
			}
			pageURLs = appendUnique(pageURLs, group[round].URL)
			added = true
			if len(pageURLs) >= c.maxPages {
				break
			}
		}
		if !added {
			break
		}
	}
	if len(pageURLs) > c.maxPages {
		pageURLs = pageURLs[:c.maxPages]
	}
	report.PagesAttempted = len(pageURLs)

	documents := make(map[string]Document, len(pageURLs))
	type fetched struct {
		link     string
		document Document
		err      error
	}
	fetchedPages := make(chan fetched, len(pageURLs))
	for index, link := range pageURLs {
		notify(progress, fmt.Sprintf("Читаю сайт %d/%d: %s", index+1, len(pageURLs), link))
		go func(link string) {
			document, err := c.Fetch(ctx, link)
			fetchedPages <- fetched{link: link, document: document, err: err}
		}(link)
	}
	for range pageURLs {
		page := <-fetchedPages
		if page.err != nil {
			notes = append(notes, fmt.Sprintf("Не удалось прочитать %s: %v", page.link, page.err))
			notify(progress, fmt.Sprintf("Не удалось распарсить: %s (%v)", page.link, page.err))
			continue
		}
		documents[page.link] = page.document
		report.PagesParsed++
		notify(progress, "Успешно распарсен: "+page.link)
	}
	sort.Strings(notes)
	report.Failures = len(notes)

	var output strings.Builder
	fmt.Fprintf(
		&output,
		"## Отчёт о сборе данных\n\nПоисковых запросов: %d; успешных: %d; уникальных результатов: %d; страниц проверено: %d; успешно извлечено: %d.\n\n",
		report.QueriesAttempted,
		report.QueriesSucceeded,
		report.SearchResults,
		report.PagesAttempted,
		report.PagesParsed,
	)
	if len(results) > 0 {
		output.WriteString("## Результаты поиска DuckDuckGo\n\n")
		for i, result := range results {
			fmt.Fprintf(&output, "%d. [%s](%s)\n", i+1, nonEmpty(result.Title, result.URL), result.URL)
			if result.Snippet != "" {
				fmt.Fprintf(&output, "   Краткое описание: %s\n", result.Snippet)
			}
		}
		output.WriteString("\n")
	}

	if len(documents) > 0 {
		output.WriteString("## Извлечённый текст источников\n\n")
		ordered := make([]string, 0, len(documents))
		for link := range documents {
			ordered = append(ordered, link)
		}
		sort.Strings(ordered)
		for _, link := range ordered {
			document := documents[link]
			fmt.Fprintf(&output, "### %s\n\nURL: %s\n\n%s\n\n", nonEmpty(document.Title, link), link, document.Text)
		}
	}

	if len(notes) > 0 {
		output.WriteString("## Ограничения исследования\n\n")
		for _, note := range notes {
			fmt.Fprintf(&output, "- %s\n", note)
		}
	}
	if len(results) == 0 && len(documents) == 0 {
		output.WriteString("Доступные веб-источники не были предоставлены или найдены. Не утверждай, что веб-исследование выполнено.\n")
	}

	report.Material = strings.TrimSpace(output.String())
	notify(progress, fmt.Sprintf("Исследование завершено: найдено %d ссылок, успешно распарсено %d из %d страниц", report.SearchResults, report.PagesParsed, report.PagesAttempted))
	return report
}

func notify(progress ProgressFunc, message string) {
	if progress != nil {
		progress(message)
	}
}

// Search queries DuckDuckGo's HTML endpoint.
func (c *Client) Search(ctx context.Context, query string) ([]Result, error) {
	endpoint, err := url.Parse(c.searchURL)
	if err != nil {
		return nil, fmt.Errorf("parse search endpoint: %w", err)
	}
	parameters := endpoint.Query()
	parameters.Set("q", query)
	endpoint.RawQuery = parameters.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create search request: %w", err)
	}
	request.Header.Set("User-Agent", c.userAgent)
	request.Header.Set("Accept", "text/html")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("request DuckDuckGo: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("DuckDuckGo returned %s", response.Status)
	}

	root, err := html.Parse(io.LimitReader(response.Body, maxSearchBody))
	if err != nil {
		return nil, fmt.Errorf("parse DuckDuckGo response: %w", err)
	}
	results := parseSearchResults(root, c.maxResults)
	if len(results) == 0 {
		return nil, fmt.Errorf("DuckDuckGo response contained no parseable results")
	}

	return results, nil
}

// Fetch extracts readable text from one public HTTP(S) page.
func (c *Client) Fetch(ctx context.Context, rawURL string) (Document, error) {
	parsed, err := validatePublicURL(ctx, rawURL)
	if err != nil {
		return Document{}, err
	}
	allowed, err := c.allowedByRobots(ctx, parsed)
	if err != nil {
		return Document{}, err
	}
	if !allowed {
		return Document{}, fmt.Errorf("blocked by robots.txt")
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return Document{}, fmt.Errorf("create page request: %w", err)
	}
	request.Header.Set("User-Agent", c.userAgent)
	request.Header.Set("Accept", "text/html,text/plain;q=0.9")

	response, err := c.safeClient().Do(request)
	if err != nil {
		return Document{}, fmt.Errorf("fetch page: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return Document{}, fmt.Errorf("page returned %s", response.Status)
	}

	contentType := response.Header.Get("Content-Type")
	limited := io.LimitReader(response.Body, c.maxBytes)
	if strings.Contains(contentType, "text/plain") {
		body, err := io.ReadAll(limited)
		if err != nil {
			return Document{}, fmt.Errorf("read text page: %w", err)
		}
		return Document{URL: parsed.String(), Text: limitRunes(normalizeSpace(string(body)), c.maxRunes)}, nil
	}
	if contentType != "" && !strings.Contains(contentType, "text/html") && !strings.Contains(contentType, "application/xhtml") {
		return Document{}, fmt.Errorf("unsupported content type %q", contentType)
	}

	root, err := html.Parse(limited)
	if err != nil {
		return Document{}, fmt.Errorf("parse page HTML: %w", err)
	}
	title, text := extractDocument(root)
	text = limitRunes(text, c.maxRunes)
	if text == "" {
		return Document{}, fmt.Errorf("page contains no readable text")
	}

	return Document{Title: title, URL: parsed.String(), Text: text}, nil
}

func (c *Client) allowedByRobots(ctx context.Context, pageURL *url.URL) (bool, error) {
	robotsURL := *pageURL
	robotsURL.Path = "/robots.txt"
	robotsURL.RawQuery = ""
	robotsURL.Fragment = ""

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, robotsURL.String(), nil)
	if err != nil {
		return false, fmt.Errorf("create robots.txt request: %w", err)
	}
	request.Header.Set("User-Agent", c.userAgent)
	response, err := c.safeClient().Do(request)
	if err != nil {
		return true, nil
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxRobotsBody))
	if err != nil {
		return false, fmt.Errorf("read robots.txt: %w", err)
	}
	robots, err := robotstxt.FromStatusAndBytes(response.StatusCode, body)
	if err != nil {
		return false, fmt.Errorf("parse robots.txt: %w", err)
	}

	return robots.TestAgent(pageURL.RequestURI(), c.userAgent), nil
}

func (c *Client) safeClient() *http.Client {
	client := *c.httpClient
	client.CheckRedirect = func(request *http.Request, previous []*http.Request) error {
		if len(previous) >= 5 {
			return errors.New("too many redirects")
		}
		_, err := validatePublicURL(request.Context(), request.URL.String())
		return err
	}
	return &client
}

func validatePublicURL(ctx context.Context, rawURL string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("unsupported URL scheme %q", parsed.Scheme)
	}
	if parsed.Hostname() == "" || parsed.User != nil {
		return nil, fmt.Errorf("URL must contain a public host and no credentials")
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return nil, fmt.Errorf("local addresses are not allowed")
	}

	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("resolve host %q: %w", host, err)
	}
	if len(addresses) == 0 {
		return nil, fmt.Errorf("host %q has no IP addresses", host)
	}
	for _, address := range addresses {
		if !isPublicIP(address.IP) {
			return nil, fmt.Errorf("host %q resolves to a non-public address", host)
		}
	}

	return parsed, nil
}

func isPublicIP(ip net.IP) bool {
	return ip != nil && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() &&
		!ip.IsLinkLocalMulticast() && !ip.IsUnspecified() && !ip.IsMulticast()
}

func parseSearchResults(root *html.Node, limit int) []Result {
	var results []Result
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if len(results) >= limit {
			return
		}
		if node.Type == html.ElementNode && hasClass(node, "result") {
			anchor := findDescendant(node, "a", "result__a")
			if anchor != nil {
				link := attribute(anchor, "href")
				link = unwrapDuckDuckGoURL(link)
				if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
					snippetNode := findDescendant(node, "", "result__snippet")
					results = append(results, Result{
						Title:   normalizeSpace(nodeText(anchor)),
						URL:     link,
						Snippet: normalizeSpace(nodeText(snippetNode)),
					})
				}
			}
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(root)
	return results
}

func unwrapDuckDuckGoURL(link string) string {
	parsed, err := url.Parse(link)
	if err != nil {
		return link
	}
	if target := parsed.Query().Get("uddg"); target != "" {
		return target
	}
	return link
}

func extractDocument(root *html.Node) (string, string) {
	titleNode := findDescendant(root, "title", "")
	title := normalizeSpace(nodeText(titleNode))
	description := metaDescription(root)
	body := findDescendant(root, "main", "")
	if body == nil {
		body = findDescendant(root, "article", "")
	}
	if body == nil {
		body = findDescendant(root, "body", "")
	}
	if body == nil {
		body = root
	}

	var parts []string
	var walk func(*html.Node, bool)
	walk = func(node *html.Node, skip bool) {
		if node == nil {
			return
		}
		if node.Type == html.ElementNode {
			switch node.Data {
			case "script", "style", "noscript", "svg", "nav", "footer", "form":
				skip = true
			}
		}
		if node.Type == html.TextNode && !skip {
			if text := normalizeSpace(node.Data); text != "" {
				parts = append(parts, text)
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child, skip)
		}
	}
	walk(body, false)

	text := normalizeSpace(strings.Join(parts, " "))
	if description != "" && !strings.Contains(text, description) {
		text = normalizeSpace(description + " " + text)
	}
	return title, text
}

func metaDescription(root *html.Node) string {
	var description string
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node == nil || description != "" {
			return
		}
		if node.Type == html.ElementNode && node.Data == "meta" {
			key := strings.ToLower(nonEmpty(attribute(node, "name"), attribute(node, "property")))
			if key == "description" || key == "og:description" || key == "twitter:description" {
				description = normalizeSpace(attribute(node, "content"))
				return
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(root)
	return description
}

func findDescendant(node *html.Node, tag, class string) *html.Node {
	if node == nil {
		return nil
	}
	if node.Type == html.ElementNode && (tag == "" || node.Data == tag) && (class == "" || hasClass(node, class)) {
		return node
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if found := findDescendant(child, tag, class); found != nil {
			return found
		}
	}
	return nil
}

func hasClass(node *html.Node, class string) bool {
	for _, value := range strings.Fields(attribute(node, "class")) {
		if value == class {
			return true
		}
	}
	return false
}

func attribute(node *html.Node, key string) string {
	if node == nil {
		return ""
	}
	for _, item := range node.Attr {
		if item.Key == key {
			return item.Val
		}
	}
	return ""
}

func nodeText(node *html.Node) string {
	if node == nil {
		return ""
	}
	var output strings.Builder
	var walk func(*html.Node)
	walk = func(current *html.Node) {
		if current.Type == html.TextNode {
			output.WriteString(current.Data)
			output.WriteByte(' ')
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(node)
	return output.String()
}

func normalizeSpace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func limitRunes(value string, maximum int) string {
	runes := []rune(value)
	if len(runes) <= maximum {
		return value
	}
	return string(runes[:maximum]) + "…"
}

func deduplicateURLs(values []string) []string {
	var output []string
	for _, value := range values {
		output = appendUnique(output, value)
	}
	return output
}

func appendUnique(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func nonEmpty(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
