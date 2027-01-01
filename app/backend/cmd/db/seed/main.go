package main

import (
	"fmt"

	"fnc/internal/infra/db"
	"fnc/internal/infra/db/seeds"
	"fnc/internal/shared/util"

	"gorm.io/gorm"
)

type SeedRunner interface {
	Name() string
	Run(db *gorm.DB) error
}

func seedDB(db *gorm.DB) {
	seeders := []SeedRunner{
		new(seeds.UserSeeder),
	}

	for _, seeder := range seeders {
		err := seeder.Run(db)

		if err == nil {
			fmt.Printf("%s seeder migrated.\n", seeder.Name())
		} else {
			fmt.Printf("%s seeder failed. Error: %s.\n", seeder.Name(), err.Error())
		}
	}
}

func main() {
	util.Lifespan()

	seedDB(db.Client)

	fmt.Println("Database seeds completed")
}
