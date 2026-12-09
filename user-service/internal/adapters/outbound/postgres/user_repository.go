package postgres

import (
	"context"
	"errors"
	"fmt"
	"user-service/internal/core/corerrors"
	"user-service/internal/core/domain"
	"user-service/internal/core/ports/outbound"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresUserRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresUserRepository(pool *pgxpool.Pool) PostgresUserRepository {
	return PostgresUserRepository{
		pool: pool,
	}
}

func (r PostgresUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	query := `
	SELECT EXISTS (
		SELECT 1
		FROM users
		WHERE email = $1
		)
	`

	var exists bool

	err := r.pool.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("query user exists by email: %w", err)
	}

	return exists, nil

}

func (r PostgresUserRepository) Save(ctx context.Context, user domain.User) error {
	query := `
	INSERT INTO users (id, email, login, password_hash)
	VALUES ($1, $2, $3, $4)
	`

	_, err := r.pool.Exec(ctx, query, user.ID, user.Email, user.Login, user.PasswordHash)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return corerrors.ErrUserAlreadyExists
		}
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r PostgresUserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	query := `
	SELECT id, email, login, password_hash
	FROM users
	WHERE email = $1
	`

	var user domain.User

	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Login,
		&user.PasswordHash,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, corerrors.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (r PostgresUserRepository) GetByLogin(ctx context.Context, login string) (domain.User, error) {
	query := `
	SELECT id, email, login, password_hash
	FROM users
	WHERE login = $1
	`

	var user domain.User

	err := r.pool.QueryRow(ctx, query, login).Scan(
		&user.ID,
		&user.Email,
		&user.Login,
		&user.PasswordHash,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, corerrors.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

var _ outbound.ProfileUserRepository = (*PostgresUserRepository)(nil)

func (r PostgresUserRepository) GetByID(ctx context.Context, id string) (domain.User, error) {
	query := `
	SELECT id, email, login, password_hash
	FROM users
	WHERE id = $1
	`

	var user domain.User

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Login,
		&user.PasswordHash,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, corerrors.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("query user by id: %w", err)
	}
	return user, nil
}

var _ outbound.PasswordUserRepository = (*PostgresUserRepository)(nil)

func (r PostgresUserRepository) UpdatePassword(ctx context.Context, id string, passwordHash string) error {
	query := `
	UPDATE users
	SET password_hash = $2
	WHERE id = $1
	`

	tag, err := r.pool.Exec(ctx, query, id, passwordHash)
	if err != nil {
		return fmt.Errorf("update user password: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return corerrors.ErrUserNotFound
	}
	return nil
}
