package repository

import (
	"context"
	"log"
	"time"

	db "ainyx.com/db/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	q *db.Queries
}


type UpdateUserRequest struct {
	Name string `json:"name" validate:"min=2"`
	DOB  string `json:"dob" validate:"datetime=2006-01-02"`
}

func New(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{q: db.New(pool)}
}

func (r *UserRepository) Create(ctx context.Context, name string, dob string) (*db.User, error) {
	t, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return nil, err
	}

	pgDob := pgtype.Date{Time: t, Valid: true}

	u, err := r.q.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob:  pgDob,
	})
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Get(ctx context.Context, id int32) (db.User, error) {
	return r.q.GetUserByID(ctx, id)
}

func (r *UserRepository) List(ctx context.Context, limit, offset int32) ([]db.User, error) {
	return r.q.ListUsers(ctx, db.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
}

func (r *UserRepository) Update(ctx context.Context, id int32, req UpdateUserRequest) (db.User, error) {
	var (
		name *string
		dob  *pgtype.Date
	)
	var user, err = r.q.GetUserByID(ctx, id)
	log.Print("USER : ", user)

	if err != nil {
		return db.User{}, err
	}
	name = &user.Name	
	dob = &user.Dob
	
	if req.Name != "" {
		name = &req.Name
	}
	if req.DOB != "" {
		t, err := time.Parse("2006-01-02", req.DOB)
		if err != nil {
			return db.User{}, err
		}
		pgDob := pgtype.Date{Time: t, Valid: true}
		dob = &pgDob
	}

	log.Print(" Name : ", *name, " DOB : ", *dob)

	return r.q.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: *name,
		Dob:  *dob,
	})
}

func (r *UserRepository) Delete(ctx context.Context, id int32) error {
	return r.q.DeleteUser(ctx, id)
}