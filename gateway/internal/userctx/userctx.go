package userctx

import "context"

type key struct{}

func WithUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, key{}, userID)
}

func UserID(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(key{}).(int64)
	return userID, ok && userID > 0
}
