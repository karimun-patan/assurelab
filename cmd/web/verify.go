package main

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"ukiran.com/assurelab/internal/models"
	"ukiran.com/assurelab/ui/pages"
)

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}

	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		return xrip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (app *application) verifyCertificateHandler(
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

	scanCount, err := app.models.Certificates.LogAndCountVerification(
		r.Context(), certID, clientIP(r), r.UserAgent(),
	)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	var readings models.Readings
	_ = json.Unmarshal(cert.ReadingsJSON, &readings)

	status := models.VerifyValid
	switch {
	case cert.RevokedAt != nil:
		status = models.VerifyRevoked
	case !cert.VerifySignature(app.models.Certificates.HMACSecret):
		status = models.VerifyTampered
	case time.Now().After(cert.ExpiryDate.Add(24 * time.Hour)):
		status = models.VerifyExpired
	}

	result := models.VerificationResult{
		Certificate: cert,
		Readings:    readings,
		Status:      status,
		ScanCount:   scanCount,
	}

	data := app.NewTemplateData(r)
	if err := pages.VerifyCertificatePage(data, result).
		Render(r.Context(), w); err != nil {
		app.serverError(w, r, err)
	}
}
