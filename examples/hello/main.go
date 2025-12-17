// Package main demonstrates a simple Relicta plugin.
//
// This is a minimal example showing how to create a plugin using the SDK.
// Run with: go build -o hello && relicta plugin install ./hello
package main

import (
	"context"
	"fmt"

	"github.com/relicta-tech/relicta-plugin-sdk/helpers"
	"github.com/relicta-tech/relicta-plugin-sdk/plugin"
)

func main() {
	plugin.Serve(&HelloPlugin{})
}

// HelloPlugin is a simple example plugin.
type HelloPlugin struct{}

// GetInfo returns plugin metadata.
func (p *HelloPlugin) GetInfo() plugin.Info {
	return plugin.Info{
		Name:        "hello",
		Version:     "1.0.0",
		Description: "A simple example plugin that prints hello",
		Author:      "Your Name",
		Hooks: []plugin.Hook{
			plugin.HookPostPublish,
			plugin.HookOnSuccess,
		},
		ConfigSchema: `{
			"type": "object",
			"properties": {
				"greeting": {
					"type": "string",
					"description": "Custom greeting message",
					"default": "Hello"
				},
				"name": {
					"type": "string",
					"description": "Name to greet"
				}
			}
		}`,
	}
}

// Execute runs the plugin for a given hook.
func (p *HelloPlugin) Execute(ctx context.Context, req plugin.ExecuteRequest) (*plugin.ExecuteResponse, error) {
	// Parse configuration using helpers
	cfg := helpers.NewConfigParser(req.Config)
	greeting := cfg.GetString("greeting", "", "Hello")
	name := cfg.GetString("name", "", "World")

	switch req.Hook {
	case plugin.HookPostPublish:
		msg := fmt.Sprintf("%s, %s! Released version %s", greeting, name, req.Context.Version)
		return &plugin.ExecuteResponse{
			Success: true,
			Message: msg,
			Outputs: map[string]any{
				"greeted": true,
			},
		}, nil

	case plugin.HookOnSuccess:
		return &plugin.ExecuteResponse{
			Success: true,
			Message: "Release completed successfully!",
		}, nil

	default:
		return &plugin.ExecuteResponse{
			Success: true,
			Message: fmt.Sprintf("Hook %s not handled", req.Hook),
		}, nil
	}
}

// Validate validates the plugin configuration.
func (p *HelloPlugin) Validate(ctx context.Context, config map[string]any) (*plugin.ValidateResponse, error) {
	// Use the validation builder for clean validation
	v := helpers.NewValidationBuilder()

	// Name is optional, but if provided must not be empty
	if name, ok := config["name"]; ok {
		if s, ok := name.(string); ok && s == "" {
			v.AddError("name", "name cannot be empty string")
		}
	}

	return v.Build(), nil
}
