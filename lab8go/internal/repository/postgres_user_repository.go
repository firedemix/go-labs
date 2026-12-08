package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"lab8/internal/model"
)

type PostgresUserRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{pool: pool}
}

func (r *PostgresUserRepository) Create(ctx context.Context, u *model.User) error {
	q := `INSERT INTO users (name, email, age)
	      VALUES ($1, $2, $3)
	      RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, q, u.Name, u.Email, u.Age).
		Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			return fmt.Errorf("email already exists: %w", err)
		}
		return err
	}
	return nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	q := `SELECT id, name, email, age, created_at, updated_at FROM users WHERE id = $1`
	var u model.User
	err := r.pool.QueryRow(ctx, q, id).
		Scan(&u.ID, &u.Name, &u.Email, &u.Age, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PostgresUserRepository) List(ctx context.Context, f model.ListFilter) ([]model.User, int, error) {
	where := []string{"1=1"}
	args := []any{}
	i := 1

	if f.Name != "" {
		where = append(where, fmt.Sprintf("name ILIKE $%d", i))
		args = append(args, "%"+f.Name+"%")
		i++
	}
	if f.MinAge != nil {
		where = append(where, fmt.Sprintf("age >= $%d", i))
		args = append(args, *f.MinAge)
		i++
	}
	if f.MaxAge != nil {
		where = append(where, fmt.Sprintf("age <= $%d", i))
		args = append(args, *f.MaxAge)
		i++
	}

	whereSQL := strings.Join(where, " AND ")

	// total count
	var total int
	countQ := "SELECT COUNT(*) FROM users WHERE " + whereSQL
	if err := r.pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// page
	q := fmt.Sprintf(`SELECT id, name, email, age, created_at, updated_at
	                  FROM users WHERE %s
	                  ORDER BY id
	                  LIMIT $%d OFFSET $%d`, whereSQL, i, i+1)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Age, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}

func (r *PostgresUserRepository) Update(ctx context.Context, u *model.User) error {
	q := `UPDATE users SET name=$1, email=$2, age=$3, updated_at=now()
	      WHERE id=$4 RETURNING updated_at`
	err := r.pool.QueryRow(ctx, q, u.Name, u.Email, u.Age, u.ID).Scan(&u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("email already exists: %w", err)
		}
		return err
	}
	return nil
}

func (r *PostgresUserRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}