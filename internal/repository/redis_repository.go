package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"notes-service/internal/models"

	"github.com/redis/go-redis/v9"
)

type RedisRepository struct {
	client *redis.Client
}

func NewRedisRepository(addr, password string, db int) *RedisRepository {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	return &RedisRepository{
		client: client,
	}
}

func (r *RedisRepository) CreateNote(ctx context.Context, note *models.Note) error {
	key := fmt.Sprintf("note:%s", note.ID)

	noteJSON, err := json.Marshal(note)
	if err != nil {
		return fmt.Errorf("failed to marshal note: %w", err)
	}

	return r.client.Set(ctx, key, noteJSON, 0).Err()
}

func (r *RedisRepository) GetNote(ctx context.Context, id string) (*models.Note, error) {
	key := fmt.Sprintf("note:%s", id)

	noteJSON, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("note not found")
		}
		return nil, fmt.Errorf("failed to get note: %w", err)
	}

	var note models.Note
	if err := json.Unmarshal([]byte(noteJSON), &note); err != nil {
		return nil, fmt.Errorf("failed to unmarshal note: %w", err)
	}

	return &note, nil
}

func (r *RedisRepository) UpdateNote(ctx context.Context, note *models.Note) error {
	key := fmt.Sprintf("note:%s", note.ID)

	noteJSON, err := json.Marshal(note)
	if err != nil {
		return fmt.Errorf("failed to marshal note: %w", err)
	}

	return r.client.Set(ctx, key, noteJSON, 0).Err()
}

func (r *RedisRepository) DeleteNote(ctx context.Context, id string) error {
	key := fmt.Sprintf("note:%s", id)
	return r.client.Del(ctx, key).Err()
}

func (r *RedisRepository) GetAllNotes(ctx context.Context) ([]*models.Note, error) {
	pattern := "note:*"
	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get keys: %w", err)
	}

	var notes []*models.Note
	for _, key := range keys {
		noteJSON, err := r.client.Get(ctx, key).Result()
		if err != nil {
			continue
		}

		var note models.Note
		if err := json.Unmarshal([]byte(noteJSON), &note); err != nil {
			continue
		}

		notes = append(notes, &note)
	}

	return notes, nil
}

func (r *RedisRepository) Close() error {
	return r.client.Close()
}
