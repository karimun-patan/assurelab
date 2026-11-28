package main

import (
	"errors"
	"net/http"
	"strings"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
	"ukiran.com/assurelab/internal/models"
	"ukiran.com/assurelab/ui/pages"
)

func (app *application) loginPageHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	data := app.NewTemplateData(r)
	if err := pages.LoginPage(data).Render(r.Context(), w); err != nil {
		app.serverError(w, r, err)
	}
}

func (app *application) loginPostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if err := r.ParseForm(); err != nil {
		http.Error(
			w,
			http.StatusText(http.StatusBadRequest),
			http.StatusBadRequest,
		)
		return
	}

	email := strings.TrimSpace(r.PostFormValue("email"))
	password := r.PostFormValue("password")

	user, err := app.models.Users.GetByEmail(r.Context(), email)
	if err != nil {
		if errors.Is(err, models.ErrRecordNotFound) {
			data := app.NewTemplateData(r)
			data.Flash = "Invalid email or password"
			w.WriteHeader(http.StatusUnprocessableEntity)
			_ = pages.LoginPage(data).Render(r.Context(), w)
			return
		}
		app.serverError(w, r, err)
		return
	}

	ok, err := user.Password.Matches(password)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	if !ok {
		data := app.NewTemplateData(r)
		data.Flash = "Invalid email or password"
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = pages.LoginPage(data).Render(r.Context(), w)
		return
	}

	if err := app.sessionManager.RenewToken(r.Context()); err != nil {
		app.serverError(w, r, err)
		return
	}

	app.sessionManager.Put(r.Context(), "userID", user.ID)
	app.sessionManager.Put(r.Context(), "flash", "Logged in successfully")

	if user.Role == models.RoleInspector {
		http.Redirect(w, r, "/inspector/queue", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (app *application) logoutPostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if err := app.sessionManager.RenewToken(r.Context()); err != nil {
		app.serverError(w, r, err)
		return
	}
	app.sessionManager.Remove(r.Context(), "userID")
	app.sessionManager.Put(r.Context(), "flash", "You have been logged out")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (app *application) registerPageHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	data := app.NewTemplateData(r)
	if err := pages.RegisterPage(data).Render(r.Context(), w); err != nil {
		app.serverError(w, r, err)
	}
}

func (app *application) registerPagePostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if err := r.ParseForm(); err != nil {
		http.Error(
			w,
			http.StatusText(http.StatusBadRequest),
			http.StatusBadRequest,
		)
		return
	}

	email := strings.TrimSpace(r.PostFormValue("email"))
	passwd := r.PostFormValue("password")

	if email == "" || len(passwd) < 8 {
		data := app.NewTemplateData(r)
		data.Flash = "Valid email and a password of at least 8 characters are required."
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = pages.RegisterPage(data).Render(r.Context(), w)
		return
	}

	user := &models.User{
		ID:    uuid.New().String(),
		Email: email,
		Role:  models.RoleTechnician, // hardcoded: never trust client input for role
	}
	if err := user.Password.Set(passwd); err != nil {
		app.serverError(w, r, err)
		return
	}

	if err := app.models.Users.Insert(r.Context(), user); err != nil {
		// If email already exists (Postgres unique violation 23505), show a friendly flash
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			data := app.NewTemplateData(r)
			data.Flash = "An account with that email already exists."
			w.WriteHeader(http.StatusUnprocessableEntity)
			_ = pages.RegisterPage(data).Render(r.Context(), w)
			return
		}
		app.serverError(w, r, err)
		return
	}

	app.sessionManager.Put(
		r.Context(),
		"flash",
		"Technician account created. Please log in.",
	)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
