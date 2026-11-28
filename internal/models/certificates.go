package models

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Readings struct {
	ReferenceStandard string `json:"reference_standard"`
	MeasuredValue     string `json:"measured_value"`
	Tolerance         string `json:"tolerance"`
	Notes             string `json:"notes,omitempty"`
}

type Certificate struct {
	ID                string
	InstrumentID      string
	CertificateNumber string
	CalibratedBy      string
	CalibrationDate   time.Time
	ExpiryDate        time.Time
	ReadingsJSON      []byte
	PayloadHash       string
	PDFPath           string
	RevokedAt         *time.Time
	CreatedAt         time.Time

	// Joined fields for verification & PDF display
	TrackingNumber string
	InstrumentName string
	ModelNumber    string
	SerialNumber   string
	OwnerName      string
}

// deterministic pipe-delimited payload; if anyone mutates DB fields or
// readings, recomputed HMAC will not match PayloadHash.
func (c Certificate) CanonicalPayload() string {
	var r Readings
	_ = json.Unmarshal(c.ReadingsJSON, &r)
	b, _ := json.Marshal(r)
	return strings.Join([]string{
		c.ID,
		c.CertificateNumber,
		c.InstrumentID,
		c.TrackingNumber,
		c.SerialNumber,
		c.CalibratedBy,
		c.CalibrationDate.UTC().Format("2006-01-02"),
		c.ExpiryDate.UTC().Format("2006-01-02"),
		string(b),
	}, "|")
}

func ComputeHMAC(secret, payload string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func (c Certificate) VerifySignature(secret string) bool {
	if c.PayloadHash == "" {
		return false
	}
	expected := ComputeHMAC(secret, c.CanonicalPayload())
	return hmac.Equal([]byte(expected), []byte(c.PayloadHash))
}

func generateCertNumber() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return fmt.Sprintf("CERT-%s-%X", time.Now().Format("20060102"), b)
}

type CertificateModel struct {
	DB         *pgxpool.Pool
	HMACSecret string
}

type ApproveInput struct {
	InstrumentID    string
	CalibratedBy    string
	CalibrationDate time.Time
	ExpiryDate      time.Time
	Readings        Readings
	PDFPathBuilder  func(certID string) string
}

func (m CertificateModel) ApproveAndIssue(
	ctx context.Context, in ApproveInput,
) (*Certificate, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultDBTimeout)
	defer cancel()

	tx, err := m.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var inst Instrument
	err = tx.QueryRow(
		ctx,
		`SELECT id, tracking_number, instrument_name, model_number, serial_number, owner_name, status
		FROM instruments
		WHERE id = $1
		FOR UPDATE
	`,
		in.InstrumentID,
	).Scan(
		&inst.ID,
		&inst.TrackingNumber, &inst.InstrumentName, &inst.ModelNumber,
		&inst.SerialNumber, &inst.OwnerName, &inst.Status,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	if inst.Status != StatusPending {
		return nil, fmt.Errorf(
			"instrument status is %s, expected PENDING", inst.Status)
	}

	_, err = tx.Exec(ctx, `
		UPDATE instruments
		SET status = $1, rejection_reason = ''
		WHERE id = $2
	`, StatusApproved, inst.ID)
	if err != nil {
		return nil, err
	}

	readingsBytes, err := json.Marshal(in.Readings)
	if err != nil {
		return nil, err
	}

	certID := uuid.New().String()
	certNum := generateCertNumber()
	pdfPath := ""
	if in.PDFPathBuilder != nil {
		pdfPath = in.PDFPathBuilder(certID)
	}

	cert := &Certificate{
		ID:                certID,
		InstrumentID:      inst.ID,
		CertificateNumber: certNum,
		CalibratedBy:      in.CalibratedBy,
		CalibrationDate:   in.CalibrationDate,
		ExpiryDate:        in.ExpiryDate,
		ReadingsJSON:      readingsBytes,
		PDFPath:           pdfPath,
		TrackingNumber:    inst.TrackingNumber,
		InstrumentName:    inst.InstrumentName,
		ModelNumber:       inst.ModelNumber,
		SerialNumber:      inst.SerialNumber,
		OwnerName:         inst.OwnerName,
	}
	cert.PayloadHash = ComputeHMAC(m.HMACSecret, cert.CanonicalPayload())

	err = tx.QueryRow(ctx, `
		INSERT INTO certificates (
			id, instrument_id, certificate_number, calibrated_by,
			calibration_date, expiry_date, readings_json, payload_hash, pdf_path
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8, $9)
		RETURNING created_at
	`, cert.ID, cert.InstrumentID, cert.CertificateNumber,
		cert.CalibratedBy, cert.CalibrationDate, cert.ExpiryDate,
		string(cert.ReadingsJSON), cert.PayloadHash,
		cert.PDFPath,
	).Scan(&cert.CreatedAt)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return cert, nil
}

func (m CertificateModel) GetByID(
	ctx context.Context, certID string,
) (*Certificate, error) {
	query := `
		SELECT
			c.id, c.instrument_id, c.certificate_number, c.calibrated_by,
			c.calibration_date, c.expiry_date, c.readings_json, c.payload_hash,
			c.pdf_path, c.revoked_at, c.created_at,
			i.tracking_number, i.instrument_name, i.model_number,
            i.serial_number, i.owner_name
		FROM certificates c
		JOIN instruments i ON i.id = c.instrument_id
		WHERE c.id = $1
	`

	ctx, cancel := context.WithTimeout(ctx, defaultDBTimeout)
	defer cancel()

	var cert Certificate
	err := m.DB.QueryRow(ctx, query, certID).Scan(
		&cert.ID,
		&cert.InstrumentID, &cert.CertificateNumber, &cert.CalibratedBy,
		&cert.CalibrationDate, &cert.ExpiryDate, &cert.ReadingsJSON,
		&cert.PayloadHash, &cert.PDFPath, &cert.RevokedAt,
		&cert.CreatedAt, &cert.TrackingNumber, &cert.InstrumentName,
		&cert.ModelNumber, &cert.SerialNumber, &cert.OwnerName,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	return &cert, nil
}

func (m CertificateModel) Revoke(ctx context.Context, certID string) error {
	ctx, cancel := context.WithTimeout(ctx, defaultDBTimeout)
	defer cancel()

	tx, err := m.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var instrumentID string
	err = tx.QueryRow(ctx,
		`UPDATE certificates
        	SET revoked_at = NOW()
        	WHERE id = $1 AND revoked_at IS NULL
        	RETURNING instrument_id`, certID,
	).Scan(&instrumentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRecordNotFound
		}
		return err
	}

	_, err = tx.Exec(ctx,
		`UPDATE instruments SET status = $1 WHERE id = $2`,
		StatusRevoked, instrumentID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

type VerificationStatus string

const (
	VerifyValid    VerificationStatus = "VALID"
	VerifyTampered VerificationStatus = "TAMPERED"
	VerifyRevoked  VerificationStatus = "REVOKED"
	VerifyExpired  VerificationStatus = "EXPIRED"
)

type VerificationResult struct {
	Certificate *Certificate
	Readings    Readings
	Status      VerificationStatus
	ScanCount   int
}

func (m CertificateModel) LogAndCountVerification(
	ctx context.Context, certID, ipAddress, userAgent string,
) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultDBTimeout)
	defer cancel()

	logID := uuid.New().String()
	_, err := m.DB.Exec(ctx, `
		INSERT INTO verification_logs (id, certificate_id, ip_address, user_agent)
		VALUES ($1, $2, $3, $4)
	`, logID, certID, ipAddress, userAgent)
	if err != nil {
		return 0, err
	}

	var count int
	err = m.DB.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM verification_logs
		WHERE certificate_id = $1
	`, certID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
