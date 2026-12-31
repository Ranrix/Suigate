package service

import (
	"strings"
	"testing"
)

func TestValidateAIModel(t *testing.T) {
	tests := []struct {
		name        string
		modelID     string
		displayName string
		wantID      string
		wantName    string
		wantError   bool
	}{
		{name: "trims fields and defaults display name", modelID: " chat-pro ", displayName: " ", wantID: "chat-pro", wantName: "chat-pro"},
		{name: "keeps display name", modelID: "chat-pro", displayName: " Chat Pro ", wantID: "chat-pro", wantName: "Chat Pro"},
		{name: "rejects blank model ID", modelID: "   ", wantError: true},
		{name: "rejects model ID over limit", modelID: strings.Repeat("x", 161), wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotID, gotName, _, err := validateAIModel(tt.modelID, tt.displayName, " description ")
			if (err != nil) != tt.wantError {
				t.Fatalf("validateAIModel() error = %v, wantError %v", err, tt.wantError)
			}
			if tt.wantError {
				return
			}
			if gotID != tt.wantID || gotName != tt.wantName {
				t.Fatalf("validateAIModel() = (%q, %q), want (%q, %q)", gotID, gotName, tt.wantID, tt.wantName)
			}
		})
	}
}

func TestValidateProviderFields(t *testing.T) {
	tests := []struct {
		name      string
		protocol  string
		endpoint  string
		wantProto string
		wantURL   string
		wantError bool
	}{
		{name: "normalizes OpenAI compatible provider", protocol: " OpenAI-Compatible ", endpoint: " https://api.example.com/v1/ ", wantProto: "openai-compatible", wantURL: "https://api.example.com/v1"},
		{name: "accepts Ollama localhost", protocol: "ollama", endpoint: "http://127.0.0.1:11434", wantProto: "ollama", wantURL: "http://127.0.0.1:11434"},
		{name: "rejects unsupported protocol", protocol: "custom", endpoint: "https://api.example.com", wantError: true},
		{name: "rejects non HTTP endpoint", protocol: "ollama", endpoint: "ftp://api.example.com", wantError: true},
		{name: "rejects endpoint credentials", protocol: "ollama", endpoint: "https://user:pass@api.example.com", wantError: true},
		{name: "rejects endpoint query", protocol: "ollama", endpoint: "https://api.example.com?key=secret", wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, gotProto, gotURL, err := validateProviderFields(" Example ", tt.protocol, tt.endpoint)
			if (err != nil) != tt.wantError {
				t.Fatalf("validateProviderFields() error = %v, wantError %v", err, tt.wantError)
			}
			if tt.wantError {
				return
			}
			if name != "Example" || gotProto != tt.wantProto || gotURL != tt.wantURL {
				t.Fatalf("validateProviderFields() = (%q, %q, %q), want (%q, %q, %q)", name, gotProto, gotURL, "Example", tt.wantProto, tt.wantURL)
			}
		})
	}
}
