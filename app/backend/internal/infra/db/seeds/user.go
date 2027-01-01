package seeds

import (
	"context"
	"time"

	"fnc/internal/core/config"
	"fnc/internal/infra/db"
	"fnc/internal/shared/util/password"

	"gorm.io/gorm"
)

type UserSeeder struct{}

func (seeder *UserSeeder) Name() string {
	return "user seeder"
}

func (seeder *UserSeeder) Run(client *gorm.DB) error {
	ctx := context.Background()

	password, err := password.Hash(config.User.Password)
	if err != nil {
		return err
	}

	newUser := db.User{
		Name:            "FNC",
		Email:           config.User.Email,
		Password:        password,
		EmailVerifiedAt: time.Now(),
	}

	_, err = gorm.G[db.User](client).Where("email = ?", newUser.Email).First(ctx)
	if err == nil {
		return nil
	}

	gorm.G[db.User](client).Create(ctx, &newUser)

	return nil
}
