package repository

import (
	"context"
	"time"

	db "github.com/example/user-dob-api/db/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

type UserRepository struct {
	queries db.Querier
}

func NewUserRepository(queries db.Querier) *UserRepository {
	return &UserRepository{queries: queries}
}

func (r *UserRepository) Create(ctx context.Context, name string, dob time.Time) (db.User, error) {
	return r.queries.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob:  pgtype.Date{Time: dob, Valid: true},
	})
}

func (r *UserRepository) GetByID(ctx context.Context, id int32) (db.User, error) {
	return r.queries.GetUser(ctx, id)
}

func (r *UserRepository) Update(ctx context.Context, id int32, name string, dob time.Time) (db.User, error) {
	return r.queries.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  pgtype.Date{Time: dob, Valid: true},
	})
}

func (r *UserRepository) Delete(ctx context.Context, id int32) error {
	if _, err := r.queries.GetUser(ctx, id); err != nil {
		return err
	}
	return r.queries.DeleteUser(ctx, id)
}

func (r *UserRepository) List(ctx context.Context, limit, offset int32) ([]db.User, error) {
	return r.queries.ListUsers(ctx, db.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
}
