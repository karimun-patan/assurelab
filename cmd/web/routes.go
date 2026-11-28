package main

import (
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
	"ukiran.com/assurelab/internal/models"
	"ukiran.com/assurelab/ui"
)

func (app *application) routes() http.Handler {
	r := chi.NewRouter()

	r.Use(app.recoverPanic)
	r.Use(app.logRequest)
	r.Use(commonHeaders)

	assetsFS, err := fs.Sub(ui.Files, "assets")
	if err != nil {
		panic(err)
	}
	r.Handle(
		"/assets/*",
		http.StripPrefix("/assets/", http.FileServerFS(assetsFS)),
	)

	r.Group(func(r chi.Router) {
		r.Use(app.sessionManager.LoadAndSave)
		r.Use(app.authenticate)

		r.Get("/", app.homePageHandler)
		r.Get("/login", app.loginPageHandler)
		r.Post("/login", app.loginPostHandler)
		r.Get("/register", app.registerPageHandler)
		r.Post("/register", app.registerPagePostHandler)

		// Public QR/certificate verification route (no auth required)
		r.Get("/verify/{certID}", app.verifyCertificateHandler)

		// Any logged-in user (Technician or Inspector)
		r.Group(func(r chi.Router) {
			r.Use(app.requireAuth)

			r.Post("/logout", app.logoutPostHandler)
			r.Get("/dashboard", app.dashboardHandler)
			r.Get("/instruments/new", app.newInstrumentFormHandler)
			r.Post("/instruments", app.createInstrumentPostHandler)
			r.Get(
				"/certificates/{certID}/download",
				app.downloadCertificateHandler,
			)
		})

		// Inspector-only actions
		r.Route("/inspector", func(r chi.Router) {
			r.Use(app.requireAuth)
			r.Use(app.requireRole(models.RoleInspector))

			r.Get("/instruments/{id}/review", app.reviewInstrumentPageHandler)

			r.Get("/queue", app.inspectorQueueHandler)

			r.Post(
				"/instruments/{id}/approve",
				app.approveInstrumentPostHandler,
			)
			r.Post("/instruments/{id}/reject", app.rejectInstrumentPostHandler)

			r.Post(
				"/certificates/{certID}/revoke",
				app.revokeCertificatePostHandler,
			)
		})
	})

	return r
}
