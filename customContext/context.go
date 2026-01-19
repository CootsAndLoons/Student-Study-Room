package customContext

import (
	"context"
	"studentStudyRoom/models"
)

type contextKey string

const UserKey contextKey = "user"

func AddUserToContext(ctx context.Context, user *models.User) context.Context {
	return context.WithValue(ctx, UserKey, user)
}

func GetUserContext(ctx context.Context) *models.User {
	user, ok := ctx.Value(UserKey).(*models.User)
	if !ok {
		return nil
	}
	return user
}

func UpdateUserInContext(ctx context.Context, user *models.User) context.Context {
	return context.WithValue(ctx, UserKey, user)
}
