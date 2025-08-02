package user

import (
	"context"
	surrealdb "github.com/surrealdb/surrealdb.go"
	"github.com/surrealdb/surrealdb.go/pkg/models"
	sc "whatever/schema"
)

func CreateUser(db *surrealdb.DB, user sc.UserIn) (sc.User, error) {
	createdUser, err := surrealdb.Create[sc.UserEntity](context.Background(), db, models.Table("users"), user)
	if err != nil {
		return sc.User{}, err
	}
	us := sc.User{
		Email: createdUser.Email,
		Name:  createdUser.Name,
		ID:    createdUser.Record.ID,
	}
	return us, nil
}

func FindUsers(db *surrealdb.DB) ([]sc.User, error) {
	users, err := surrealdb.Select[[]sc.UserEntity](context.Background(), db, "users")

	if err != nil {
		return nil, err
	}

	uso := make([]sc.User, 0, len(*users))

	for _, user := range *users {
		us := sc.User{
			Email: user.Email,
			Name:  user.Name,
			ID:    user.Record.ID,
		}
		uso = append(uso, us)
	}

	return uso, nil
}
