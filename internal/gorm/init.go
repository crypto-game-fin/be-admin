package gorm

import (
	"crypto-gambling-admin/internal/gorm/repositories"
)

func Init() {
	if err := ConnectDb(); err != nil {
		panic(err)
	}
	if err := repositories.Init(Db.Db); err != nil {
		panic(err)
	}
}
