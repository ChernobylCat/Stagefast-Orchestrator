package proxy

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// TraefikConfigurator manages Traefik's dynamic configuration via Redis
type TraefikConfigurator struct {
	redis     *redis.Client
	keyPrefix string
}

func NewTraefikConfigurator(rdb *redis.Client, prefix string) *TraefikConfigurator {
	return &TraefikConfigurator{
		redis:     rdb,
		keyPrefix: prefix,
	}
}

// Route represents a Traefik route configuration
type Route struct {
	Subdomain string `json:"subdomain"`
	Target    string `json:"target"` // e.g., "http://10.0.1.5:8080"
	State     string `json:"state"`  // running, hibernated
	TenantID  string `json:"tenant_id"`
	EnvID     string `json:"env_id"`
}

// RegisterRoute adds a new route to Traefik
func (t *TraefikConfigurator) RegisterRoute(ctx context.Context, subdomain string, target string) error {
	route := &Route{
		Subdomain: subdomain,
		Target:    target,
		State:     "running", // Default to running
	}
	// Store route data in Redis (Traefik polls this)
	key := fmt.Sprintf("%s:routes:%s", t.keyPrefix, route.Subdomain)
	data, _ := json.Marshal(route)

	if err := t.redis.Set(ctx, key, data, 0).Err(); err != nil {
		return err
	}

	// Also update the Traefik-native format
	return t.updateTraefikConfig(ctx, route)
}

func (t *TraefikConfigurator) UpdateRoute(ctx context.Context, subdomain string, routeInterface interface{}) error {
	route, ok := routeInterface.(*Route)
	if !ok {
		return fmt.Errorf("invalid route type")
	}
	return t.updateTraefikConfig(ctx, route)
}

func (t *TraefikConfigurator) DeregisterRoute(ctx context.Context, subdomain string) error {
	// Remove from customized route store
	key := fmt.Sprintf("%s:routes:%s", t.keyPrefix, subdomain)
	if err := t.redis.Del(ctx, key).Err(); err != nil {
		return err
	}

	// Remove Traefik specific keys
	routerKey := fmt.Sprintf("traefik/http/routers/%s", subdomain)
	serviceKey := fmt.Sprintf("traefik/http/services/%s/loadBalancer/servers/0/url", subdomain)
	
	// Pipeline deletion
	pipe := t.redis.Pipeline()
	pipe.Del(ctx, routerKey)
	pipe.Del(ctx, serviceKey)
	_, err := pipe.Exec(ctx)
	return err
}

func (t *TraefikConfigurator) updateTraefikConfig(ctx context.Context, route *Route) error {
	// Traefik HTTP Router
	routerKey := fmt.Sprintf("traefik/http/routers/%s", route.Subdomain)
	routerConfig := map[string]interface{}{
		"rule":    fmt.Sprintf("Host(`%s.stagefast.dev`)", route.Subdomain),
		"service": route.Subdomain,
		"middlewares": []string{
			"wake-check@redis",
			"tenant-headers@redis",
		},
	}
	routerData, _ := json.Marshal(routerConfig)

	if err := t.redis.Set(ctx, routerKey, routerData, 0).Err(); err != nil {
		return err
	}

	// Traefik Service
	serviceKey := fmt.Sprintf("traefik/http/services/%s/loadBalancer/servers/0/url", route.Subdomain)
	return t.redis.Set(ctx, serviceKey, route.Target, 0).Err()
}
