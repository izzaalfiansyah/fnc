package main

import (
	"fmt"

	"fnc/db"
	"fnc/util"

	"gorm.io/gorm"
)

func migrateDB(client *gorm.DB) error {
	err := client.AutoMigrate(
		&db.User{},
		&db.Unit{},
		&db.Category{},
		&db.Product{},
		&db.ProductUnit{},
		&db.ProductStock{},
		&db.Sale{},
		&db.SaleItem{},
	)
	if err != nil {
		return err
	}

	return nil
}

func main() {
	util.Lifespan()

	migrateDB(db.Client)

	fmt.Println("Database migration completed")
}
