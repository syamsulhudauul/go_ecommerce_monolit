package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/repositories"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrSessionNotFound    = errors.New("session not found")
)

type AuthService interface {
	Register(email, password, fullName, phone string) (*models.User, error)
	Login(email, password string) (*models.User, *models.Session, error)
	Logout(token string) error
	ValidateSession(token string) (*models.User, error)
	RefreshSession(token string) (*models.Session, error)
}

type authService struct {
	userRepo    repositories.UserRepository
	sessionRepo repositories.SessionRepository
}

func NewAuthService(userRepo repositories.UserRepository, sessionRepo repositories.SessionRepository) AuthService {
	return &authService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
	}
}

func (s *authService) Register(email, password, fullName, phone string) (*models.User, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.GetByEmail(email)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	if existingUser != nil {
		return nil, ErrUserAlreadyExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &models.User{
		Email:        email,
		PasswordHash: string(hashedPassword),
		FullName:     fullName,
		Phone:        &phone,
		Role:         models.RoleCustomer,
	}

	err = s.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(email, password string) (*models.User, *models.Session, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil, ErrInvalidCredentials
		}
		return nil, nil, err
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, nil, ErrInvalidCredentials
	}

	// Generate session token
	token, err := generateSessionToken()
	if err != nil {
		return nil, nil, err
	}

	// Create session
	session := &models.Session{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(24 * time.Hour), // 24 hours
	}

	err = s.sessionRepo.Create(session)
	if err != nil {
		return nil, nil, err
	}

	return user, session, nil
}

func (s *authService) Logout(token string) error {
	return s.sessionRepo.DeleteByToken(token)
}

func (s *authService) ValidateSession(token string) (*models.User, error) {
	session, err := s.sessionRepo.GetByToken(token)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	if session.IsExpired() {
		s.sessionRepo.Delete(session.ID)
		return nil, ErrSessionNotFound
	}

	return &session.User, nil
}

func (s *authService) RefreshSession(token string) (*models.Session, error) {
	session, err := s.sessionRepo.GetByToken(token)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	if session.IsExpired() {
		s.sessionRepo.Delete(session.ID)
		return nil, ErrSessionNotFound
	}

	// Extend session
	session.ExpiresAt = time.Now().Add(24 * time.Hour)
	err = s.sessionRepo.Create(session)
	if err != nil {
		return nil, err
	}

	return session, nil
}

func generateSessionToken() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}