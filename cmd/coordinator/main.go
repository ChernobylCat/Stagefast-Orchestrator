package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"stagefast/pkg/api"
	"stagefast/pkg/coordinator"
	"stagefast/pkg/database"
	"stagefast/pkg/environment"
	"stagefast/pkg/isolation"
	"stagefast/pkg/proxy"
	"stagefast/pkg/store"

	"github.com/docker/docker/client"
	"github.com/redis/go-redis/v9"
)

// Mock SecretGenerator for main wiring
type MockSecretGen struct{}
func (m *MockSecretGen) GenerateEnvironmentSecrets(ctx context.Context, envID string) (map[string]string, error) {
	return map[string]string{"DB_PASS": "secret"}, nil
}

func main() {
	ctx := context.Background()

	// 1. Redis
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("Warning: Redis connect failed: %v", err)
	}

	// 2. Docker
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Fatalf("Failed to create docker client: %v", err)
	}

	// 3. Components
	st := store.NewRedisStore(rdb)
	dbMgr := database.NewZFSManager("tank", "stagefast/templates", "stagefast/clones")
	proxyCfg := proxy.NewTraefikConfigurator(rdb, "stagefast")
	netIso := isolation.NewNetworkIsolator(cli)
	secrets := &MockSecretGen{}

	// 4. Manager
	envMgr := environment.NewManager(cli, st, dbMgr, proxyCfg, netIso, secrets)

	// 5. Coordinator
	coord := coordinator.NewCoordinator(envMgr, &coordinator.Config{})

	// 6. API
	webhookHandler := api.NewWebhookHandler(coord)
	http.Handle("/webhooks", webhookHandler)

	fmt.Println("StageFast Coordinator listening on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
