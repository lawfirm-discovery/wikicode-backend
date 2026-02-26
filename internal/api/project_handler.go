package api

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"

	"github.com/lawfirm-discovery/wikicode-backend/internal/model"
)

type ProjectHandler struct {
	db  *sqlx.DB
	rdb *redis.Client
}

// Helper function to convert string to pointer
func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func NewProjectHandler(db *sqlx.DB, rdb *redis.Client) *ProjectHandler {
	return &ProjectHandler{
		db:  db,
		rdb: rdb,
	}
}

func (h *ProjectHandler) ListProjects(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	var projects []model.Project
	err := h.db.Select(&projects, `
		SELECT * FROM projects 
		WHERE status = 'active' 
		ORDER BY created_at DESC 
		LIMIT $1 OFFSET $2
	`, limit, offset)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch projects"})
		return
	}

	var total int
	err = h.db.Get(&total, "SELECT COUNT(*) FROM projects WHERE status = 'active'")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count projects"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"projects": projects,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *ProjectHandler) CreateProject(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req model.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	slug := generateSlug(req.Name)
	now := time.Now()

	project := model.Project{
		Name:         req.Name,
		Slug:         slug,
		Description:  strPtr(req.Description),
		OwnerID:      userID.(int),
		TechStack:    strPtr(req.TechStack),
		RevenueModel: strPtr(req.RevenueModel),
		License:      strPtr(req.License),
		Status:       "active",
		Stars:        0,
		TotalRevenue: 0.0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	err := h.db.QueryRow(`
		INSERT INTO projects (name, slug, description, owner_id, tech_stack, revenue_model, license, status, stars, total_revenue, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) 
		RETURNING id`,
		project.Name, project.Slug, project.Description, project.OwnerID,
		project.TechStack, project.RevenueModel, project.License, project.Status,
		project.Stars, project.TotalRevenue, project.CreatedAt, project.UpdatedAt,
	).Scan(&project.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create project"})
		return
	}

	// Add owner as project member
	_, err = h.db.Exec(`
		INSERT INTO project_members (project_id, user_id, role, created_at) 
		VALUES ($1, $2, 'owner', $3)`,
		project.ID, userID, now,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add project member"})
		return
	}

	c.JSON(http.StatusCreated, project)
}

func (h *ProjectHandler) GetProject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	var project model.Project
	err = h.db.Get(&project, "SELECT * FROM projects WHERE id = $1", id)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	c.JSON(http.StatusOK, project)
}

func (h *ProjectHandler) UpdateProject(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	// Check if user is owner or maintainer
	var role string
	err = h.db.Get(&role, "SELECT role FROM project_members WHERE project_id = $1 AND user_id = $2", id, userID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not a project member"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if role != "owner" && role != "maintainer" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
		return
	}

	var req model.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()
	_, err = h.db.Exec(`
		UPDATE projects 
		SET name = $1, description = $2, tech_stack = $3, revenue_model = $4, license = $5, updated_at = $6 
		WHERE id = $7`,
		req.Name, req.Description, req.TechStack, req.RevenueModel, req.License, now, id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update project"})
		return
	}

	var project model.Project
	err = h.db.Get(&project, "SELECT * FROM projects WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch updated project"})
		return
	}

	c.JSON(http.StatusOK, project)
}

func (h *ProjectHandler) ListBranches(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	var branches []model.Branch
	err = h.db.Select(&branches, `
		SELECT * FROM branches 
		WHERE project_id = $1 
		ORDER BY created_at DESC
	`, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch branches"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"branches": branches})
}

func (h *ProjectHandler) CreateBranch(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	projectID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	var req model.CreateBranchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	branch := model.Branch{
		ProjectID:   projectID,
		Name:        req.Name,
		Description: req.Description,
		CreatorID:   userID.(int),
		Status:      "active",
		CreatedAt:   time.Now(),
	}

	err = h.db.QueryRow(`
		INSERT INTO branches (project_id, name, description, creator_id, status, created_at) 
		VALUES ($1, $2, $3, $4, $5, $6) 
		RETURNING id`,
		branch.ProjectID, branch.Name, branch.Description, branch.CreatorID, branch.Status, branch.CreatedAt,
	).Scan(&branch.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create branch"})
		return
	}

	c.JSON(http.StatusCreated, branch)
}

func (h *ProjectHandler) ListMembers(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	var members []struct {
		model.ProjectMember
		User model.User `db:"user"`
	}

	err = h.db.Select(&members, `
		SELECT pm.*, u.id as "user.id", u.email as "user.email", u.username as "user.username", 
		       u.display_name as "user.display_name", u.avatar_url as "user.avatar_url"
		FROM project_members pm 
		JOIN users u ON pm.user_id = u.id 
		WHERE pm.project_id = $1 
		ORDER BY pm.created_at ASC
	`, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch members"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"members": members})
}

func (h *ProjectHandler) AddMember(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	projectID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	// Check if user is owner or maintainer
	var role string
	err = h.db.Get(&role, "SELECT role FROM project_members WHERE project_id = $1 AND user_id = $2", projectID, userID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not a project member"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if role != "owner" && role != "maintainer" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
		return
	}

	var req model.AddMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if member already exists
	var memberExists bool
	err = h.db.Get(&memberExists, "SELECT EXISTS(SELECT 1 FROM project_members WHERE project_id = $1 AND user_id = $2)", projectID, req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	if memberExists {
		c.JSON(http.StatusConflict, gin.H{"error": "User is already a member"})
		return
	}

	member := model.ProjectMember{
		ProjectID: projectID,
		UserID:    req.UserID,
		Role:      req.Role,
		CreatedAt: time.Now(),
	}

	err = h.db.QueryRow(`
		INSERT INTO project_members (project_id, user_id, role, created_at) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id`,
		member.ProjectID, member.UserID, member.Role, member.CreatedAt,
	).Scan(&member.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add member"})
		return
	}

	c.JSON(http.StatusCreated, member)
}