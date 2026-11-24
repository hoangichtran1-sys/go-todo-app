package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hoangichtran1-sys/go-todo-app/internal/repository"
	"github.com/redis/go-redis/v9"
)

type svc struct {
	repo *repository.Queries
	store *redis.Client
}

func NewService(repo *repository.Queries, store *redis.Client) *svc {
	return &svc{
		repo: repo,
		store: store,
	}
}

func (s *svc) FindByEmail(ctx context.Context, email string) (repository.User, error) {
	return s.repo.FindUserByEmail(ctx, email)
}

func (s *svc) CreateUserNormal(ctx context.Context, data repository.InsertUserNormalParams) (repository.InsertUserNormalRow, error) {
	return s.repo.InsertUserNormal(ctx, data)
}

func (s *svc) CreateUserGuest(ctx context.Context, data repository.InsertUserGuestParams) (repository.InsertUserGuestRow, error) {
	return s.repo.InsertUserGuest(ctx, data)
}

func (s *svc) FindByID(ctx context.Context, id string) (repository.FindUserByIDRow, error) {
	parseId, err := uuid.Parse(id)

	if err != nil {
		return repository.FindUserByIDRow{}, err
	}
	return s.repo.FindUserByID(ctx, parseId)
}

func (s *svc) AddToBlacklist(ctx context.Context, key string, expires time.Duration) error {
	return s.store.Set(ctx, key, "revoked", expires).Err()
}

func (s *svc) AddToListBan(ctx context.Context, email string) error {
	return s.store.SAdd(ctx, "list-ban:email", email).Err()
}

func (s *svc) ShowListBan(ctx context.Context) ([]string, error) {
	return s.store.SMembers(ctx, "list-ban:email").Result()
}