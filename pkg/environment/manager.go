package environment

import (
	"context"
	"time"
)

// EnvironmentState represents the lifecycle state
type EnvironmentState string

const (
	StateProvisioning EnvironmentState = "provisioning"
	StateRunning      EnvironmentState = "running"
	StateHibernating  EnvironmentState = "hibernating"
	StateHibernated   EnvironmentState = "hibernated"
	StateWaking       EnvironmentState = "waking"
	StateDestroying   EnvironmentState = "destroying"
	StateDestroyed    EnvironmentState = "destroyed"
	StateError        EnvironmentState = "error"
)

// Environment represents a preview environment instance
type Environment struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	PRNumber     int               `json:"pr_number"`
	RepoFullName string            `json:"repo_full_name"`
	Branch       string            `json:"branch"`
	CommitSHA    string            `json:"commit_sha"`
	State        EnvironmentState  `json:"state"`
	Subdomain    string            `json:"subdomain"` // pr-123.tenant.stagefast.dev
	InternalIP   string            `json:"internal_ip"`
	InternalPort int               `json:"internal_port"`
	NetworkID    string            `json:"network_id"`
	ContainerIDs []string          `json:"container_ids"`
	VolumeIDs    []string          `json:"volume_ids"`
	DatabaseDSN  string            `json:"database_dsn"`
	CreatedAt    time.Time         `json:"created_at"`
	LastAccessAt time.Time         `json:"last_access_at"`
	HibernatedAt *time.Time        `json:"hibernated_at,omitempty"`
	Metadata     map[string]string `json:"metadata"`
}

// SpinUpRequest contains parameters for creating a new environment
type SpinUpRequest struct {
	TenantID     string
	PRNumber     int
	RepoFullName string
	Branch       string
	CommitSHA    string
	Config       *EnvironmentConfig
}

// EnvironmentConfig holds tenant-specific configuration
type EnvironmentConfig struct {
	DockerCompose    string            `json:"docker_compose"`
	EnvVars          map[string]string `json:"env_vars"`
	DatabaseTemplate string            `json:"database_template"`
	IdleTimeoutMins  int               `json:"idle_timeout_mins"`
	MaxLifetimeHrs   int               `json:"max_lifetime_hrs"`
	MigrationsPath   string            `json:"migrations_path"`
}

// ListFilter allows filtering environments
type ListFilter struct {
	TenantID string
	State    EnvironmentState
}

// Manager is the core interface for environment lifecycle
type Manager interface {
	// SpinUp creates a new preview environment from a PR
	// Target: < 3 seconds cold start
	SpinUp(ctx context.Context, req *SpinUpRequest) (*Environment, error)

	// Hibernate pauses an environment to save resources
	// Preserves container state via checkpoint (CRIU)
	Hibernate(ctx context.Context, envID string) error

	// Wake restores a hibernated environment
	// Target: < 1 second wake time
	Wake(ctx context.Context, envID string) error

	// Destroy tears down all resources completely
	// Ensures no resource leaks (networks, volumes, containers)
	Destroy(ctx context.Context, envID string) error

	// Get retrieves environment details
	Get(ctx context.Context, envID string) (*Environment, error)

	// List returns environments with filtering
	List(ctx context.Context, filter *ListFilter) ([]*Environment, error)

	// RecordAccess updates last access time (for idle detection)
	RecordAccess(ctx context.Context, envID string) error
	
	// FindIdle returns environments that have been inactive for longer than threshold
	FindIdle(ctx context.Context, threshold time.Duration) ([]*Environment, error)
	
	// FindExpired returns environments that have exceeded their max lifetime
	FindExpired(ctx context.Context, maxLifetime time.Duration) ([]*Environment, error)
}

// DatabaseManager handles ephemeral database provisioning
type DatabaseManager interface {
	// CloneTemplate creates a CoW clone of a template database
	// Uses ZFS snapshots for instant cloning
	CloneTemplate(ctx context.Context, templateName, cloneName string) (dsn string, err error)

	// RunMigrations applies pending migrations to a cloned DB
	RunMigrations(ctx context.Context, dsn string, migrationsPath string) error

	// SeedData applies seed data for the environment
	SeedData(ctx context.Context, dsn string, seedPath string) error

	// Destroy removes a cloned database
	Destroy(ctx context.Context, cloneName string) error
}

// ProxyConfigurator manages dynamic routing configuration
type ProxyConfigurator interface {
	// RegisterRoute adds a route for a new environment
	RegisterRoute(ctx context.Context, subdomain string, target string) error

	// UpdateRoute modifies an existing route
	UpdateRoute(ctx context.Context, subdomain string, route interface{}) error // simplified signature

	// DeregisterRoute removes a route
	DeregisterRoute(ctx context.Context, subdomain string) error
}

func (e *Environment) InternalTarget() string {
	// Helper to format the internal target URL
	// In reality this would likely use the internal IP and port
	return "http://" + e.InternalIP + ":" + "8080" // Simplified
}
