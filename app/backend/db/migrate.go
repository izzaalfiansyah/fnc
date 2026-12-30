package db

import (
	"log"

	"gorm.io/gorm"
)

func MigrateDB(db *gorm.DB) error {
	err := db.AutoMigrate(
		&User{},
		&Unit{},
		&Category{},
		&Product{},
		&ProductUnit{},
		&ProductStock{},
		&Sale{},
		&SaleItem{},
	)
	if err != nil {
		return err
	}

	log.Println("Database migration completed successfully")
	return nil
}
