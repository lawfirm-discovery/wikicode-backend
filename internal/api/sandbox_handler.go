package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"github.com/lawfirm-discovery/wikicode-backend/internal/model"
	"github.com/lawfirm-discovery/wikicode-backend/internal/sandbox"
)

type SandboxHandler struct {
	db *sqlx.DB
	sm *sandbox.Manager
}

func NewSandboxHandler(db *sqlx.DB, sm *sandbox.Manager) *SandboxHandler {
	return &SandboxHandler{
		db: db,
		sm: sm,
	}
}

func (h *SandboxHandler) CreateSandbox(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req model.SandboxCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Verify that the user has access to the project/branch
	_ = userID // Use userID for access control

	sandboxID, previewURL, err := h.sm.CreateSandbox(req.ProjectID, req.BranchID, req.Template)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create sandbox: " + err.Error()})
		return
	}

	// Update the branch with sandbox information
	_, err = h.db.Exec(`
		UPDATE branches 
		SET sandbox_id = $1, preview_url = $2 
		WHERE id = $3`,
		sandboxID, previewURL, req.BranchID,
	)
	if err != nil {
		// Log error but don't fail the request
		// The sandbox was created successfully
	}

	response := model.SandboxCreateResponse{
		SandboxID:  sandboxID,
		PreviewURL: previewURL,
	}

	c.JSON(http.StatusCreated, response)
}

func (h *SandboxHandler) GetStatus(c *gin.Context) {
	sandboxID := c.Param("id")
	if sandboxID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Sandbox ID required"})
		return
	}

	status, err := h.sm.GetStatus(sandboxID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get sandbox status: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}

func (h *SandboxHandler) GetPreview(c *gin.Context) {
	sandboxID := c.Param("id")
	if sandboxID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Sandbox ID required"})
		return
	}

	previewURL, err := h.sm.GetPreviewURL(sandboxID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get preview URL: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"preview_url": previewURL})
}