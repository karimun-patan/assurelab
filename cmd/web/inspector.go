package main

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"ukiran.com/assurelab/internal/models"
	"ukiran.com/assurelab/ui/pages"
)

func (app *application) inspectorQueueHandler(
	w http.ResponseWriter, r *http.Request,
) {
	instruments, err := app.models.Instruments.ListForInspector(r.Context())
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	data := app.NewTemplateData(r)
	if err := pages.InspectorQueuePage(data, instruments).Render(
		r.Context(), w); err != nil {
		app.serverError(w, r, err)
	}
}

func (app *application) reviewInstrumentPageHandler(
	w http.ResponseWriter, r *http.Request,
) {
	id := chi.URLParam(r, "id")
	inst, err := app.models.Instruments.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrRecordNotFound) {
			http.NotFound(w, r)
			return
		}
		app.serverError(w, r, err)
		return
	}

	if inst.Status != models.StatusPending {
		app.sessionManager.Put(
			r.Context(), "flash", "Instrument is no longer pending review.",
		)
		http.Redirect(w, r, "/inspector/queue", http.StatusSeeOther)
		return
	}

	interval := inst.CalibrationIntervalDays
	if interval <= 0 {
		interval = 365
	}
	today := time.Now().Format("2006-01-02")
	defaultExpiry := time.Now().AddDate(0, 0, interval).Format("2006-01-02")

	data := app.NewTemplateData(r)
	if err := pages.ReviewInstrumentPage(data, *inst, today, defaultExpiry).
		Render(r.Context(), w); err != nil {
		app.serverError(w, r, err)
	}
}

func (app *application) rejectInstrumentPostHandler(
	w http.ResponseWriter, r *http.Request,
) {
	id := chi.URLParam(r, "id")
	if err := r.ParseForm(); err != nil {
		http.Error(
			w,
			http.StatusText(http.StatusBadRequest),
			http.StatusBadRequest,
		)
		return
	}

	reason := strings.TrimSpace(r.PostFormValue("rejection_reason"))
	if reason == "" {
		reason = "Failed tolerance check during inspection"
	}

	err := app.models.Instruments.Reject(r.Context(), id, reason)
	if err != nil {
		if errors.Is(err, models.ErrRecordNotFound) {
			app.sessionManager.Put(
				r.Context(),
				"flash", "Instrument not found or already reviewed.",
			)
			http.Redirect(w, r, "/inspector/queue", http.StatusSeeOther)
			return
		}
		app.serverError(w, r, err)
		return
	}

	app.sessionManager.Put(r.Context(), "flash", "Instrument rejected.")
	http.Redirect(w, r, "/inspector/queue", http.StatusSeeOther)
}
