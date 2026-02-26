package model

import (
	"time"
)

type User struct {
	ID           int       `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	Username     string    `json:"username" db:"username"`
	PasswordHash string    `json:"-" db:"password_hash"`
	DisplayName  string    `json:"display_name" db:"display_name"`
	AvatarURL    string    `json:"avatar_url" db:"avatar_url"`
	Bio          string    `json:"bio" db:"bio"`
	GithubID     string    `json:"github_id" db:"github_id"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type Project struct {
	ID           int       `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	Slug         string    `json:"slug" db:"slug"`
	Description  string    `json:"description" db:"description"`
	OwnerID      int       `json:"owner_id" db:"owner_id"`
	TechStack    string    `json:"tech_stack" db:"tech_stack"`
	RevenueModel string    `json:"revenue_model" db:"revenue_model"` // JSON
	License      string    `json:"license" db:"license"`
	Status       string    `json:"status" db:"status"` // active, archived, abandoned
	Stars        int       `json:"stars" db:"stars"`
	TotalRevenue float64   `json:"total_revenue" db:"total_revenue"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type Branch struct {
	ID          int       `json:"id" db:"id"`
	ProjectID   int       `json:"project_id" db:"project_id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	CreatorID   int       `json:"creator_id" db:"creator_id"`
	Status      string    `json:"status" db:"status"` // active, merged, closed
	SandboxID   string    `json:"sandbox_id" db:"sandbox_id"`
	PreviewURL  string    `json:"preview_url" db:"preview_url"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Contribution struct {
	ID           int       `json:"id" db:"id"`
	ProjectID    int       `json:"project_id" db:"project_id"`
	UserID       int       `json:"user_id" db:"user_id"`
	BranchID     int       `json:"branch_id" db:"branch_id"`
	Type         string    `json:"type" db:"type"` // code, review, design, docs
	LinesAdded   int       `json:"lines_added" db:"lines_added"`
	LinesRemoved int       `json:"lines_removed" db:"lines_removed"`
	Score        float64   `json:"score" db:"score"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type Revenue struct {
	ID            int       `json:"id" db:"id"`
	ProjectID     int       `json:"project_id" db:"project_id"`
	Amount        float64   `json:"amount" db:"amount"`
	Source        string    `json:"source" db:"source"`
	Description   string    `json:"description" db:"description"`
	TransactionID string    `json:"transaction_id" db:"transaction_id"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type RevenueDistribution struct {
	ID           int     `json:"id" db:"id"`
	RevenueID    int     `json:"revenue_id" db:"revenue_id"`
	UserID       int     `json:"user_id" db:"user_id"`
	Amount       float64 `json:"amount" db:"amount"`
	Percentage   float64 `json:"percentage" db:"percentage"`
	Status       string  `json:"status" db:"status"` // pending, paid, failed
	PaidAt       *time.Time `json:"paid_at" db:"paid_at"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type GovernanceProposal struct {
	ID          int       `json:"id" db:"id"`
	ProjectID   int       `json:"project_id" db:"project_id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	CreatorID   int       `json:"creator_id" db:"creator_id"`
	Type        string    `json:"type" db:"type"` // revenue_split, project_decision, feature_request
	Status      string    `json:"status" db:"status"` // active, approved, rejected, closed
	VotesFor    int       `json:"votes_for" db:"votes_for"`
	VotesAgainst int      `json:"votes_against" db:"votes_against"`
	ExpiresAt   time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type ProjectMember struct {
	ID        int       `json:"id" db:"id"`
	ProjectID int       `json:"project_id" db:"project_id"`
	UserID    int       `json:"user_id" db:"user_id"`
	Role      string    `json:"role" db:"role"` // owner, maintainer, contributor, viewer
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Request/Response DTOs
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type CreateProjectRequest struct {
	Name         string `json:"name" binding:"required,min=1,max=100"`
	Description  string `json:"description"`
	TechStack    string `json:"tech_stack"`
	RevenueModel string `json:"revenue_model"`
	License      string `json:"license"`
}

type CreateBranchRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=100"`
	Description string `json:"description"`
}

type AddMemberRequest struct {
	UserID int    `json:"user_id" binding:"required"`
	Role   string `json:"role" binding:"required"`
}

type AIGenerateRequest struct {
	Prompt string `json:"prompt" binding:"required"`
}

type AIGenerateResponse struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type AIModifyRequest struct {
	Code        string `json:"code" binding:"required"`
	Instruction string `json:"instruction" binding:"required"`
}

type SandboxCreateRequest struct {
	ProjectID int    `json:"project_id" binding:"required"`
	BranchID  int    `json:"branch_id" binding:"required"`
	Template  string `json:"template"`
}

type SandboxCreateResponse struct {
	SandboxID  string `json:"sandbox_id"`
	PreviewURL string `json:"preview_url"`
}

type SandboxStatus struct {
	SandboxID string `json:"sandbox_id"`
	Status    string `json:"status"` // starting, running, stopped, error
	CPUUsage  float64 `json:"cpu_usage"`
	MemUsage  float64 `json:"memory_usage"`
	Uptime    int64   `json:"uptime"`
}