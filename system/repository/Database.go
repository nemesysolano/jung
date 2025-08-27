package repository

import (
	"jung/env"

	"github.com/go-pg/pg/v10"
)

type DatabaseStruct struct {
	Environment *env.EnvironmentStruct
}

func NewDatabase(environment *env.EnvironmentStruct) *DatabaseStruct {
	return &DatabaseStruct{
		Environment: environment,
	}
}

func (db *DatabaseStruct) Connect() (*pg.DB, error) {

	return pg.Connect(&pg.Options{
		Addr:     db.Environment.PostgresHost,
		User:     db.Environment.PostgresUser,
		Password: db.Environment.PostgresPassword,
		Database: db.Environment.PostgresDatabase,
	}), nil
}
