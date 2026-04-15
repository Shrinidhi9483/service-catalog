package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/shrinidhi/service-catalog/internal/config"
	"github.com/shrinidhi/service-catalog/internal/models"
	"github.com/shrinidhi/service-catalog/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

const (
	accessTokenDuration  = 15 * time.Minute
	refreshTokenDuration = 7 * 24 * time.Hour
	bcryptCost           = 12
)

// kongKeyForRole maps user roles to Kong consumer JWT keys.
var kongKeyForRole = map[string]string{
	models.RoleAdmin:  "admin-key",
	models.RoleEditor: "editor-key",
	models.RoleViewer: "viewer-key",
}

// AuthService defines the authentication business logic.
type AuthService interface {
	Register(ctx context.Context, req models.RegisterRequest) (*models.UserResponse, error)
	Login(ctx context.Context, req models.LoginRequest) (*models.AuthResponse, error)
	RefreshToken(ctx context.Context, req models.RefreshRequest) (*models.AuthResponse, error)
}

type authService struct {
	userRepo repository.UserRepository
	jwtCfg   config.JWTConfig
}

// NewAuthService creates a new auth service.
func NewAuthService(userRepo repository.UserRepository, jwtCfg config.JWTConfig) AuthService {
	return &authService{
		userRepo: userRepo,
		jwtCfg:   jwtCfg,
	}
}

func (s *authService) Register(_ context.Context, req models.RegisterRequest) (*models.UserResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || len(req.Password) < 8 {
		return nil, errors.New("email is required and password must be at least 8 characters")
	}

	if _, err := s.userRepo.GetUserByEmail(email); err == nil {
		return nil, errors.New("user with this email already exists")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	user := &models.User{
		Email:        email,
		PasswordHash: string(hash),
		Role:         models.RoleEditor,
	}
	if err := s.userRepo.CreateUser(user); err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}

	return &models.UserResponse{
		ID:    user.ID,
		Email: user.Email,
		Role:  user.Role,
	}, nil
}

func (s *authService) Login(_ context.Context, req models.LoginRequest) (*models.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	user, err := s.userRepo.GetUserByEmail(email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	return s.issueTokenPair(user)
}

func (s *authService) RefreshToken(_ context.Context, req models.RefreshRequest) (*models.AuthResponse, error) {
	tokenHash := hashToken(req.RefreshToken)

	stored, err := s.userRepo.GetRefreshTokenByHash(tokenHash)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	if time.Now().After(stored.ExpiresAt) {
		// Expired — revoke for safety and reject.
		_ = s.userRepo.RevokeRefreshToken(stored.ID)
		return nil, errors.New("refresh token expired")
	}

	// Rotate: revoke the old refresh token immediately.
	if err := s.userRepo.RevokeRefreshToken(stored.ID); err != nil {
		return nil, fmt.Errorf("revoking old token: %w", err)
	}

	user, err := s.userRepo.GetUserByID(stored.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	return s.issueTokenPair(user)
}

// issueTokenPair generates a new access token and refresh token for the user.
func (s *authService) issueTokenPair(user *models.User) (*models.AuthResponse, error) {
	// Determine Kong consumer key from role.
	kongKey, ok := kongKeyForRole[user.Role]
	if !ok {
		return nil, fmt.Errorf("unsupported role: %s", user.Role)
	}

	// Determine the per-role secret for signing.
	secret := s.jwtCfg.SecretForRole(user.Role)
	if secret == "" {
		return nil, fmt.Errorf("no JWT secret configured for role: %s", user.Role)
	}

	now := time.Now()

	// Build access token — Kong requires "iss" to identify the consumer.
	accessClaims := jwt.MapClaims{
		"iss":   kongKey,
		"sub":   user.ID.String(),
		"email": user.Email,
		"role":  user.Role,
		"iat":   now.Unix(),
		"exp":   now.Add(accessTokenDuration).Unix(),
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	signedAccess, err := accessToken.SignedString([]byte(secret))
	if err != nil {
		return nil, fmt.Errorf("signing access token: %w", err)
	}

	// Generate opaque refresh token.
	rawRefresh, err := generateRandomToken(32)
	if err != nil {
		return nil, fmt.Errorf("generating refresh token: %w", err)
	}

	// Store hashed refresh token in DB.
	refreshRecord := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: hashToken(rawRefresh),
		ExpiresAt: now.Add(refreshTokenDuration),
	}
	if err := s.userRepo.StoreRefreshToken(refreshRecord); err != nil {
		return nil, fmt.Errorf("storing refresh token: %w", err)
	}

	return &models.AuthResponse{
		AccessToken:  signedAccess,
		RefreshToken: rawRefresh,
		ExpiresIn:    int(accessTokenDuration.Seconds()),
		TokenType:    "Bearer",
	}, nil
}

// generateRandomToken produces a cryptographically secure random hex string.
func generateRandomToken(bytes int) (string, error) {
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// hashToken returns a SHA-256 hex digest of the token.
func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
