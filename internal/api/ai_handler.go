package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"

	"github.com/lawfirm-discovery/wikicode-backend/internal/model"
)

type AIHandler struct {
	db         *sqlx.DB
	rdb        *redis.Client
	httpClient *http.Client
}

func NewAIHandler(db *sqlx.DB, rdb *redis.Client) *AIHandler {
	return &AIHandler{
		db:  db,
		rdb: rdb,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Claude API request/response structures
type ClaudeRequest struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens"`
	Messages  []ClaudeMessage `json:"messages"`
	System    string          `json:"system,omitempty"`
}

type ClaudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ClaudeResponse struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Role    string `json:"role"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Model        string `json:"model"`
	StopReason   string `json:"stop_reason"`
	StopSequence string `json:"stop_sequence"`
	Usage        struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (h *AIHandler) callClaude(systemPrompt, userPrompt string) (string, error) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("ANTHROPIC_API_KEY not set")
	}

	reqBody := ClaudeRequest{
		Model:     "claude-sonnet-4-20250514",
		MaxTokens: 4096,
		System:    systemPrompt,
		Messages: []ClaudeMessage{
			{Role: "user", Content: userPrompt},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var claudeResp ClaudeResponse
	if err := json.Unmarshal(body, &claudeResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if claudeResp.Error != nil {
		return "", fmt.Errorf("Claude API error: %s", claudeResp.Error.Message)
	}

	if len(claudeResp.Content) == 0 {
		return "", fmt.Errorf("empty response from Claude")
	}

	return claudeResp.Content[0].Text, nil
}

func (h *AIHandler) GenerateCode(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req model.AIGenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	systemPrompt := `You are an expert software engineer. Generate clean, well-documented code based on user prompts.

Rules:
1. Return ONLY the code, no explanations before or after
2. Include helpful comments in the code
3. Follow best practices for the detected language
4. Use modern syntax and patterns
5. If the language is not specified, use TypeScript/JavaScript by default

Format your response as:
<code>
[your generated code here]
</code>
<description>
[brief description of what the code does]
</description>`

	userPrompt := fmt.Sprintf("Generate code for the following request:\n\n%s", req.Prompt)

	response, err := h.callClaude(systemPrompt, userPrompt)
	if err != nil {
		// Fallback to stub if API fails
		c.JSON(http.StatusOK, model.AIGenerateResponse{
			Code: fmt.Sprintf(`// Generated code based on prompt: %s
// Note: AI service temporarily unavailable, showing placeholder

function placeholder() {
    console.log("WikiCode AI - Coming Soon!");
    return null;
}

export default placeholder;`, req.Prompt),
			Description: fmt.Sprintf("AI service error: %v. Showing placeholder code.", err),
		})
		return
	}

	// Parse response
	code := extractBetween(response, "<code>", "</code>")
	description := extractBetween(response, "<description>", "</description>")

	if code == "" {
		code = response // If no tags, use full response as code
	}

	// Log AI usage (optional)
	_ = userID

	c.JSON(http.StatusOK, model.AIGenerateResponse{
		Code:        strings.TrimSpace(code),
		Description: strings.TrimSpace(description),
	})
}

func (h *AIHandler) ModifyCode(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req model.AIModifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	systemPrompt := `You are an expert software engineer. Modify code based on user instructions.

Rules:
1. Return ONLY the modified code, no explanations before or after
2. Preserve the original code's style and patterns
3. Add comments explaining significant changes
4. Keep changes minimal - only modify what's necessary
5. Maintain backward compatibility when possible

Format your response as:
<code>
[your modified code here]
</code>
<description>
[brief description of changes made]
</description>`

	userPrompt := fmt.Sprintf("Modify the following code based on this instruction: %s\n\nOriginal code:\n```\n%s\n```", req.Instruction, req.Code)

	response, err := h.callClaude(systemPrompt, userPrompt)
	if err != nil {
		// Fallback to stub if API fails
		c.JSON(http.StatusOK, model.AIGenerateResponse{
			Code:        req.Code + "\n\n// TODO: " + req.Instruction,
			Description: fmt.Sprintf("AI service error: %v. Original code returned with TODO comment.", err),
		})
		return
	}

	// Parse response
	code := extractBetween(response, "<code>", "</code>")
	description := extractBetween(response, "<description>", "</description>")

	if code == "" {
		code = response
	}

	_ = userID

	c.JSON(http.StatusOK, model.AIGenerateResponse{
		Code:        strings.TrimSpace(code),
		Description: strings.TrimSpace(description),
	})
}

// Chat endpoint for interactive AI assistance
func (h *AIHandler) Chat(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req struct {
		Message string `json:"message" binding:"required"`
		Context string `json:"context"` // Optional code context
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	systemPrompt := `You are WikiCode AI, a helpful coding assistant. You help developers with:
- Code explanations and debugging
- Best practices and design patterns
- Documentation and comments
- Performance optimization
- Security considerations

Be concise but helpful. When showing code, use markdown code blocks with language hints.`

	userPrompt := req.Message
	if req.Context != "" {
		userPrompt = fmt.Sprintf("Context code:\n```\n%s\n```\n\nQuestion: %s", req.Context, req.Message)
	}

	response, err := h.callClaude(systemPrompt, userPrompt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "AI service temporarily unavailable",
			"details": err.Error(),
		})
		return
	}

	_ = userID

	c.JSON(http.StatusOK, gin.H{
		"response": response,
	})
}

// Helper function to extract text between tags
func extractBetween(text, startTag, endTag string) string {
	startIdx := strings.Index(text, startTag)
	if startIdx == -1 {
		return ""
	}
	startIdx += len(startTag)

	endIdx := strings.Index(text[startIdx:], endTag)
	if endIdx == -1 {
		return ""
	}

	return text[startIdx : startIdx+endIdx]
}
