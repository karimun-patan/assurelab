package main

import (
	"context"
	"net/http"

	"ukiran.com/assurelab/internal/models"
)

type contextKey string

const userCtxKey = contextKey("user")

func (app *application) contextSetUser(
	r *http.Request,
	user *models.User,
) *http.Request {
	ctx := context.WithValue(r.Context(), userCtxKey, user)
	return r.WithContext(ctx)
}

func (app *application) contextGetUser(r *http.Request) *models.User {
	user, ok := r.Context().Value(userCtxKey).(*models.User)
	if !ok {
		return nil
	}
	return user
}

func (app *application) isAuthenticated(r *http.Request) bool {
	return app.contextGetUser(r) != nil
}
