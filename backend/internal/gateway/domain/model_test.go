package domain

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestCanonicalRequestMarshalJSONRedactsHeadersAndOmitsBody(t *testing.T) {
	streaming := true
	req := CanonicalRequest{
		RequestedModel: "gpt-4.1",
		Headers: http.Header{
			"Authorization": []string{"Bearer super-secret-token"},
			"Content-Type":  []string{"application/json"},
		},
		Body: json.RawMessage(`{"input":"super-secret-body"}`),
		Model: ModelResolution{
			Requested:     "gpt-4.1",
			Canonical:     "gpt-4.1",
			Upstream:      "gpt-4.1-mini",
			Billing:       "gpt-4.1",
			BillingSource: BillingModelSourceChannelMapped,
		},
		Session: SessionInput{
			Key:    "previous-response",
			Source: SessionSourcePreviousResponseID,
		},
		Mutation: RequestMutation{
			TargetPath: "/v1/responses",
			Headers: http.Header{
				"X-Api-Key": []string{"mutation-secret"},
				"Accept":    []string{"text/event-stream"},
			},
			Model:     "gpt-4.1-mini",
			Streaming: &streaming,
		},
	}

	payload, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	jsonText := string(payload)

	for _, secret := range []string{"super-secret-token", "super-secret-body", "mutation-secret"} {
		if strings.Contains(jsonText, secret) {
			t.Fatalf("marshal leaked %q: %s", secret, jsonText)
		}
	}
	for _, expected := range []string{"[REDACTED]", "application/json", "text/event-stream", "\"target_path\":\"/v1/responses\""} {
		if !strings.Contains(jsonText, expected) {
			t.Fatalf("marshal missing %q: %s", expected, jsonText)
		}
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal object: %v", err)
	}
	if _, ok := decoded["body"]; ok {
		t.Fatalf("marshal serialized body field: %s", jsonText)
	}
}

func TestRequestMutationMarshalJSONRedactsHeaders(t *testing.T) {
	streaming := false
	mutation := RequestMutation{
		TargetPath: "/v1/chat/completions",
		Headers: http.Header{
			"OpenAI-API-Key": []string{"provider-secret"},
			"Accept":         []string{"application/json"},
		},
		Model:     "gpt-4.1-mini",
		Streaming: &streaming,
	}

	payload, err := json.Marshal(mutation)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	jsonText := string(payload)

	if strings.Contains(jsonText, "provider-secret") {
		t.Fatalf("marshal leaked provider secret: %s", jsonText)
	}
	for _, expected := range []string{"[REDACTED]", "application/json", "\"streaming\":false"} {
		if !strings.Contains(jsonText, expected) {
			t.Fatalf("marshal missing %q: %s", expected, jsonText)
		}
	}
}
