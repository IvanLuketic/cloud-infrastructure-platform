package repository

import (
    "context"
    "time"

    "cloudops/backend/internal/models"
    "gorm.io/gorm"
)

type CostRepository struct {
    db *gorm.DB
}

func NewCostRepository(db *gorm.DB) *CostRepository {
    return &CostRepository{db: db}
}

func (r *CostRepository) Create(ctx context.Context, cost *models.CostRecord) error {
    return r.db.WithContext(ctx).Create(cost).Error
}

func (r *CostRepository) GetByEnvironmentID(ctx context.Context, envID uint, period string) ([]models.CostRecord, error) {
    var costs []models.CostRecord
    
    query := r.db.WithContext(ctx).Where("environment_id = ?", envID)
    
    if period == "daily" {
        query = query.Where("date >= ?", time.Now().AddDate(0, 0, -30))
    } else if period == "monthly" {
        query = query.Where("date >= ?", time.Now().AddDate(0, -12, 0))
    }
    
    err := query.Order("date DESC").Find(&costs).Error
    return costs, err
}

func (r *CostRepository) GetTotalCost(ctx context.Context, envID uint, startDate, endDate time.Time) (float64, error) {
    var total float64
    err := r.db.WithContext(ctx).
        Model(&models.CostRecord{}).
        Where("environment_id = ? AND date BETWEEN ? AND ?", envID, startDate, endDate).
        Select("COALESCE(SUM(amount), 0)").
        Scan(&total).Error
    return total, err
}

func (r *CostRepository) GetByService(ctx context.Context, envID uint, service string) ([]models.CostRecord, error) {
    var costs []models.CostRecord
    err := r.db.WithContext(ctx).
        Where("environment_id = ? AND service = ?", envID, service).
        Order("date DESC").
        Find(&costs).Error
    return costs, err
}

func (r *CostRepository) GetServiceBreakdown(ctx context.Context, envID uint) (map[string]float64, error) {
    type Result struct {
        Service string
        Total   float64
    }
    
    var results []Result
    err := r.db.WithContext(ctx).
        Model(&models.CostRecord{}).
        Where("environment_id = ?", envID).
        Select("service, SUM(amount) as total").
        Group("service").
        Scan(&results).Error
    
    if err != nil {
        return nil, err
    }
    
    breakdown := make(map[string]float64)
    for _, r := range results {
        breakdown[r.Service] = r.Total
    }
    return breakdown, nil
}
