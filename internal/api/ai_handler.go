package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"

	"github.com/lawfirm-discovery/wikicode-backend/internal/model"
)

type AIHandler struct {
	db  *sqlx.DB
	rdb *redis.Client
}

func NewAIHandler(db *sqlx.DB, rdb *redis.Client) *AIHandler {
	return &AIHandler{
		db:  db,
		rdb: rdb,
	}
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

	// TODO: Integrate with actual AI service (OpenAI, Claude, etc.)
	// For now, return a stub response
	response := model.AIGenerateResponse{
		Code: `// Generated code based on prompt: ` + req.Prompt + `
function exampleFunction() {
    console.log("This is AI-generated code");
    return "Hello, WikiCode!";
}

export default exampleFunction;`,
		Description: "This is a stub AI-generated code response. Integration with actual AI service pending.",
	}

	// Log the AI request for analytics (optional)
	// You could store this in a separate table for usage tracking
	_ = userID // Use userID for logging if needed

	c.JSON(http.StatusOK, response)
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

	// TODO: Integrate with actual AI service for code modification
	// For now, return a stub response that comments the original code
	response := model.AIGenerateResponse{
		Code: `// Modified code based on instruction: ` + req.Instruction + `
// Original code:
/*
` + req.Code + `
*/

// AI-modified version:
` + req.Code + `

// Additional modifications would be applied here based on the instruction`,
		Description: "This is a stub AI-modified code response. The code has been commented and would be modified based on the instruction: " + req.Instruction,
	}

	// Log the AI request for analytics (optional)
	_ = userID // Use userID for logging if needed

	c.JSON(http.StatusOK, response)
}