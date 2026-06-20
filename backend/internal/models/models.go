package models

import (
    "time"
    "gorm.io/gorm"
)

// User model
type User struct {
    gorm.Model
    Email          string    gorm:"unique;not null" json:"email"
    PasswordHash   string    gorm:"not null" json:"-"
    FirstName      string    json:"firstName"
    LastName       string    json:"lastName"
    AWSAccountID   string    json:"awsAccountId"
    Role           string    gorm:"default:user" json:"role"
    LastLogin      time.Time json:"lastLogin"
    IsActive       bool      gorm:"default:true" json:"isActive"
    Environments   []Environment json:"environments,omitempty"
}

// Environment model
type Environment struct {
    gorm.Model
    Name           string                 gorm:"not null" json:"name"
    Description    string                 json:"description"
    ProjectID      uint                   json:"projectId"
    Region         string                 gorm:"default:eu-central-1" json:"region"
    Status         string                 gorm:"default:draft" json:"status" // draft, deploying, active, failed, destroyed
    TerraformState string                 gorm:"type:text" json:"terraformState"
    Variables      map[string]interface{} gorm:"type:jsonb" json:"variables"
    CreatedBy      uint                   json:"createdBy"
    UserID         uint                   json:"userId"
    Deployments    []Deployment           json:"deployments,omitempty"
}

// Deployment model
type Deployment struct {
    gorm.Model
    Name          string    gorm:"not null" json:"name"
    EnvironmentID uint      json:"environmentId"
    ClusterID     uint      json:"clusterId"
    Namespace     string    json:"namespace"
    Image         string    json:"image"
    Replicas      int       json:"replicas"
    Status        string    json:"status" // pending, running, failed, completed
    LastDeployed  time.Time json:"lastDeployed"
    Manifest      string    gorm:"type:text" json:"manifest"
    Environment   Environment json:"environment,omitempty"
}

// CostRecord model
type CostRecord struct {
    gorm.Model
    EnvironmentID uint                   json:"environmentId"
    Service       string                 json:"service"
    Amount        float64                json:"amount"
    Currency      string                 gorm:"default:USD" json:"currency"
    Period        string                 json:"period" // daily, monthly
    Date          time.Time              json:"date"
    Tags          map[string]interface{} gorm:"type:jsonb" json:"tags"
}

// AlertRule model
type AlertRule struct {
    gorm.Model
    Name          string   gorm:"not null" json:"name"
    EnvironmentID uint     json:"environmentId"
    MetricType    string   json:"metricType" // cpu, memory, disk, network
    Threshold     float64  json:"threshold"
    Operator      string   json:"operator" // gt, lt, eq
    Severity      string   json:"severity" // info, warning, critical
    Recipients    []string gorm:"type:jsonb" json:"recipients"
    IsActive      bool     gorm:"default:true" json:"isActive"
}

// AuditLog model
type AuditLog struct {
    gorm.Model
    UserID       uint   json:"userId"
    Action       string json:"action"
    ResourceType string json:"resourceType"
    ResourceID   string json:"resourceId"
    OldValue     string gorm:"type:text" json:"oldValue"
    NewValue     string gorm:"type:text" json:"newValue"
    IPAddress    string json:"ipAddress"
    UserAgent    string json:"userAgent"
}

// TableName overrides for GORM
func (User) TableName() string {
    return "users"
}

func (Environment) TableName() string {
    return "environments"
}

func (Deployment) TableName() string {
    return "deployments"
}

func (CostRecord) TableName() string {
    return "cost_records"
}

func (AlertRule) TableName() string {
    return "alert_rules"
}

func (AuditLog) TableName() string {
    return "audit_logs"
}
