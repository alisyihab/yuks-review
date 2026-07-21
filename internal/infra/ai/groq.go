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
	baseURL      string
	client       *http.Client
	maxRetries   int
	retryBackoff time.Duration
}

// NewGroqClient builds a Groq API client. maxRetries is the number of extra
// attempts made on transient failures (network errors, HTTP 429, and 5xx);
// retryBackoff is the base delay, applied linearly (backoff, 2×backoff, ...)
// between attempts. Pass maxRetries=0 to disable retries.
func NewGroqClient(baseURL string, timeout time.Duration, maxRetries int, retryBackoff time.Duration) *GroqClient {
	if baseURL == "" {
		baseURL = "https://api.groq.com/openai/v1/chat/completions"
	}
	if maxRetries < 0 {
		maxRetries = 0
	}
	return &GroqClient{
		baseURL:      baseURL,
		client:       &http.Client{Timeout: timeout},
		maxRetries:   maxRetries,
		retryBackoff: retryBackoff,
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

// languageName maps a language code or name to a human-readable language name
// for the AI prompt. Known short codes are expanded; any other value is passed
// through unchanged so callers can request any language directly
// (e.g. "Japanese", "Spanish", "Bahasa Indonesia").
func languageName(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "", "en", "english":
		return "English"
	case "id", "indonesian", "bahasa", "bahasa indonesia":
		return "Indonesian"
	default:
		return lang
	}
}

// buildSystemPrompt assembles the reviewer system prompt, honoring the
// configured comment language and any project-specific review instructions.
func buildSystemPrompt(cfg *domain.Config) string {
	lang := languageName(cfg.Language)
	prompt := fmt.Sprintf("You are a senior code reviewer. Analyze the git diff and look for bugs, security holes, and structural design problems. Write the text of every comment in %s. Return your comments STRICTLY in JSON format matching this schema: {\"comments\": [{\"file_path\": \"string\", \"line\": number, \"comment\": \"string in %s\"}]}. If no issues are found, return {\"comments\": []}.", lang, lang)

	if instructions := strings.TrimSpace(cfg.ReviewInstructions); instructions != "" {
		prompt += "\n\nAdditional project-specific review guidelines to follow:\n" + instructions
	}

	return prompt
}

// isRetryableStatus reports whether an HTTP status warrants a retry. Rate
// limiting (429) and server errors (5xx) are transient; other 4xx responses
// (bad request, auth failure) are not and fail immediately.
func isRetryableStatus(code int) bool {
	return code == http.StatusTooManyRequests || code >= 500
}

// postWithRetry sends the chat-completion request, retrying on transient
// failures up to c.maxRetries additional attempts. It returns the raw response
// body of the first successful (HTTP 200) attempt, or the last error seen.
func (c *GroqClient) postWithRetry(cfg *domain.Config, jsonBytes []byte) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 && c.retryBackoff > 0 {
			time.Sleep(c.retryBackoff * time.Duration(attempt))
		}

		req, err := http.NewRequest("POST", c.baseURL, bytes.NewBuffer(jsonBytes))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+cfg.GroqAPIKey)
		req.Header.Set("Content-Type", "application/json")

		resp, err := c.client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		bodyBytes, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}

		if resp.StatusCode == http.StatusOK {
			return bodyBytes, nil
		}

		err = fmt.Errorf("groq api error %d: %s", resp.StatusCode, string(bodyBytes))
		if !isRetryableStatus(resp.StatusCode) {
			return nil, err
		}
		lastErr = err
	}
	return nil, lastErr
}

func (c *GroqClient) GetReviews(cfg *domain.Config, diff string) ([]domain.AIComment, error) {
	systemPrompt := buildSystemPrompt(cfg)

	payload := map[string]interface{}{
		"model": cfg.AIModel,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": fmt.Sprintf("Here is the diff to review:\n\n%s", diff)},
		},
		"response_format": map[string]string{"type": "json_object"},
		"temperature":     cfg.Temperature,
	}

	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	bodyBytes, err := c.postWithRetry(cfg, jsonBytes)
	if err != nil {
		return nil, err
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
