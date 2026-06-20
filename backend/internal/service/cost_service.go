package service

import (
    "context"
    "time"

    "cloudops/backend/internal/models"
    "cloudops/backend/internal/repository"
)

type CostService struct {
    repo *repository.CostRepository
}

func NewCostService(repo *repository.CostRepository) *CostService {
    return &CostService{repo: repo}
}

func (s *CostService) Create(ctx context.Context, cost *models.CostRecord) error {
    if cost.Amount < 0 {
        cost.Amount = 0
    }
    if cost.Currency == "" {
        cost.Currency = "USD"
    }
    if cost.Date.IsZero() {
        cost.Date = time.Now()
    }
    return s.repo.Create(ctx, cost)
}

func (s *CostService) GetByEnvironmentID(ctx context.Context, envID uint, period string) ([]models.CostRecord, error) {
    return s.repo.GetByEnvironmentID(ctx, envID, period)
}

func (s *CostService) GetTotalCost(ctx context.Context, envID uint, startDate, endDate time.Time) (float64, error) {
    return s.repo.GetTotalCost(ctx, envID, startDate, endDate)
}

func (s *CostService) GetForecast(ctx context.Context, envID uint) (map[string]interface{}, error) {
    // Get last 30 days of cost data
    endDate := time.Now()
    startDate := endDate.AddDate(0, 0, -30)
    
    costs, err := s.repo.GetByEnvironmentID(ctx, envID, "daily")
    if err != nil {
        return nil, err
    }
    
    // Simple linear regression for forecast
    // This is a simplified version - in production, you'd use ML models
    var total float64
    var days int
    for _, cost := range costs {
        if cost.Date.After(startDate) && cost.Date.Before(endDate) {
            total += cost.Amount
            days++
        }
    }
    
    averageDaily := total / float64(days)
    monthlyForecast := averageDaily * 30
    
    return map[string]interface{}{
        "averageDaily": averageDaily,
        "monthlyForecast": monthlyForecast,
        "period": "30 days",
        "currency": "USD",
    }, nil
}

func (s *CostService) GetResourceBreakdown(ctx context.Context, envID uint) (map[string]interface{}, error) {
    breakdown, err := s.repo.GetServiceBreakdown(ctx, envID)
    if err != nil {
        return nil, err
    }
    
    // Calculate total
    var total float64
    for _, amount := range breakdown {
        total += amount
    }
    
    // Calculate percentages
    percentages := make(map[string]float64)
    for service, amount := range breakdown {
        if total > 0 {
            percentages[service] = (amount / total) * 100
        } else {
            percentages[service] = 0
        }
    }
    
    return map[string]interface{}{
        "breakdown": breakdown,
        "percentages": percentages,
        "total": total,
        "currency": "USD",
    }, nil
}

func (s *CostService) GetIdleResources(ctx context.Context, envID uint) ([]string, error) {
    // TODO: Implement idle resource detection
    // This would analyze CloudWatch metrics to find underutilized resources
    return []string{}, nil
}
