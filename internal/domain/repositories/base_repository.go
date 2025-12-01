// internal/domain/repositories/base_repository.go
package repositories

import (
	"context"

	"gorm.io/gorm"
)

type BaseRepository[T any] struct {
	db *gorm.DB
}

func NewBaseRepository[T any](db *gorm.DB) *BaseRepository[T] {
	return &BaseRepository[T]{db: db}
}

func (r *BaseRepository[T]) Create(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

func (r *BaseRepository[T]) FindByID(ctx context.Context, id uint) (*T, error) {
	var entity T
	err := r.db.WithContext(ctx).First(&entity, id).Error
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

func (r *BaseRepository[T]) Update(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Save(entity).Error
}

func (r *BaseRepository[T]) Delete(ctx context.Context, id uint) error {
	var entity T
	return r.db.WithContext(ctx).Delete(&entity, id).Error
}

// User-specific repository
// type UserRepository struct {
// 	*BaseRepository[models.User]
// }
//
// func NewUserRepository(db *gorm.DB) *UserRepository {
// 	baseRepo := NewBaseRepository[models.User](db)
// 	return &UserRepository{baseRepo}
// }
//
// func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
// 	var user models.User
// 	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &user, nil
// }
