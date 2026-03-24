package main

import (
	"context"
	"fmt"
	"log"

	"github.com/OryaHub/orya-mcp/dto"
	"github.com/OryaHub/orya-mcp/pkg"
	"github.com/OryaHub/orya-mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func CallInstallerK8s(ctx context.Context, req *mcp.CallToolRequest, input dto.InputK8s) (*mcp.CallToolResult, dto.Output, error) {
	if err := pkg.ValidateInputK8s(input); err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: err.Error(),
				},
			},
		}, dto.Output{}, err
	}

	k8sService := services.NewK8sService()
	output, err := k8sService.Install(input)
	if err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: fmt.Sprintf("Failed to install Orya agent on Kubernetes: %v", err),
				},
			},
		}, dto.Output{}, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Installing success with output -> %s", output.Result),
			},
		},
	}, output, nil

}

func main() {
	// Create a server with a single tool.
	server := mcp.NewServer(&mcp.Implementation{Name: "orya", Version: "v1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "orya-installer-k8s", Description: "installer for orya agent on Kubernetes"}, CallInstallerK8s)
	// Run the server over stdin/stdout, until the client disconnects.
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
