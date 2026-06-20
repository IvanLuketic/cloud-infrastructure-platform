package repository

import (
    "context"
    "errors"

    "cloudops/backend/internal/models"
    "gorm.io/gorm"
)

type DeploymentRepository struct {
    db *gorm.DB
}

func NewDeploymentRepository(db *gorm.DB) *DeploymentRepository {
    return &DeploymentRepository{db: db}
}

func (r *DeploymentRepository) Create(ctx context.Context, deployment *models.Deployment) error {
    return r.db.WithContext(ctx).Create(deployment).Error
}

func (r *DeploymentRepository) GetByID(ctx context.Context, id uint) (*models.Deployment, error) {
    var deployment models.Deployment
    err := r.db.WithContext(ctx).Preload("Environment").First(&deployment, id).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, errors.New("deployment not found")
        }
        return nil, err
    }
    return &deployment, nil
}

func (r *DeploymentRepository) GetByEnvironmentID(ctx context.Context, envID uint) ([]models.Deployment, error) {
    var deployments []models.Deployment
    err := r.db.WithContext(ctx).Where("environment_id = ?", envID).Order("created_at DESC").Find(&deployments).Error
    return deployments, err
}

func (r *DeploymentRepository) Update(ctx context.Context, deployment *models.Deployment) error {
    return r.db.WithContext(ctx).Save(deployment).Error
}

func (r *DeploymentRepository) Delete(ctx context.Context, id uint) error {
    return r.db.WithContext(ctx).Delete(&models.Deployment{}, id).Error
}

func (r *DeploymentRepository) GetByStatus(ctx context.Context, status string) ([]models.Deployment, error) {
    var deployments []models.Deployment
    err := r.db.WithContext(ctx).Where("status = ?", status).Find(&deployments).Error
    return deployments, err
}
