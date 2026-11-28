package models

import "github.com/jackc/pgx/v5/pgxpool"

type Models struct {
	Users        UserModel
	Instruments  InstrumentModel
	Certificates CertificateModel
}

func NewModels(db *pgxpool.Pool, hmacSecret string) Models {
	return Models{
		Users:       UserModel{DB: db},
		Instruments: InstrumentModel{DB: db},
		Certificates: CertificateModel{
			DB:         db,
			HMACSecret: hmacSecret,
		},
	}
}
