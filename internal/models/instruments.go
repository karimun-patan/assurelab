package models

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InstrumentStatus string

const (
	StatusPending  InstrumentStatus = "PENDING"
	StatusApproved InstrumentStatus = "APPROVED"
	StatusRejected InstrumentStatus = "REJECTED"
	StatusRevoked  InstrumentStatus = "REVOKED"
)

type Instrument struct {
	ID                      string
	TrackingNumber          string
	InstrumentName          string
	ModelNumber             string
	SerialNumber            string
	OwnerName               string
	TargetSpec              string
	CalibrationIntervalDays int
	Status                  InstrumentStatus
	RejectionReason         string
	SubmittedBy             string
	CreatedAt               time.Time
	CertificateID           string
}

type InstrumentModel struct {
	DB *pgxpool.Pool
}

func generateTrackingNumber() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return fmt.Sprintf("TRK-%s-%X", time.Now().Format("20060102"), b)
}

func (m InstrumentModel) Insert(
	ctx context.Context, inst *Instrument,
) error {
	inst.ID = uuid.New().String()
	inst.TrackingNumber = generateTrackingNumber()
	inst.Status = StatusPending
	if inst.CalibrationIntervalDays <= 0 {
		inst.CalibrationIntervalDays = 365
	}

	query := `
		INSERT INTO instruments (
			id, tracking_number, instrument_name, model_number,
			serial_number, owner_name, target_spec, calibration_interval_days,
			status, submitted_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING created_at
	`

	ctx, cancel := context.WithTimeout(ctx, defaultDBTimeout)
	defer cancel()

	return m.DB.QueryRow(
		ctx,
		query,
		inst.ID,
		inst.TrackingNumber,
		inst.InstrumentName,
		inst.ModelNumber,
		inst.SerialNumber,
		inst.OwnerName,
		inst.TargetSpec,
		inst.CalibrationIntervalDays,
		inst.Status,
		inst.SubmittedBy,
	).Scan(&inst.CreatedAt)
}

func (m InstrumentModel) ListByUser(
	ctx context.Context, userID string,
) ([]Instrument, error) {
	query := `
		SELECT
			i.id, i.tracking_number, i.instrument_name, i.model_number,
			i.serial_number, i.owner_name, i.status, i.rejection_reason,
			i.submitted_by, i.created_at, COALESCE(c.id, '')
		FROM instruments i
		LEFT JOIN certificates c ON c.instrument_id = i.id
		WHERE i.submitted_by = $1
		ORDER BY i.created_at DESC
	`
	ctx, cancel := context.WithTimeout(ctx, defaultDBTimeout)
	defer cancel()
	rows, err := m.DB.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Instrument
	for rows.Next() {
		var inst Instrument
		err := rows.Scan(
			&inst.ID,
			&inst.TrackingNumber,
			&inst.InstrumentName,
			&inst.ModelNumber,
			&inst.SerialNumber,
			&inst.OwnerName,
			&inst.Status,
			&inst.RejectionReason,
			&inst.SubmittedBy,
			&inst.CreatedAt,
			&inst.CertificateID,
		)
		if err != nil {
			return nil, err
		}
		list = append(list, inst)
	}
	return list, rows.Err()
}

func (m InstrumentModel) GetByID(
	ctx context.Context, id string,
) (*Instrument, error) {
	query := `
		SELECT
			i.id, i.tracking_number, i.instrument_name, i.model_number,
			i.serial_number, i.owner_name, i.status, i.rejection_reason,
			i.submitted_by, i.created_at, COALESCE(c.id, '')
		FROM instruments i
		LEFT JOIN certificates c ON c.instrument_id = i.id
		WHERE i.id = $1
	`

	ctx, cancel := context.WithTimeout(ctx, defaultDBTimeout)
	defer cancel()

	var inst Instrument
	err := m.DB.QueryRow(ctx, query, id).Scan(
		&inst.ID,
		&inst.TrackingNumber, &inst.InstrumentName, &inst.ModelNumber,
		&inst.SerialNumber, &inst.OwnerName, &inst.Status, &inst.RejectionReason,
		&inst.SubmittedBy, &inst.CreatedAt, &inst.CertificateID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	return &inst, nil
}

func (m InstrumentModel) ListForInspector(
	ctx context.Context,
) ([]Instrument, error) {
	query := `
		SELECT
			i.id, i.tracking_number, i.instrument_name, i.model_number,
			i.serial_number, i.owner_name, i.status, i.rejection_reason,
			i.submitted_by, i.created_at, COALESCE(c.id, '')
		FROM instruments i
		LEFT JOIN certificates c ON c.instrument_id = i.id
		ORDER BY (i.status = 'PENDING') DESC, i.created_at DESC
	`

	ctx, cancel := context.WithTimeout(ctx, defaultDBTimeout)
	defer cancel()

	rows, err := m.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Instrument
	for rows.Next() {
		var inst Instrument
		err := rows.Scan(
			&inst.ID,
			&inst.TrackingNumber,
			&inst.InstrumentName,
			&inst.ModelNumber,
			&inst.SerialNumber,
			&inst.OwnerName,
			&inst.Status,
			&inst.RejectionReason,
			&inst.SubmittedBy,
			&inst.CreatedAt,
			&inst.CertificateID,
		)
		if err != nil {
			return nil, err
		}
		list = append(list, inst)
	}
	return list, rows.Err()
}

func (m InstrumentModel) Reject(ctx context.Context, id, reason string) error {
	query := `
		UPDATE instruments
		SET status = $1, rejection_reason = $2
		WHERE id = $3 AND status = 'PENDING'
	`
	ctx, cancel := context.WithTimeout(ctx, defaultDBTimeout)
	defer cancel()

	tag, err := m.DB.Exec(ctx, query, StatusRejected, reason, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRecordNotFound
	}
	return nil
}
