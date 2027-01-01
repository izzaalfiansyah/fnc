package main

import (
	"fmt"

	"fnc/internal/infra/db"
	"fnc/internal/shared/util"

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
		&db.Purchase{},
		&db.PurchaseItem{},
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
