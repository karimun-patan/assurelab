package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/code"
	"github.com/johnfercher/maroto/v2/pkg/components/col"
	"github.com/johnfercher/maroto/v2/pkg/components/row"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/core"
	"github.com/johnfercher/maroto/v2/pkg/props"
	"ukiran.com/assurelab/internal/models"
)

func generateCertificatePDF(
	cert *models.Certificate,
	readings models.Readings,
	verifyURL string,
) error {
	if err := os.MkdirAll(filepath.Dir(cert.PDFPath), 0o755); err != nil {
		return err
	}

	cfg := config.NewBuilder().
		WithPageNumber(). // A4 is the default page size in Maroto
		Build()

	m := maroto.New(cfg)

	gray := &props.Color{Red: 100, Green: 100, Blue: 100}

	// Header
	m.AddRows(
		row.New(12).Add(
			text.NewCol(12, "AssureLab — Calibration Certificate", props.Text{
				Size:  18,
				Style: fontstyle.Bold,
			}),
		),
		row.New(8).Add(
			text.NewCol(
				12,
				"Certificate #: "+cert.CertificateNumber+"   |   Tracking #: "+cert.TrackingNumber,
				props.Text{
					Size:  10,
					Color: gray,
				},
			),
		),
		row.New(4).Add(col.New(12)), // spacer
	)

	// Instrument Details
	m.AddRows(
		row.New(9).Add(
			text.NewCol(12, "Instrument Details", props.Text{
				Size:  12,
				Style: fontstyle.Bold,
			}),
		),
	)

	detailRows := [][2]string{
		{"Instrument Name:", cert.InstrumentName},
		{"Model Number:", cert.ModelNumber},
		{"Serial Number:", cert.SerialNumber},
		{"Owner / Client:", cert.OwnerName},
		{"Calibrated By:", cert.CalibratedBy},
		{"Calibration Date:", cert.CalibrationDate.Format("2006-01-02")},
		{"Valid Until:", cert.ExpiryDate.Format("2006-01-02")},
	}
	m.AddRows(kvRows(detailRows)...)

	// Calibration Readings
	m.AddRows(
		row.New(4).Add(col.New(12)), // spacer
		row.New(9).Add(
			text.NewCol(12, "Calibration Readings", props.Text{
				Size:  12,
				Style: fontstyle.Bold,
			}),
		),
	)

	readingRows := [][2]string{
		{"Reference Standard:", readings.ReferenceStandard},
		{"Measured Value:", readings.MeasuredValue},
		{"Tolerance:", readings.Tolerance},
	}
	if readings.Notes != "" {
		readingRows = append(readingRows, [2]string{"Notes:", readings.Notes})
	}
	m.AddRows(kvRows(readingRows)...)

	// Verification QR + Hash block (replaces manual GetY / SetXY / SetX)
	m.AddRows(
		row.New(6).Add(col.New(12)), // spacer
		row.New(45).Add(
			code.NewQrCol(4, verifyURL, props.Rect{
				Center:  true,
				Percent: 85,
			}),
			col.New(8).Add(
				text.New("Scan QR or visit verification URL:", props.Text{
					Size:  10,
					Style: fontstyle.Bold,
					Top:   2,
				}),
				text.New(verifyURL, props.Text{
					Size: 9,
					Top:  8,
				}),
				text.New("HMAC-SHA256 Digest:", props.Text{
					Size:  9,
					Style: fontstyle.Bold,
					Top:   15,
				}),
				text.New(cert.PayloadHash, props.Text{
					Size:   7.5,
					Family: "courier",
					Top:    21,
				}),
			),
		),
	)

	doc, err := m.Generate()
	if err != nil {
		return fmt.Errorf("pdf generate failed: %w", err)
	}

	if err := doc.Save(cert.PDFPath); err != nil {
		return fmt.Errorf("pdf save failed: %w", err)
	}

	return nil
}

func kvRows(pairs [][2]string) []core.Row {
	rows := make([]core.Row, 0, len(pairs))
	for _, p := range pairs {
		rows = append(rows, row.New(6.5).Add(
			text.NewCol(4, p[0], props.Text{Size: 10}),
			text.NewCol(8, p[1], props.Text{Size: 10}),
		))
	}
	return rows
}
