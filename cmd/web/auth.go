package main

import (
	"errors"
	"net/http"
	"strings"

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
