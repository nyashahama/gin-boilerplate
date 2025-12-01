// internal/infrastructure/database/migrations.go
package database

import "job-matching/internal/domain/entities"

func RunMigrations(db *DB) error {
	return db.AutoMigrate(
		&entities.User{},
		&entities.RefreshToken{},
		// Add more entities here as your application grows
	)
}
