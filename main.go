package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var httpClient = &http.Client{Timeout: 10 * time.Second}

type EchoIn struct {
	Text string `json:"text" jsonschema:"the text to echo back"`
}

type EchoOut struct {
	Echo string `json:"echo"`
}

func echo(ctx context.Context, req *mcp.CallToolRequest, in EchoIn) (*mcp.CallToolResult, EchoOut, error) {
	return nil, EchoOut{Echo: in.Text}, nil
}

type SearchIn struct {
	Query      string `json:"query" jsonschema:"what to search the web for"`
	MaxResults int    `json:"max_results,omitempty" jsonschema:"how many results to return (default 5, max 10)"`
}

type SearchResult struct {
	Title   string `json:"title" jsonschema:"title of the result"`
	URL     string `json:"url" jsonschema:"result's url"`
	Snippet string `json:"snippet,omitempty" jsonschema:"a text preview of the result"`
}

type SearchOut struct {
	Results []SearchResult `json:"results"`
}

type searxngResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
}

type searxngResponse struct {
	Results []searxngResult `json:"results"`
}

func search(ctx context.Context, req *mcp.CallToolRequest, in SearchIn) (*mcp.CallToolResult, SearchOut, error) {
	// Validate: empty query → return an error the model can understand.
	query := strings.TrimSpace(in.Query)
	if query == "" {
		return nil, SearchOut{}, fmt.Errorf("query must not be empty")
	}

	limit := in.MaxResults
	if limit < 1 {
		limit = 5
	}
	if limit > 10 {
		limit = 10
	}
	// Build the URL
	base := os.Getenv("SEARXNG_URL")
	if base == "" {
		base = "http://127.0.0.1:8888"
	}
	base = strings.TrimSuffix(base, "/")
	params := url.Values{}
	params.Set("q", query)
	params.Set("format", "json")
	searchURL := base + "/search?" + params.Encode()

	// Make the request with ctx

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, SearchOut{}, fmt.Errorf("request cannot be built, check SEARXNG_URL: %w", err)
	}

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, SearchOut{}, fmt.Errorf("searxng cannot be reached, try again: %w", err)
	}

	// Check the status code; close the body when done.
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, SearchOut{}, fmt.Errorf("searxng returned status %d", resp.StatusCode)
	}

	// Decode the body into a searxngResponse
	var data searxngResponse
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return nil, SearchOut{}, fmt.Errorf("error decoding searxng response: %w", err)
	}
	// Loop over the results up to n to build SearchResults.
	n := min(limit, len(data.Results))
	results := make([]SearchResult, 0, n)

	for _, r := range data.Results[:n] {
		// r is one searxngResult, on each pass through the loop
		results = append(results, SearchResult{
			Title:   r.Title,
			URL:     r.URL,
			Snippet: r.Content,
		})

	}

	return nil, SearchOut{Results: results}, nil
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{Name: "socrates-tools", Version: "v0.1.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "echo",
		Description: "Returns the given text unchanged for testing.",
	}, echo)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search",
		Description: "Searches the web for when you do not know information or would like to verify. Returns titles, URLs, and short snippets. If you needs full page, fetch URL.",
	}, search)

	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil)
	log.Println("socrates-tools listening on 127.0.0.1:8090")
	log.Fatal(http.ListenAndServe("127.0.0.1:8090", handler))
}
