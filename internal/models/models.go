package models

import "github.com/jackc/pgx/v5/pgxpool"

type Models struct {
	Users       UserModel
	Instruments InstrumentModel
}

func NewModels(db *pgxpool.Pool) Models {
	return Models{
		Users:       UserModel{DB: db},
		Instruments: InstrumentModel{DB: db},
	}
}
