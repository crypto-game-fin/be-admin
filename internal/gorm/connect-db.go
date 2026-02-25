package gorm

import (
	"crypto-gambling-admin/internal/gorm/models"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	_ "github.com/joho/godotenv/autoload"
)

type IDb interface {
	Health() map[string]string
	Close() error
}

type DbInstance struct {
	Db *gorm.DB
}

var (
	Database = os.Getenv("DB_NAME_DEV") // Default to dev database
	password = os.Getenv("DB_PASS")
	username = os.Getenv("DB_USER")
	port     = os.Getenv("DB_PORT")
	host     = os.Getenv("DB_HOST")
	Db       *DbInstance
)

func (db *DbInstance) Health() map[string]string {
	return map[string]string{"status": "ok"}
}

func (db *DbInstance) Close() error {
	log.Printf("Disconnected from database: %s", Database)
	sqlDB, err := db.Db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func ConnectDb() error {
	if Db != nil {
		return nil
	}

	dsn := "host=" + host + " user=" + username + " password=" + password + " dbname=" + Database + " port=" + port + " sslmode=disable TimeZone=Asia/Singapore"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{}) // add config later

	if err != nil {
		return err
	}

	db.AutoMigrate(&models.CryptoPocket{}, &models.Gather{}, &models.Payment{})

	Db = &DbInstance{
		Db: db,
	}

	return nil
}
