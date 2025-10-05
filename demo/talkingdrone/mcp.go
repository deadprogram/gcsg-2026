package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

var mcpClient *client.Client

func initMCP(ctx context.Context) {
	if mcpConnected {
		return
	}

	var err error

	fmt.Println("Initializing HTTP client...")
	httpTransport, err := transport.NewStreamableHTTP(*wasmVisionURL)
	if err != nil {
		log.Fatalf("Failed to create HTTP transport: %v", err)
	}

	mcpClient = client.NewClient(httpTransport)

	mcpClient.OnNotification(func(notification mcp.JSONRPCNotification) {
		fmt.Printf("Received notification: %s\n", notification.Method)
	})

	fmt.Println("Initializing client...")
	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name:    "Talking Drone",
		Version: "1.0.0",
	}
	initRequest.Params.Capabilities = mcp.ClientCapabilities{}

	serverInfo, err := mcpClient.Initialize(ctx, initRequest)
	if err != nil {
		log.Fatalf("Failed to initialize: %v", err)
	}

	// Display server information
	fmt.Printf("Connected to server: %s (version %s)\n",
		serverInfo.ServerInfo.Name,
		serverInfo.ServerInfo.Version)
	fmt.Printf("Server capabilities: %+v\n", serverInfo.Capabilities)

	// Perform health check using ping
	fmt.Println("Performing health check...")
	if err := mcpClient.Ping(ctx); err != nil {
		log.Fatalf("Health check failed: %v", err)
	}
	fmt.Println("Server is alive and responding")

	mcpConnected = true
}

func closeMCP() {
	mcpClient.Close()
}

func checkForSomethingToSay() error {
	if !mcpConnected {
		return nil
	}

	var readReq mcp.ReadResourceRequest
	readReq.Params.URI = "datastore://processors/captions/caption"
	readResult, err := mcpClient.ReadResource(context.Background(), readReq)
	if err != nil {
		return err
	}
	if len(readResult.Contents) != 1 {
		return fmt.Errorf("Expected 1 content, got %d", len(readResult.Contents))
	}
	textContent, ok := readResult.Contents[0].(mcp.TextResourceContents)
	if !ok {
		return fmt.Errorf("Expected TextResourceContents, got %T", readResult.Contents[0])
	}

	caption, err := parseCaption(textContent.Text)
	if err != nil {
		return fmt.Errorf("could not parse caption: %w", err)
	}

	if *speak {
		Comment(caption)
	}

	return nil
}

func parseCaption(data string) (string, error) {
	var payload interface{}
	if err := json.Unmarshal([]byte(data), &payload); err != nil {
		return "", err
	}

	m := payload.(map[string]interface{})
	v, ok := m["caption"]
	if !ok {
		return "", errors.New("no caption in payload")
	}

	return v.(string), nil
}
