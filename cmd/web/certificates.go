package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"ukiran.com/assurelab/internal/models"
)

func (app *application) certStorageDir() string {
	return getEnv("CERT_STORAGE_DIR", "storage/certs")
}

func (app *application) certPDFPath(certID string) string {
	return filepath.Join(app.certStorageDir(), certID+".pdf")
}

func (app *application) baseURL(r *http.Request) string {
	if configured := strings.TrimRight(
		getEnv("APP_BASE_URL", ""),
		"/",
	); configured != "" {
		return configured
	}
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s", scheme, r.Host)
}

func (app *application) approveInstrumentPostHandler(
	w http.ResponseWriter, r *http.Request,
) {
	id := chi.URLParam(r, "id")
	inspector := app.contextGetUser(r)

	if err := r.ParseForm(); err != nil {
		http.Error(
			w, http.StatusText(http.StatusBadRequest),
			http.StatusBadRequest,
		)
		return
	}

	calDateStr := strings.TrimSpace(r.PostFormValue("calibration_date"))
	expDateStr := strings.TrimSpace(r.PostFormValue("expiry_date"))

	calDate, err := time.Parse("2006-01-02", calDateStr)
	if err != nil {
		app.sessionManager.Put(
			r.Context(),
			"flash",
			"Invalid calibration date.",
		)
		http.Redirect(
			w,
			r,
			"/inspector/instruments/"+id+"/review",
			http.StatusSeeOther,
		)
		return
	}
	expDate, err := time.Parse("2006-01-02", expDateStr)
	if err != nil || expDate.Before(calDate) {
		app.sessionManager.Put(
			r.Context(),
			"flash",
			"Expiry date must be on or after calibration date.",
		)
		http.Redirect(
			w,
			r,
			"/inspector/instruments/"+id+"/review",
			http.StatusSeeOther,
		)
		return
	}

	readings := models.Readings{
		ReferenceStandard: strings.TrimSpace(
			r.PostFormValue("reference_standard"),
		),
		MeasuredValue: strings.TrimSpace(
			r.PostFormValue("measured_value"),
		),
		Tolerance: strings.TrimSpace(r.PostFormValue("tolerance")),
		Notes:     strings.TrimSpace(r.PostFormValue("notes")),
	}

	if readings.ReferenceStandard == "" || readings.MeasuredValue == "" ||
		readings.Tolerance == "" {
		app.sessionManager.Put(
			r.Context(),
			"flash",
			"Reference standard, measured value, and tolerance are required.",
		)
		http.Redirect(
			w,
			r,
			"/inspector/instruments/"+id+"/review",
			http.StatusSeeOther,
		)
		return
	}

	cert, err := app.models.Certificates.ApproveAndIssue(
		r.Context(),
		models.ApproveInput{
			InstrumentID:    id,
			CalibratedBy:    inspector.Email,
			CalibrationDate: calDate,
			ExpiryDate:      expDate,
			Readings:        readings,
			PDFPathBuilder:  app.certPDFPath,
		},
	)
	if err != nil {
		if errors.Is(err, models.ErrRecordNotFound) {
			app.sessionManager.Put(
				r.Context(),
				"flash",
				"Instrument not found.",
			)
			http.Redirect(w, r, "/inspector/queue", http.StatusSeeOther)
			return
		}
		app.sessionManager.Put(r.Context(), "flash", err.Error())
		http.Redirect(w, r, "/inspector/queue", http.StatusSeeOther)
		return
	}

	verifyURL := fmt.Sprintf("%s/verify/%s", app.baseURL(r), cert.ID)
	if err := generateCertificatePDF(cert, readings, verifyURL); err != nil {
		app.serverError(w, r, err)
		return
	}
	app.sessionManager.Put(
		r.Context(),
		"flash",
		fmt.Sprintf(
			"Approved & issued %s (%s).",
			cert.CertificateNumber,
			cert.TrackingNumber,
		),
	)
	http.Redirect(w, r, "/inspector/queue", http.StatusSeeOther)
}

func (app *application) revokeCertificatePostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	certID := chi.URLParam(r, "certID")

	if err := app.models.Certificates.Revoke(r.Context(), certID); err != nil {
		if errors.Is(err, models.ErrRecordNotFound) {
			app.sessionManager.Put(
				r.Context(),
				"flash",
				"Certificate not found or already revoked.",
			)
			http.Redirect(w, r, "/inspector/queue", http.StatusSeeOther)
			return
		}
		app.serverError(w, r, err)
		return
	}

	app.sessionManager.Put(r.Context(), "flash", "Certificate revoked.")
	http.Redirect(w, r, "/inspector/queue", http.StatusSeeOther)
}

func (app *application) downloadCertificateHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	certID := chi.URLParam(r, "certID")

	cert, err := app.models.Certificates.GetByID(r.Context(), certID)
	if err != nil {
		if errors.Is(err, models.ErrRecordNotFound) {
			http.NotFound(w, r)
			return
		}
		app.serverError(w, r, err)
		return
	}

	pdfPath := cert.PDFPath
	if pdfPath == "" {
		pdfPath = app.certPDFPath(cert.ID)
	}

	if _, err := os.Stat(pdfPath); errors.Is(err, os.ErrNotExist) {
		var readings models.Readings
		_ = json.Unmarshal(cert.ReadingsJSON, &readings)
		verifyURL := fmt.Sprintf("%s/verify/%s", app.baseURL(r), cert.ID)
		if genErr := generateCertificatePDF(
			cert,
			readings,
			verifyURL,
		); genErr != nil {
			app.serverError(w, r, genErr)
			return
		}
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set(
		"Content-Disposition",
		fmt.Sprintf(`inline; filename="%s.pdf"`, cert.CertificateNumber),
	)
	http.ServeFile(w, r, pdfPath)
}
