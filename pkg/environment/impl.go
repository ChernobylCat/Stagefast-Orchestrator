package environment

import (
	"context"
	"fmt"
	"time"

	"github.com/docker/docker/client"
	"golang.org/x/sync/errgroup"
)

// Store is an interface for persisting Environment state (e.g. Redis)
type Store interface {
	Save(ctx context.Context, env *Environment) error
	Get(ctx context.Context, envID string) (*Environment, error)
	GetBySubdomain(ctx context.Context, subdomain string) (*Environment, error)
	// Add other necessary methods
}

type SimpleManager struct {
	docker  *client.Client
	store   Store
	db      DatabaseManager
	proxy   ProxyConfigurator
	network NetworkManager // Interface for network isolator
	secrets SecretGenerator
}

type NetworkManager interface {
	CreateTenantNetwork(ctx context.Context, tenantID string) (string, error)
	CreateEnvironmentNetwork(ctx context.Context, tenantID, envID string) (string, error)
}

type SecretGenerator interface {
	GenerateEnvironmentSecrets(ctx context.Context, envID string) (map[string]string, error)
}

func NewManager(docker *client.Client, store Store, db DatabaseManager, proxy ProxyConfigurator, network NetworkManager, secrets SecretGenerator) *SimpleManager {
	return &SimpleManager{
		docker:  docker,
		store:   store,
		db:      db,
		proxy:   proxy,
		network: network,
		secrets: secrets,
	}
}

func (m *SimpleManager) SpinUp(ctx context.Context, req *SpinUpRequest) (*Environment, error) {
	envID := fmt.Sprintf("%s-%d", req.TenantID, req.PRNumber) // Simplified ID generation
	subdomain := fmt.Sprintf("pr-%d.%s", req.PRNumber, req.TenantID)

	env := &Environment{
		ID:           envID,
		TenantID:     req.TenantID,
		PRNumber:     req.PRNumber,
		RepoFullName: req.RepoFullName, // Added to populate struct
		State:        StateProvisioning,
		Subdomain:    subdomain,
		CreatedAt:    time.Now(),
		LastAccessAt: time.Now(),
	}

	g, ctx := errgroup.WithContext(ctx)

	// Parallel: Clone database
	var dbDSN string
	g.Go(func() error {
		var err error
		// Use template from config or default
		tmpl := "default-template"
		if req.Config != nil && req.Config.DatabaseTemplate != "" {
			tmpl = req.Config.DatabaseTemplate
		}
		dbDSN, err = m.db.CloneTemplate(ctx, tmpl, env.ID)
		return err
	})

	// Parallel: Create network
	var networkID string
	g.Go(func() error {
		var err error
		// Ensure tenant network exists first? Or just env network.
		// Assuming tenant network already exists or created here.
		// For MVP, just create the env network (which might just be the tenant network id)
		networkID, err = m.network.CreateEnvironmentNetwork(ctx, req.TenantID, env.ID)
		return err
	})

	// Parallel: Generate secrets
	var secrets map[string]string
	g.Go(func() error {
		var err error
		secrets, err = m.secrets.GenerateEnvironmentSecrets(ctx, env.ID)
		return err
	})

	// Wait for parallel tasks
	if err := g.Wait(); err != nil {
		m.Destroy(ctx, env.ID) // Cleanup partial
		return nil, err
	}

	env.DatabaseDSN = dbDSN
	env.NetworkID = networkID

	// Sequential: Start containers
	containerIDs, err := m.startContainers(ctx, env, secrets, req.Config)
	if err != nil {
		m.Destroy(ctx, env.ID)
		return nil, err
	}
	env.ContainerIDs = containerIDs

	// Sequential: Run migrations
	if req.Config != nil && req.Config.MigrationsPath != "" {
		if err := m.db.RunMigrations(ctx, dbDSN, req.Config.MigrationsPath); err != nil {
			m.Destroy(ctx, env.ID)
			return nil, err
		}
	}

	// Calculate internal target (e.g. from first container or config)
	target := env.InternalTarget()

	// Register with proxy
	if err := m.proxy.RegisterRoute(ctx, env.Subdomain, target); err != nil {
		m.Destroy(ctx, env.ID)
		return nil, err
	}

	env.State = StateRunning
	if err := m.store.Save(ctx, env); err != nil {
		return nil, err
	}

	return env, nil
}

func (m *SimpleManager) startContainers(ctx context.Context, env *Environment, secrets map[string]string, config *EnvironmentConfig) ([]string, error) {
	// MVP Mock: Just start a simple container?
	// or Use Docker SDK to run an image.
	// For this code artifact, we'll just return a mock ID.
	// In real implementation, this parses docker-compose or runs specific images.
	return []string{"container-123"}, nil
}

func (m *SimpleManager) Hibernate(ctx context.Context, envID string) error {
	// Implementation from design doc
	return nil
}

func (m *SimpleManager) Wake(ctx context.Context, envID string) error {
	// Implementation from design doc
	return nil
}

func (m *SimpleManager) Destroy(ctx context.Context, envID string) error {
	// Implementation from design doc
	env, err := m.store.Get(ctx, envID)
	if err != nil {
		return err // Or ignore if not found
	}

	// Proxy deregister
	_ = m.proxy.DeregisterRoute(ctx, env.Subdomain)

	// DB destroy
	_ = m.db.Destroy(ctx, env.ID)

	// Docker cleanup (mock)

	env.State = StateDestroyed
	return m.store.Save(ctx, env)
}

func (m *SimpleManager) Get(ctx context.Context, envID string) (*Environment, error) {
	return m.store.Get(ctx, envID)
}

func (m *SimpleManager) List(ctx context.Context, filter *ListFilter) ([]*Environment, error) {
	// Mock
	return nil, nil
}

func (m *SimpleManager) RecordAccess(ctx context.Context, envID string) error {
	// Update LastAccessAt
	return nil
}

func (m *SimpleManager) FindIdle(ctx context.Context, threshold time.Duration) ([]*Environment, error) {
	return nil, nil
}

func (m *SimpleManager) FindExpired(ctx context.Context, maxLifetime time.Duration) ([]*Environment, error) {
	return nil, nil
}
