package service

import (
    "context"
    "errors"
    "fmt"
    "time"

    "cloudops/backend/internal/models"
    "cloudops/backend/internal/repository"
)

type DeploymentService struct {
    repo *repository.DeploymentRepository
}

func NewDeploymentService(repo *repository.DeploymentRepository) *DeploymentService {
    return &DeploymentService{repo: repo}
}

func (s *DeploymentService) Create(ctx context.Context, deployment *models.Deployment) error {
    if deployment.Name == "" {
        return errors.New("deployment name is required")
    }
    if deployment.Image == "" {
        return errors.New("container image is required")
    }
    
    deployment.LastDeployed = time.Now()
    deployment.Status = "pending"
    
    return s.repo.Create(ctx, deployment)
}

func (s *DeploymentService) GetByID(ctx context.Context, id uint) (*models.Deployment, error) {
    return s.repo.GetByID(ctx, id)
}

func (s *DeploymentService) GetByEnvironmentID(ctx context.Context, envID uint) ([]models.Deployment, error) {
    return s.repo.GetByEnvironmentID(ctx, envID)
}

func (s *DeploymentService) Update(ctx context.Context, deployment *models.Deployment) error {
    existing, err := s.repo.GetByID(ctx, deployment.ID)
    if err != nil {
        return err
    }
    
    existing.Name = deployment.Name
    existing.Image = deployment.Image
    existing.Replicas = deployment.Replicas
    existing.Namespace = deployment.Namespace
    existing.Manifest = deployment.Manifest
    
    return s.repo.Update(ctx, existing)
}

func (s *DeploymentService) Delete(ctx context.Context, id uint) error {
    deployment, err := s.repo.GetByID(ctx, id)
    if err != nil {
        return err
    }
    
    if deployment.Status == "running" {
        return errors.New("cannot delete running deployment, stop it first")
    }
    
    return s.repo.Delete(ctx, id)
}

func (s *DeploymentService) Rollback(ctx context.Context, id uint, revision int64) error {
    deployment, err := s.repo.GetByID(ctx, id)
    if err != nil {
        return err
    }
    
    // TODO: Implement Kubernetes rollback logic
    // This would call Kubernetes API to rollback to specific revision
    
    deployment.Status = "pending"
    deployment.LastDeployed = time.Now()
    
    return s.repo.Update(ctx, deployment)
}

func (s *DeploymentService) Scale(ctx context.Context, id uint, replicas int) error {
    if replicas < 0 {
        return errors.New("replicas cannot be negative")
    }
    
    deployment, err := s.repo.GetByID(ctx, id)
    if err != nil {
        return err
    }
    
    // TODO: Implement Kubernetes scale logic
    // This would call Kubernetes API to scale deployment
    
    deployment.Replicas = replicas
    deployment.LastDeployed = time.Now()
    
    return s.repo.Update(ctx, deployment)
}

func (s *DeploymentService) GetStatus(ctx context.Context, id uint) (string, error) {
    deployment, err := s.repo.GetByID(ctx, id)
    if err != nil {
        return "", err
    }
    return deployment.Status, nil
}

func (s *DeploymentService) GetLogs(ctx context.Context, id uint, tailLines int) (string, error) {
    // TODO: Implement Kubernetes logs retrieval
    return fmt.Sprintf("Logs for deployment %d (last %d lines)", id, tailLines), nil
}
