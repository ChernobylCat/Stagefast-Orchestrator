package coordinator

import (
	"context"
	"fmt"
	"time"

	"stagefast/pkg/environment"

	"github.com/google/go-github/v53/github"
)

type Coordinator struct {
	envManager environment.Manager
	config     *Config
}

type Config struct {
	IdleTimeout     time.Duration
	MaxEnvironments int
	WakeTimeout     time.Duration
}

func NewCoordinator(mgr environment.Manager, cfg *Config) *Coordinator {
	return &Coordinator{
		envManager: mgr,
		config:     cfg,
	}
}

// HandlePROpened processes GitHub PR open webhook
func (c *Coordinator) HandlePROpened(ctx context.Context, event *github.PullRequestEvent) error {
	tenantID := "tenant-a" // Extract from event/repo in real world

	// Create environment request
	req := &environment.SpinUpRequest{
		TenantID:     tenantID,
		PRNumber:     event.GetPullRequest().GetNumber(),
		RepoFullName: event.GetRepo().GetFullName(),
		Branch:       event.GetPullRequest().GetHead().GetRef(),
		CommitSHA:    event.GetPullRequest().GetHead().GetSHA(),
		// Config:       c.getTenantConfig(ctx, tenantID),
	}

	// Async spin-up with status updates
	go func() {
		ctx := context.Background() // detached context
		_, err := c.envManager.SpinUp(ctx, req)
		if err != nil {
			fmt.Printf("Error spinning up env: %v\n", err)
			// TODO: Report status back to GitHub
		}
	}()

	return nil
}

func (c *Coordinator) HandlePRClosed(ctx context.Context, event *github.PullRequestEvent) error {
	// tenantID := "tenant-a"
	// envID := fmt.Sprintf("%s-%d", tenantID, event.GetPullRequest().GetNumber())
	// return c.envManager.Destroy(ctx, envID)
	return nil
}
