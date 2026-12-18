package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// OpenAIEmbeddingsConfig describes one OpenAI-style /v1/embeddings endpoint.
type OpenAIEmbeddingsConfig struct {
	BaseURL          string
	Model            string
	APIKey           string
	Dimensions       int
	Timeout          time.Duration
	MaxResponseBytes int64
}

type openAIEmbeddings struct {
	config OpenAIEmbeddingsConfig
	client *http.Client
}

func NewOpenAIEmbeddings(config OpenAIEmbeddingsConfig) service.Embedder {
	return &openAIEmbeddings{config: config, client: &http.Client{Timeout: config.Timeout}}
}

func (e *openAIEmbeddings) Embed(ctx context.Context, text string) ([]float64, error) {
	var response struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := postOpenAI(ctx, e.client, e.config.BaseURL, "/embeddings", e.config.APIKey,
		e.config.MaxResponseBytes, "embeddings", map[string]any{"model": e.config.Model, "input": text}, &response); err != nil {
		return nil, err
	}
	if len(response.Data) != 1 || len(response.Data[0].Embedding) != e.config.Dimensions {
		return nil, fmt.Errorf("embeddings returned %d vectors or the wrong dimensions; want exactly one vector of %d",
			len(response.Data), e.config.Dimensions)
	}
	return response.Data[0].Embedding, nil
}

// OpenAITagInterpreterConfig describes the JSON-only chat-completions tag interpreter.
type OpenAITagInterpreterConfig struct {
	BaseURL          string
	Model            string
	APIKey           string
	Timeout          time.Duration
	MaxTokens        int
	MaxResponseBytes int64
	MinTagWeight     float64
	MaxTagWeight     float64
}

type openAITagInterpreter struct {
	config OpenAITagInterpreterConfig
	client *http.Client
}

func NewOpenAITagInterpreter(config OpenAITagInterpreterConfig) service.TagInterpreter {
	return &openAITagInterpreter{config: config, client: &http.Client{Timeout: config.Timeout}}
}

func (i *openAITagInterpreter) Interpret(ctx context.Context, text string, whitelist []string) (map[string]float64, error) {
	allowed, _ := json.Marshal(whitelist)
	prompt := fmt.Sprintf(`Map the user's travel preference text to tags. Return only JSON in the form {"tags":[{"tag":"...","weight":0.5}]}. Use only this whitelist: %s. Each weight must be from %g through %g; omit unrelated tags.`, allowed, i.config.MinTagWeight, i.config.MaxTagWeight)
	request := map[string]any{
		"model": i.config.Model,
		"messages": []map[string]string{
			{"role": "system", "content": prompt},
			{"role": "user", "content": text},
		},
		"response_format": map[string]string{"type": "json_object"},
		"temperature":     0,
		"max_tokens":      i.config.MaxTokens,
	}
	var response struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := postOpenAI(ctx, i.client, i.config.BaseURL, "/chat/completions", i.config.APIKey,
		i.config.MaxResponseBytes, "tag interpreter", request, &response); err != nil {
		return nil, err
	}
	if len(response.Choices) != 1 {
		return nil, fmt.Errorf("tag interpreter returned %d choices; want exactly one", len(response.Choices))
	}
	var parsed struct {
		Tags []struct {
			Tag    string  `json:"tag"`
			Weight float64 `json:"weight"`
		} `json:"tags"`
	}
	if err := json.Unmarshal([]byte(response.Choices[0].Message.Content), &parsed); err != nil {
		return nil, fmt.Errorf("decode tag interpreter JSON: %w", err)
	}
	known := make(map[string]bool, len(whitelist))
	for _, tag := range whitelist {
		known[tag] = true
	}
	weights := map[string]float64{}
	for _, tag := range parsed.Tags {
		// The model is untrusted input: unknown or out-of-range entries never reach scoring data.
		if known[tag.Tag] && tag.Weight >= i.config.MinTagWeight && tag.Weight <= i.config.MaxTagWeight {
			weights[tag.Tag] = tag.Weight
		}
	}
	return weights, nil
}

func postOpenAI(ctx context.Context, client *http.Client, baseURL, path, apiKey string,
	maxResponseBytes int64, operation string, requestBody, responseBody any) error {
	encoded, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("encode %s request: %w", operation, err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+path, bytes.NewReader(encoded))
	if err != nil {
		return fmt.Errorf("create %s request: %w", operation, err)
	}
	request.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		request.Header.Set("Authorization", "Bearer "+apiKey)
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("%s request: %w", operation, err)
	}
	defer response.Body.Close()
	if maxResponseBytes <= 0 {
		return fmt.Errorf("%s max response bytes must be positive", operation)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return fmt.Errorf("read %s response: %w", operation, err)
	}
	if int64(len(body)) > maxResponseBytes {
		return fmt.Errorf("%s response exceeds %d bytes", operation, maxResponseBytes)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%s returned %s: %s", operation, response.Status, strings.TrimSpace(string(body)))
	}
	if err := json.Unmarshal(body, responseBody); err != nil {
		return fmt.Errorf("decode %s response: %w", operation, err)
	}
	return nil
}
