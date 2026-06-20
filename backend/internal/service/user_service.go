package service

import (
    "context"
    "errors"
    "time"

    "cloudops/backend/internal/config"
    "cloudops/backend/internal/models"
    "cloudops/backend/internal/repository"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
)

type UserService struct {
    repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
    return &UserService{repo: repo}
}

func (s *UserService) Register(ctx context.Context, email, password, firstName, lastName string) (*models.User, error) {
    // Check if user already exists
    existing, _ := s.repo.GetByEmail(ctx, email)
    if existing != nil {
        return nil, errors.New("user already exists")
    }

    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }

    user := &models.User{
        Email:        email,
        PasswordHash: string(hashedPassword),
        FirstName:    firstName,
        LastName:     lastName,
        Role:         "user",
        IsActive:     true,
        LastLogin:    time.Now(),
    }

    if err := s.repo.Create(ctx, user); err != nil {
        return nil, err
    }

    return user, nil
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, *models.User, error) {
    user, err := s.repo.GetByEmail(ctx, email)
    if err != nil {
        return "", nil, errors.New("invalid credentials")
    }

    // 🔥 OVO JE DODATO - provera da li je user pronađen
    if user == nil {
        return "", nil, errors.New("user not found")
    }

    if !user.IsActive {
        return "", nil, errors.New("user account is deactivated")
    }

    // Check password
    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
        return "", nil, errors.New("invalid credentials")
    }

    // Update last login
    user.LastLogin = time.Now()
    s.repo.Update(ctx, user)

    // Generate JWT
    token, err := s.generateJWT(user)
    if err != nil {
        return "", nil, err
    }

    return token, user, nil
}

func (s *UserService) generateJWT(user *models.User) (string, error) {
    cfg := config.LoadConfig()
    
    claims := jwt.MapClaims{
        "userID":   user.ID,
        "email":    user.Email,
        "role":     user.Role,
        "exp":      time.Now().Add(time.Duration(cfg.JWTExpiry) * time.Hour).Unix(),
        "iat":      time.Now().Unix(),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(cfg.JWTSecret))
}

func (s *UserService) GetByID(ctx context.Context, id uint) (*models.User, error) {
    return s.repo.GetByID(ctx, id)
}

func (s *UserService) UpdateProfile(ctx context.Context, id uint, firstName, lastName string) error {
    user, err := s.repo.GetByID(ctx, id)
    if err != nil {
        return err
    }

    user.FirstName = firstName
    user.LastName = lastName
    return s.repo.Update(ctx, user)
}