package api

import (
    "net/http"
    "strconv"
    "time"

    "cloudops/backend/internal/models"
    "cloudops/backend/internal/service"

    "github.com/gin-gonic/gin"
)

type Handler struct {
    userService       *service.UserService
    envService        *service.EnvironmentService
    deploymentService *service.DeploymentService
    costService       *service.CostService
}

func NewHandler(
    userService *service.UserService,
    envService *service.EnvironmentService,
    deploymentService *service.DeploymentService,
    costService *service.CostService,
) *Handler {
    return &Handler{
        userService:       userService,
        envService:        envService,
        deploymentService: deploymentService,
        costService:       costService,
    }
}

// ============================================
// AUTH ENDPOINTS
// ============================================

func (h *Handler) Register(c *gin.Context) {
    var req struct {
        Email     string json:"email" binding:"required,email"
        Password  string json:"password" binding:"required,min=6"
        FirstName string json:"firstName"
        LastName  string json:"lastName"
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    user, err := h.userService.Register(c.Request.Context(), req.Email, req.Password, req.FirstName, req.LastName)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "message": "User registered successfully",
        "user": gin.H{
            "id":        user.ID,
            "email":     user.Email,
            "firstName": user.FirstName,
            "lastName":  user.LastName,
            "role":      user.Role,
        },
    })
}

func (h *Handler) Login(c *gin.Context) {
    var req struct {
        Email    string json:"email" binding:"required,email"
        Password string json:"password" binding:"required"
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    token, user, err := h.userService.Login(c.Request.Context(), req.Email, req.Password)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "token": token,
        "user": gin.H{
            "id":        user.ID,
            "email":     user.Email,
            "firstName": user.FirstName,
            "lastName":  user.LastName,
            "role":      user.Role,
        },
    })
}

func (h *Handler) RefreshToken(c *gin.Context) {
    // Implement refresh token logic
    c.JSON(http.StatusOK, gin.H{"message": "Token refreshed"})
}

// ============================================
// ENVIRONMENT ENDPOINTS
// ============================================

func (h *Handler) GetEnvironments(c *gin.Context) {
    userID := c.GetUint("userID")
    envs, err := h.envService.GetByUserID(c.Request.Context(), userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"environments": envs})
}

func (h *Handler) CreateEnvironment(c *gin.Context) {
    var req models.Environment
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    req.UserID = c.GetUint("userID")
    req.CreatedBy = req.UserID
    req.Status = "draft"

    if err := h.envService.Create(c.Request.Context(), &req); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "message": "Environment created successfully",
        "environment": req,
    })
}

func (h *Handler) GetEnvironment(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    env, err := h.envService.GetByID(c.Request.Context(), uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Environment not found"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"environment": env})
}

func (h *Handler) UpdateEnvironment(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    var req models.Environment
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    req.ID = uint(id)
    if err := h.envService.Update(c.Request.Context(), &req); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Environment updated successfully",
        "environment": req,
    })
}

func (h *Handler) DeleteEnvironment(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    if err := h.envService.Delete(c.Request.Context(), uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "Environment deleted successfully"})
}

func (h *Handler) DeployEnvironment(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    if err := h.envService.Deploy(c.Request.Context(), uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "Environment deployment started"})
}

// ============================================
// DEPLOYMENT ENDPOINTS
// ============================================

func (h *Handler) GetDeployments(c *gin.Context) {
    envID, _ := strconv.Atoi(c.Query("environmentId"))
    deployments, err := h.deploymentService.GetByEnvironmentID(c.Request.Context(), uint(envID))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"deployments": deployments})
}

func (h *Handler) CreateDeployment(c *gin.Context) {
    var req models.Deployment
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    req.Status = "pending"
    req.LastDeployed = time.Now()

    if err := h.deploymentService.Create(c.Request.Context(), &req); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "message": "Deployment created successfully",
        "deployment": req,
    })
}

func (h *Handler) GetDeployment(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    deployment, err := h.deploymentService.GetByID(c.Request.Context(), uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Deployment not found"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"deployment": deployment})
}

func (h *Handler) RollbackDeployment(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    var req struct {
        Revision int64 json:"revision"
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := h.deploymentService.Rollback(c.Request.Context(), uint(id), req.Revision); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Rollback initiated"})
}

func (h *Handler) ScaleDeployment(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    var req struct {
        Replicas int json:"replicas" binding:"required,min=0"
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := h.deploymentService.Scale(c.Request.Context(), uint(id), req.Replicas); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Deployment scaled successfully",
        "replicas": req.Replicas,
    })
}

// ============================================
// COST ENDPOINTS
// ============================================

func (h *Handler) GetCosts(c *gin.Context) {
    envID, _ := strconv.Atoi(c.Query("environmentId"))
    period := c.Query("period")
    if period == "" {
        period = "monthly"
    }

    costs, err := h.costService.GetByEnvironmentID(c.Request.Context(), uint(envID), period)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"costs": costs})
}

func (h *Handler) GetCostForecast(c *gin.Context) {
    envID, _ := strconv.Atoi(c.Query("environmentId"))
    forecast, err := h.costService.GetForecast(c.Request.Context(), uint(envID))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"forecast": forecast})
}

func (h *Handler) GetResourceCosts(c *gin.Context) {
    envID, _ := strconv.Atoi(c.Query("environmentId"))
    resources, err := h.costService.GetResourceBreakdown(c.Request.Context(), uint(envID))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"resources": resources})
}

// ============================================
// USER PROFILE ENDPOINTS
// ============================================

func (h *Handler) GetProfile(c *gin.Context) {
    userID := c.GetUint("userID")
    user, err := h.userService.GetByID(c.Request.Context(), userID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }
    c.JSON(http.StatusOK, gin.H{
        "user": gin.H{
            "id":        user.ID,
            "email":     user.Email,
            "firstName": user.FirstName,
            "lastName":  user.LastName,
            "role":      user.Role,
            "createdAt": user.CreatedAt,
        },
    })
}

func (h *Handler) UpdateProfile(c *gin.Context) {
    userID := c.GetUint("userID")
    var req struct {
        FirstName string json:"firstName"
        LastName  string json:"lastName"
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := h.userService.UpdateProfile(c.Request.Context(), userID, req.FirstName, req.LastName); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Profile updated successfully"})
}
