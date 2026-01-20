package store

import (
	"context"
	"encoding/json"
	"fmt"
	"stagefast/pkg/environment"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{client: client}
}

func (r *RedisStore) Save(ctx context.Context, env *environment.Environment) error {
	data, err := json.Marshal(env)
	if err != nil {
		return err
	}
	// Key: env:{id}
	return r.client.Set(ctx, fmt.Sprintf("env:%s", env.ID), data, 0).Err()
}

func (r *RedisStore) Get(ctx context.Context, envID string) (*environment.Environment, error) {
	data, err := r.client.Get(ctx, fmt.Sprintf("env:%s", envID)).Bytes()
	if err != nil {
		return nil, err
	}
	var env environment.Environment
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, err
	}
	return &env, nil
}

func (r *RedisStore) GetBySubdomain(ctx context.Context, subdomain string) (*environment.Environment, error) {
	// In a real app we'd have a secondary index or lookup
	// For now, let's assume we can scan or the ID is derived?
	// This is a placeholder.
	return nil, fmt.Errorf("not implemented")
}
