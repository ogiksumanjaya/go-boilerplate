package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// TokenStore orchestrates secure caching of temporary identities (like refresh tokens).
type TokenStore interface {
	StoreRefreshToken(ctx context.Context, userCode string, tokenHash string, ttl time.Duration) error
	ValidateRefreshToken(ctx context.Context, userCode string, tokenHash string) bool
	RevokeRefreshToken(ctx context.Context, userCode string, tokenHash string) error
	RevokeAllRefreshTokens(ctx context.Context, userCode string) error
}

type tokenStore struct {
	client *redis.Client
}

// NewTokenStore returns a new implementation of TokenStore using Redis.
func NewTokenStore(client *redis.Client) TokenStore {
	return &tokenStore{client: client}
}

func (s *tokenStore) key(userCode, tokenHash string) string {
	return fmt.Sprintf("refresh_token:%s:%s", userCode, tokenHash)
}

func (s *tokenStore) StoreRefreshToken(ctx context.Context, userCode string, tokenHash string, ttl time.Duration) error {
	return s.client.Set(ctx, s.key(userCode, tokenHash), "1", ttl).Err()
}

func (s *tokenStore) ValidateRefreshToken(ctx context.Context, userCode string, tokenHash string) bool {
	res, err := s.client.Exists(ctx, s.key(userCode, tokenHash)).Result()
	return err == nil && res > 0
}

func (s *tokenStore) RevokeRefreshToken(ctx context.Context, userCode string, tokenHash string) error {
	return s.client.Del(ctx, s.key(userCode, tokenHash)).Err()
}

func (s *tokenStore) RevokeAllRefreshTokens(ctx context.Context, userCode string) error {
	pattern := fmt.Sprintf("refresh_token:%s:*", userCode)
	iter := s.client.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		s.client.Del(ctx, iter.Val())
	}
	return iter.Err()
}
