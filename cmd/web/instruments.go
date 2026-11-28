package main

import (
	"net/http"
	"strconv"
	"strings"

	"ukiran.com/assurelab/internal/models"
	"ukiran.com/assurelab/ui/pages"
)

func (app *application) dashboardHandler(
	w http.ResponseWriter, r *http.Request,
) {
	user := app.contextGetUser(r)

	instruments, err := app.models.Instruments.ListByUser(r.Context(), user.ID)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	data := app.NewTemplateData(r)
	if err := pages.DashboardPage(data, instruments).Render(
		r.Context(), w); err != nil {
		app.serverError(w, r, err)
	}
}

func (app *application) newInstrumentFormHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	data := app.NewTemplateData(r)
	if err := pages.NewInstrumentPage(data).Render(
		r.Context(), w); err != nil {
		app.serverError(w, r, err)
	}
}

func (app *application) createInstrumentPostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if err := r.ParseForm(); err != nil {
		http.Error(
			w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest,
		)
		return
	}

	intervalDays := 365
	if rawDays := strings.TrimSpace(
		r.PostFormValue("calibration_interval_days"),
	); rawDays != "" {
		if parsed, err := strconv.Atoi(rawDays); err == nil && parsed > 0 {
			intervalDays = parsed
		}
	}

	inst := &models.Instrument{
		InstrumentName: strings.TrimSpace(
			r.PostFormValue("instrument_name"),
		),
		ModelNumber: strings.TrimSpace(
			r.PostFormValue("model_number"),
		),
		SerialNumber: strings.TrimSpace(
			r.PostFormValue("serial_number"),
		),
		OwnerName: strings.TrimSpace(
			r.PostFormValue("owner_name"),
		),
		TargetSpec: strings.TrimSpace(
			r.PostFormValue("target_spec"),
		),
		CalibrationIntervalDays: intervalDays,
		SubmittedBy:             app.contextGetUser(r).ID,
	}

	if inst.InstrumentName == "" || inst.ModelNumber == "" ||
		inst.SerialNumber == "" ||
		inst.OwnerName == "" {
		data := app.NewTemplateData(r)
		data.Flash = "All instrument fields are required."
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = pages.NewInstrumentPage(data).Render(r.Context(), w)
		return
	}

	if err := app.models.Instruments.Insert(r.Context(), inst); err != nil {
		app.serverError(w, r, err)
		return
	}

	app.sessionManager.Put(
		r.Context(),
		"flash",
		"Instrument submitted ("+inst.TrackingNumber+") — awaiting inspector review.",
	)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}
