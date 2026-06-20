package repository

import (
    "cloudops/backend/internal/models"
    "gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
    return db.AutoMigrate(
        &models.User{},
        &models.Environment{},
        &models.Deployment{},
        &models.CostRecord{},
        &models.AlertRule{},
        &models.AuditLog{},
    )
}
