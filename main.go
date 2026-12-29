package main

import (
	"context"
	"log"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type EchoIn struct {
	Text string `json:"text" jsonschema:"the text to echo back"`
}

type EchoOut struct {
	Echo string `json:"echo"`
}

func echo(ctx context.Context, req *mcp.CallToolRequest, in EchoIn) (*mcp.CallToolResult, EchoOut, error) {
	return nil, EchoOut{Echo: in.Text}, nil
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{Name: "socrates-tools", Version: "v0.1.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:		"echo",
		Description:	"Returns the given text unchanged for testing.",
	}, echo)

	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil)
	log.Println("socrates-tools listening on 127.0.0.1:8090")
	log.Fatal(http.ListenAndServe("127.0.0.1:8090", handler))
}
