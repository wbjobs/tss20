package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"tss20/internal/config"
	"tss20/internal/network"
)

type RedisStore struct {
	client *redis.Client
	prefix string
	ctx    context.Context
}

func NewRedisStore(cfg *config.RedisConfig) (*RedisStore, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis connect failed: %w", err)
	}

	return &RedisStore{
		client: client,
		prefix: cfg.KeyPrefix,
		ctx:    ctx,
	}, nil
}

func (r *RedisStore) key(k string) string {
	return r.prefix + k
}

func (r *RedisStore) SaveMatchState(matchID string, state *network.MatchStateUpdate) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}

	key := r.key("match:" + matchID + ":state")
	return r.client.Set(r.ctx, key, data, 1*time.Hour).Err()
}

func (r *RedisStore) GetMatchState(matchID string) (*network.MatchStateUpdate, error) {
	key := r.key("match:" + matchID + ":state")
	data, err := r.client.Get(r.ctx, key).Bytes()
	if err != nil {
		return nil, err
	}

	var state network.MatchStateUpdate
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	return &state, nil
}

func (r *RedisStore) DeleteMatchState(matchID string) error {
	key := r.key("match:" + matchID + ":state")
	return r.client.Del(r.ctx, key).Err()
}

func (r *RedisStore) SavePlayerSession(playerID, sessionID string) error {
	key := r.key("player:" + playerID + ":session")
	return r.client.Set(r.ctx, key, sessionID, 24*time.Hour).Err()
}

func (r *RedisStore) GetPlayerSession(playerID string) (string, error) {
	key := r.key("player:" + playerID + ":session")
	return r.client.Get(r.ctx, key).Result()
}

func (r *RedisStore) DeletePlayerSession(playerID string) error {
	key := r.key("player:" + playerID + ":session")
	return r.client.Del(r.ctx, key).Err()
}

func (r *RedisStore) AddMatchPlayer(matchID, playerID string) error {
	key := r.key("match:" + matchID + ":players")
	return r.client.SAdd(r.ctx, key, playerID).Err()
}

func (r *RedisStore) RemoveMatchPlayer(matchID, playerID string) error {
	key := r.key("match:" + matchID + ":players")
	return r.client.SRem(r.ctx, key, playerID).Err()
}

func (r *RedisStore) GetMatchPlayers(matchID string) ([]string, error) {
	key := r.key("match:" + matchID + ":players")
	return r.client.SMembers(r.ctx, key).Result()
}

func (r *RedisStore) SetMatchTTL(matchID string, ttl time.Duration) error {
	key := r.key("match:" + matchID + ":state")
	return r.client.Expire(r.ctx, key, ttl).Err()
}

func (r *RedisStore) ListActiveMatches() ([]string, error) {
	pattern := r.key("match:*:state")
	var matchIDs []string

	iter := r.client.Scan(r.ctx, 0, pattern, 0).Iterator()
	for iter.Next(r.ctx) {
		key := iter.Val()
		var matchID string
		fmt.Sscanf(key, r.key("match:%s:state"), &matchID)
		matchIDs = append(matchIDs, matchID)
	}
	return matchIDs, iter.Err()
}

func (r *RedisStore) Close() error {
	return r.client.Close()
}
