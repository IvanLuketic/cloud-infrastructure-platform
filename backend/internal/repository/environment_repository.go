package repository

import (
    "context"
    "errors"

    "cloudops/backend/internal/models"
    "gorm.io/gorm"
)

type EnvironmentRepository struct {
    db *gorm.DB
}

func NewEnvironmentRepository(db *gorm.DB) *EnvironmentRepository {
    return &EnvironmentRepository{db: db}
}

func (r *EnvironmentRepository) Create(ctx context.Context, env *models.Environment) error {
    return r.db.WithContext(ctx).Create(env).Error
}

func (r *EnvironmentRepository) GetByID(ctx context.Context, id uint) (*models.Environment, error) {
    var env models.Environment
    err := r.db.WithContext(ctx).Preload("Deployments").First(&env, id).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, errors.New("environment not found")
        }
        return nil, err
    }
    return &env, nil
}

func (r *EnvironmentRepository) GetByUserID(ctx context.Context, userID uint) ([]models.Environment, error) {
    var envs []models.Environment
    err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&envs).Error
    return envs, err
}

func (r *EnvironmentRepository) Update(ctx context.Context, env *models.Environment) error {
    return r.db.WithContext(ctx).Save(env).Error
}

func (r *EnvironmentRepository) Delete(ctx context.Context, id uint) error {
    return r.db.WithContext(ctx).Delete(&models.Environment{}, id).Error
}

func (r *EnvironmentRepository) List(ctx context.Context) ([]models.Environment, error) {
    var envs []models.Environment
    err := r.db.WithContext(ctx).Find(&envs).Error
    return envs, err
}

func (r *EnvironmentRepository) GetByStatus(ctx context.Context, status string) ([]models.Environment, error) {
    var envs []models.Environment
    err := r.db.WithContext(ctx).Where("status = ?", status).Find(&envs).Error
    return envs, err
}
