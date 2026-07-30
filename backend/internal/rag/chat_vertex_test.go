package rag

import "testing"

func TestNewChatServiceFromEnvUsesVertexWithoutAPIKey(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_CLOUD_PROJECT", "wrapper-test-project")
	t.Setenv("GOOGLE_CLOUD_LOCATION", "europe-west4")
	t.Setenv("GEMINI_MODEL", "")

	index := NewIndex(&LocalHashProvider{dimensions: 8}, nil)
	service := NewChatServiceFromEnv(index)
	if service == nil {
		t.Fatal("expected Vertex AI chat service")
	}
	if service.apiKey != "" {
		t.Fatal("Vertex AI must not require an API key")
	}
	if service.projectID != "wrapper-test-project" {
		t.Fatalf("projectID = %q", service.projectID)
	}
	if service.location != "europe-west4" {
		t.Fatalf("location = %q", service.location)
	}
	if service.model != defaultVertexModel {
		t.Fatalf("model = %q", service.model)
	}
}

func TestNewChatServiceFromEnvRequiresModelCredentials(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_CLOUD_PROJECT", "")
	t.Setenv("GCP_PROJECT", "")

	index := NewIndex(&LocalHashProvider{dimensions: 8}, nil)
	if service := NewChatServiceFromEnv(index); service != nil {
		t.Fatal("expected chat service to stay disabled without Vertex project or API key")
	}
}
