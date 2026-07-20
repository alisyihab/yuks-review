package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/senvia/senvia-reviewer/internal/domain"
)

type GroqClient struct {
	baseURL string
	client  *http.Client
}

func NewGroqClient(baseURL string, timeout time.Duration) *GroqClient {
	if baseURL == "" {
		baseURL = "https://api.groq.com/openai/v1/chat/completions"
	}
	return &GroqClient{
		baseURL: baseURL,
		client:  &http.Client{Timeout: timeout},
	}
}

type aiResponseWrapper struct {
	Comments []domain.AIComment `json:"comments"`
}

func cleanJSONResponse(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```json") {
		raw = strings.TrimPrefix(raw, "```json")
	} else if strings.HasPrefix(raw, "```") {
		raw = strings.TrimPrefix(raw, "```")
	}
	if strings.HasSuffix(raw, "```") {
		raw = strings.TrimSuffix(raw, "```")
	}
	return strings.TrimSpace(raw)
}

func (c *GroqClient) GetReviews(cfg *domain.Config, diff string) ([]domain.AIComment, error) {
	systemPrompt := "You are a senior code reviewer. Analyze the git diff and look for bugs, security holes, and structural design problems. Return your comments STRICTLY in JSON format matching this schema: {\"comments\": [{\"file_path\": \"string\", \"line\": number, \"comment\": \"string in English\"}]}. If no issues are found, return {\"comments\": []}."

	payload := map[string]interface{}{
		"model": cfg.AIModel,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": fmt.Sprintf("Here is the diff to review:\n\n%s", diff)},
		},
		"response_format": map[string]string{"type": "json_object"},
	}

	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", c.baseURL, bytes.NewBuffer(jsonBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+cfg.GroqAPIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("groq api error %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var groqResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(bodyBytes, &groqResp); err != nil {
		return nil, err
	}

	if len(groqResp.Choices) == 0 {
		return nil, fmt.Errorf("no response choices from Groq API")
	}

	cleanJSON := cleanJSONResponse(groqResp.Choices[0].Message.Content)

	var wrapper aiResponseWrapper
	if err := json.Unmarshal([]byte(cleanJSON), &wrapper); err != nil {
		return nil, fmt.Errorf("failed to parse AI JSON response: %w, raw response: %s", err, cleanJSON)
	}

	return wrapper.Comments, nil
}
