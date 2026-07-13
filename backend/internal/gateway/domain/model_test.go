package domain

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestCanonicalRequestMarshalJSONRedactsHeadersAndOmitsBody(t *testing.T) {
	streaming := true
	request := CanonicalRequest{
		RequestedModel: "gpt-4.1",
		Headers: http.Header{
			"Authorization": []string{"Bearer secret-token"},
			"X-Api-Key":     []string{"gateway-secret"},
			"Content-Type":  []string{"application/json"},
		},
		Body: json.RawMessage(`{"input":"should-not-appear"}`),
		Model: ModelResolution{
			Requested:     "gpt-4.1",
			Canonical:     "gpt-4.1",
			Upstream:      "gpt-4.1-mini",
			Billing:       "gpt-4.1",
			BillingSource: BillingModelSourceAccountMapped,
		},
		Session: SessionInput{
			Key:    "previous-response-id",
			Source: SessionSourcePreviousResponseID,
		},
		Mutation: RequestMutation{
			TargetPath: "/v1/responses",
			Headers: http.Header{
				"OpenAI-API-Key": []string{"mutation-secret"},
				"Accept":         []string{"text/event-stream"},
			},
			Model:     "gpt-4.1-mini",
			Streaming: &streaming,
		},
	}

	payload, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	jsonText := string(payload)

	for _, secret := range []string{"secret-token", "gateway-secret", "mutation-secret", "should-not-appear"} {
		if strings.Contains(jsonText, secret) {
			t.Fatalf("canonical request JSON leaked %q: %s", secret, jsonText)
		}
	}
	for _, want := range []string{`"requested_model":"gpt-4.1"`, `"billing_source":"account_mapped"`, `"source":"previous_response_id"`, "[REDACTED]", "application/json", "text/event-stream"} {
		if !strings.Contains(jsonText, want) {
			t.Fatalf("canonical request JSON missing %q: %s", want, jsonText)
		}
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal object: %v", err)
	}
	if _, ok := decoded["body"]; ok {
		t.Fatalf("canonical request JSON serialized body field: %s", jsonText)
	}
}

func TestRequestMutationMarshalJSONPreservesStreamingFalseAndRedactsHeaders(t *testing.T) {
	streaming := false
	mutation := RequestMutation{
		TargetPath: "/v1/chat/completions",
		Headers: http.Header{
			"Anthropic-API-Key": []string{"anthropic-secret"},
			"Accept":            []string{"application/json"},
		},
		Model:     "claude-sonnet",
		Streaming: &streaming,
	}

	payload, err := json.Marshal(mutation)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	jsonText := string(payload)

	if strings.Contains(jsonText, "anthropic-secret") {
		t.Fatalf("request mutation JSON leaked secret header: %s", jsonText)
	}
	for _, want := range []string{`"target_path":"/v1/chat/completions"`, `"model":"claude-sonnet"`, `"streaming":false`, "[REDACTED]", "application/json"} {
		if !strings.Contains(jsonText, want) {
			t.Fatalf("request mutation JSON missing %q: %s", want, jsonText)
		}
	}
}
