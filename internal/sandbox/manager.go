package sandbox

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"

	"github.com/lawfirm-discovery/wikicode-backend/internal/model"
)

type Manager struct {
	dockerClient *client.Client
	sandboxes    map[string]*SandboxInfo
}

type SandboxInfo struct {
	ID          string
	ContainerID string
	ProjectID   int
	BranchID    int
	Status      string
	Port        int
	PreviewURL  string
	CreatedAt   time.Time
}

func NewManager() *Manager {
	dockerClient, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		// In production, you'd want to handle this error properly
		// For now, we'll create a manager without Docker client
		fmt.Printf("Warning: Failed to create Docker client: %v\n", err)
	}

	return &Manager{
		dockerClient: dockerClient,
		sandboxes:    make(map[string]*SandboxInfo),
	}
}

func (m *Manager) CreateSandbox(projectID, branchID int, template string) (string, string, error) {
	sandboxID := generateSandboxID()
	port := generatePort()
	
	sandbox := &SandboxInfo{
		ID:         sandboxID,
		ProjectID:  projectID,
		BranchID:   branchID,
		Status:     "starting",
		Port:       port,
		PreviewURL: fmt.Sprintf("http://localhost:%d", port),
		CreatedAt:  time.Now(),
	}

	if m.dockerClient != nil {
		containerID, err := m.createDockerContainer(sandboxID, template, port)
		if err != nil {
			return "", "", err
		}
		sandbox.ContainerID = containerID
		sandbox.Status = "running"
	} else {
		// Fallback: simulate sandbox creation without Docker
		sandbox.ContainerID = "simulated-" + sandboxID
		sandbox.Status = "running"
	}

	m.sandboxes[sandboxID] = sandbox
	
	return sandboxID, sandbox.PreviewURL, nil
}

func (m *Manager) GetStatus(sandboxID string) (*model.SandboxStatus, error) {
	sandbox, exists := m.sandboxes[sandboxID]
	if !exists {
		return nil, fmt.Errorf("sandbox not found")
	}

	status := &model.SandboxStatus{
		SandboxID: sandboxID,
		Status:    sandbox.Status,
		CPUUsage:  rand.Float64() * 100, // Mock CPU usage
		MemUsage:  rand.Float64() * 100, // Mock memory usage
		Uptime:    int64(time.Since(sandbox.CreatedAt).Seconds()),
	}

	// If Docker client is available, get real container stats
	if m.dockerClient != nil && sandbox.ContainerID != "" {
		ctx := context.Background()
		inspect, err := m.dockerClient.ContainerInspect(ctx, sandbox.ContainerID)
		if err == nil {
			if inspect.State.Running {
				status.Status = "running"
			} else {
				status.Status = "stopped"
			}
		}
	}

	return status, nil
}

func (m *Manager) GetPreviewURL(sandboxID string) (string, error) {
	sandbox, exists := m.sandboxes[sandboxID]
	if !exists {
		return "", fmt.Errorf("sandbox not found")
	}

	return sandbox.PreviewURL, nil
}

func (m *Manager) createDockerContainer(sandboxID, template string, port int) (string, error) {
	ctx := context.Background()

	// Default to Node.js template
	imageName := "node:18-alpine"
	if template == "python" {
		imageName = "python:3.9-alpine"
	} else if template == "go" {
		imageName = "golang:1.19-alpine"
	}

	// Container configuration
	config := &container.Config{
		Image: imageName,
		Cmd:   []string{"sh", "-c", "echo 'WikiCode Sandbox Ready' && sleep 3600"},
		ExposedPorts: nat.PortSet{
			nat.Port(fmt.Sprintf("%d/tcp", port)): {},
		},
		Labels: map[string]string{
			"wikicode.sandbox":    "true",
			"wikicode.sandbox_id": sandboxID,
		},
	}

	hostConfig := &container.HostConfig{
		PortBindings: nat.PortMap{
			nat.Port(fmt.Sprintf("%d/tcp", port)): []nat.PortBinding{
				{
					HostIP:   "0.0.0.0",
					HostPort: fmt.Sprintf("%d", port),
				},
			},
		},
		AutoRemove: true, // Auto-remove container when it stops
	}

	// Create container
	resp, err := m.dockerClient.ContainerCreate(ctx, config, hostConfig, nil, nil, "wikicode-sandbox-"+sandboxID)
	if err != nil {
		return "", fmt.Errorf("failed to create container: %v", err)
	}

	// Start container
	err = m.dockerClient.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to start container: %v", err)
	}

	return resp.ID, nil
}

func generateSandboxID() string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 8)
	for i := range b {
		b[i] = chars[rand.Intn(len(chars))]
	}
	return string(b)
}

func generatePort() int {
	// Generate random port between 8000-9000
	return 8000 + rand.Intn(1000)
}