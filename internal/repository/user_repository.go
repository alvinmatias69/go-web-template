package repository

import (
	"context"
	"errors"

	"github.com/alvinmatias69/gotemplate/internal/constants"
	"github.com/alvinmatias69/gotemplate/internal/entity"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		pool: pool,
	}
}

func (r *UserRepository) Get(ctx context.Context) ([]entity.User, error) {
	rows, err := r.pool.Query(ctx, "SELECT id, username FROM mst")
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByName[entity.User])
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (entity.User, error) {
	var result entity.User
	rows, err := r.pool.Query(ctx, "SELECT id, username FROM mst WHERE username = $1", username)
	if err != nil {
		return result, err
	}

	result, err = pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[entity.User])
	if errors.Is(err, pgx.ErrNoRows) {
		return result, constants.UserNotFound
	}

	return result, err
}

func (r *UserRepository) Create(ctx context.Context, username string) (entity.User, error) {
	var result entity.User

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)

	var count uint64
	err = tx.QueryRow(ctx, "SELECT COUNT(id) FROM mst WHERE username = $1", username).Scan(&count)
	if err != nil {
		return result, err
	}

	if count > 0 {
		return result, constants.UserExists
	}

	rows, err := tx.Query(ctx, "INSERT INTO mst(username) VALUES ($1) RETURNING id, username", username)
	if err != nil {
		return result, err
	}

	result, err = pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[entity.User])
	if err != nil {
		return result, err
	}

	return result, tx.Commit(ctx)
}
