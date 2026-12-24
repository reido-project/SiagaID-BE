package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type repository struct {
	url    string
	apiKey string
	client *http.Client
}

func newRepository(url, apiKey string, client *http.Client) *repository {
	return &repository{url: url, apiKey: apiKey, client: client}
}

func (r *repository) generate(ctx context.Context, message string) (content, error) {
	var none content

	body, err := json.Marshal(map[string]any{
		"systemInstruction": map[string]any{"parts": []map[string]string{{"text": systemPrompt}}},
		"tools":             []map[string]any{{"functionDeclarations": declarations}},
		"contents":          []map[string]any{{"role": "user", "parts": []map[string]string{{"text": message}}}},
	})
	if err != nil {
		return none, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.url, bytes.NewReader(body))
	if err != nil {
		return none, err
	}
	req.Header.Set("x-goog-api-key", r.apiKey)
	req.Header.Set("content-type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return none, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return none, fmt.Errorf("gemini %d: %s", resp.StatusCode, detail)
	}

	var out struct {
		Candidates []struct {
			Content content `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return none, err
	}
	if len(out.Candidates) == 0 || len(out.Candidates[0].Content.Parts) == 0 {
		return none, errors.New("gemini returned no answer")
	}

	return out.Candidates[0].Content, nil
}
