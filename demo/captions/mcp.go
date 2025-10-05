package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

var mcpClient *client.Client

func initMCP(ctx context.Context) {
	var err error

	fmt.Println("Initializing HTTP client...")
	httpTransport, err := transport.NewStreamableHTTP("http://localhost:9090/mcp")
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
		Name:    "Testing captions",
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

	// List available tools if the server supports them
	if serverInfo.Capabilities.Tools != nil {
		fmt.Println("Fetching available tools...")
		toolsRequest := mcp.ListToolsRequest{}
		toolsResult, err := mcpClient.ListTools(ctx, toolsRequest)
		if err != nil {
			log.Fatalf("Failed to list tools: %v", err)
		}
		fmt.Printf("Server has %d tools available\n", len(toolsResult.Tools))
		for i, tool := range toolsResult.Tools {
			fmt.Printf("  %d. %s - %s\n", i+1, tool.Name, tool.Description)
		}
	}

	// List available resources if the server supports them
	if serverInfo.Capabilities.Resources != nil {
		fmt.Println("Fetching available resources...")
		resourcesRequest := mcp.ListResourcesRequest{}
		resourcesResult, err := mcpClient.ListResources(ctx, resourcesRequest)
		if err != nil {
			log.Fatalf("Failed to list resources: %v", err)
		}
		fmt.Printf("Server has %d resources available\n", len(resourcesResult.Resources))
		for i, resource := range resourcesResult.Resources {
			fmt.Printf("  %d. %s - %s\n", i+1, resource.URI, resource.Name)
		}
	}
}

func closeMCP() {
	mcpClient.Close()
}

func checkForSomethingToSay() error {
	var readReq mcp.ReadResourceRequest
	readReq.Params.URI = "datastore://processors/captions/caption"
	readResult, err := mcpClient.ReadResource(context.Background(), readReq)
	if err != nil {
		log.Fatalf("Failed to get resources: %v", err)
	}
	if len(readResult.Contents) != 1 {
		log.Fatalf("Expected 1 content, got %d", len(readResult.Contents))
	}
	textContent, ok := readResult.Contents[0].(mcp.TextResourceContents)
	if !ok {
		log.Fatalf("Expected TextResourceContents, got %T", readResult.Contents[0])
	}

	fmt.Println(textContent.Text)

	return nil
}
