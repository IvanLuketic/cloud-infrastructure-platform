package service

import (
    "context"
    "errors"

    "cloudops/backend/internal/models"
    "cloudops/backend/internal/repository"
)

type EnvironmentService struct {
    repo *repository.EnvironmentRepository
}

func NewEnvironmentService(repo *repository.EnvironmentRepository) *EnvironmentService {
    return &EnvironmentService{repo: repo}
}

func (s *EnvironmentService) Create(ctx context.Context, env *models.Environment) error {
    if env.Name == "" {
        return errors.New("environment name is required")
    }
    return s.repo.Create(ctx, env)
}

func (s *EnvironmentService) GetByID(ctx context.Context, id uint) (*models.Environment, error) {
    return s.repo.GetByID(ctx, id)
}

func (s *EnvironmentService) GetByUserID(ctx context.Context, userID uint) ([]models.Environment, error) {
    return s.repo.GetByUserID(ctx, userID)
}

func (s *EnvironmentService) Update(ctx context.Context, env *models.Environment) error {
    existing, err := s.repo.GetByID(ctx, env.ID)
    if err != nil {
        return err
    }

    existing.Name = env.Name
    existing.Description = env.Description
    existing.Region = env.Region
    existing.Variables = env.Variables

    return s.repo.Update(ctx, existing)
}

func (s *EnvironmentService) Delete(ctx context.Context, id uint) error {
    env, err := s.repo.GetByID(ctx, id)
    if err != nil {
        return err
    }

    if env.Status == "active" || env.Status == "deploying" {
        return errors.New("cannot delete active environment, destroy it first")
    }

    return s.repo.Delete(ctx, id)
}

func (s *EnvironmentService) Deploy(ctx context.Context, id uint) error {
    env, err := s.repo.GetByID(ctx, id)
    if err != nil {
        return err
    }

    if env.Status == "draft" || env.Status == "failed" {
        env.Status = "deploying"
        if err := s.repo.Update(ctx, env); err != nil {
            return err
        }
        env.Status = "active"
        return s.repo.Update(ctx, env)
    }

    return errors.New("environment is not in a deployable state")
}