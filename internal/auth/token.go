package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type TokenRecord struct {
	Token     string    `json:"token"`
	AccountID string    `json:"account_id"`
	Label     string    `json:"label"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	redis *redis.Client
}

func NewStore(redisAddr string) *Store {
	return &Store{
		redis: redis.NewClient(&redis.Options{Addr: redisAddr}),
	}
}

func (s *Store) tokenKey(token string) string {
	return "turbotunnel:auth:token:" + token
}

func (s *Store) CreateToken(ctx context.Context, accountID string, label string) (*TokenRecord, error) {
	raw, err := randomHex(16)
	if err != nil {
		return nil, err
	}

	record := &TokenRecord{
		Token:     "tt_" + raw,
		AccountID: strings.TrimSpace(accountID),
		Label:     strings.TrimSpace(label),
		CreatedAt: time.Now().UTC(),
	}

	data, err := json.Marshal(record)
	if err != nil {
		return nil, err
	}

	if err := s.redis.Set(ctx, s.tokenKey(record.Token), data, 0).Err(); err != nil {
		return nil, err
	}

	return record, nil
}

func (s *Store) ValidateToken(ctx context.Context, token string) (*TokenRecord, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, nil
	}

	data, err := s.redis.Get(ctx, s.tokenKey(token)).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var record TokenRecord
	if err := json.Unmarshal([]byte(data), &record); err != nil {
		return nil, err
	}

	return &record, nil
}

func randomHex(bytesLen int) (string, error) {
	buf := make([]byte, bytesLen)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
