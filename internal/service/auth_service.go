package service

import (
	"context"
	"errors"
	"time"
	"user-svc/internal/config"
	"user-svc/internal/domain"
	"user-svc/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrBadPassword         = errors.New("password must be at least 8 chars with letters, numbers and special chars")
	ErrEmailTaken          = errors.New("email already registered")
	ErrBadCreds            = errors.New("invalid email or password")
	ErrUserTaken           = errors.New("username already taken")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
)

type AuthService struct {
	repo        repository.UserRepository
	cfg         config.Config
	revokedRepo repository.RevokedTokenRepository
	refreshRepo repository.RefreshTokenRepository
}

func NewAuthService(
	repo repository.UserRepository,
	revokedRepo repository.RevokedTokenRepository,
	refreshRepo repository.RefreshTokenRepository,
	cfg config.Config,
) *AuthService {
	return &AuthService{
		repo:        repo,
		cfg:         cfg,
		revokedRepo: revokedRepo,
		refreshRepo: refreshRepo,
	}
}

func validPassword(pw string) bool {
	if len(pw) < 8 {
		return false
	}
	hasLetter := false
	hasDigit := false
	hasSpecial := false
	for _, r := range pw {
		switch {
		case 'a' <= r && r <= 'z':
			hasLetter = true
		case 'A' <= r && r <= 'Z':
			hasLetter = true
		case '0' <= r && r <= '9':
			hasDigit = true
		default:
			hasSpecial = true
		}
	}
	return hasLetter && hasDigit && hasSpecial
}

type RegisterDTO struct {
	Email    string `json:"email" binding:"required,email"`
	FullName string `json:"full_name" binding:"required"`
	Password string `json:"password" binding:"required"`
	Username string `json:"username" binding:"required"`
	Role     string `json:"role"`
}

type LoginDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type TokenPair struct {
	AccessToken        string    `json:"access_token"`
	AccessTokenExpiry  time.Time `json:"access_expires_at"`
	RefreshToken       string    `json:"refresh_token"`
	RefreshTokenExpiry time.Time `json:"refresh_expires_at"`
}

func (a *AuthService) Register(ctx context.Context, in RegisterDTO) (domain.User, TokenPair, error) {
	if !validPassword(in.Password) {
		return domain.User{}, TokenPair{}, ErrBadPassword
	}

	role := domain.RoleUser

	if _, err := a.repo.GetByEmail(ctx, in.Email); err == nil {
		return domain.User{}, TokenPair{}, ErrEmailTaken
	}

	if _, err := a.repo.GetByUserName(ctx, in.Username); err == nil {
		return domain.User{}, TokenPair{}, ErrUserTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, TokenPair{}, err
	}
	user, err := a.repo.Create(ctx, domain.User{
		UserName:     in.Username,
		Email:        in.Email,
		FullName:     in.FullName,
		PasswordHash: string(hash),
		Role:         role,
	})
	if err != nil {
		return domain.User{}, TokenPair{}, err
	}
	_ = a.refreshRepo.RevokeAllForUser(ctx, user.ID)
	return a.issueTokenPairForUser(ctx, user)
}

func (a *AuthService) AdminCreateUser(ctx context.Context, in RegisterDTO) (domain.User, error) {
	if !validPassword(in.Password) {
		return domain.User{}, ErrBadPassword
	}
	role := in.Role
	if role != domain.RoleUser && role != domain.RoleAdmin {
		role = domain.RoleUser
	}
	if _, err := a.repo.GetByEmail(ctx, in.Email); err == nil {
		return domain.User{}, ErrEmailTaken
	}
	if _, err := a.repo.GetByUserName(ctx, in.Username); err == nil {
		return domain.User{}, ErrUserTaken
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, err
	}
	user, err := a.repo.Create(ctx, domain.User{
		UserName:     in.Username,
		Email:        in.Email,
		FullName:     in.FullName,
		PasswordHash: string(hash),
		Role:         role,
	})
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (a *AuthService) Login(ctx context.Context, in LoginDTO) (domain.User, TokenPair, error) {
	user, err := a.repo.GetByEmail(ctx, in.Email)
	if err != nil {
		return domain.User{}, TokenPair{}, ErrBadCreds
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)) != nil {
		return domain.User{}, TokenPair{}, ErrBadCreds
	}
	_ = a.refreshRepo.RevokeAllForUser(ctx, user.ID)
	return a.issueTokenPairForUser(ctx, user)
}

func (a *AuthService) Logout(ctx context.Context, tokenStr string) error {
	t, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(a.cfg.Auth.JWTSecret), nil
	})
	if err != nil || !t.Valid {
		return ErrBadCreds
	}
	claims, ok := t.Claims.(jwt.MapClaims)
	if !ok {
		return ErrBadCreds
	}
	jti, _ := claims["jti"].(string)
	expFloat, _ := claims["exp"].(float64)
	sub, _ := claims["sub"].(string)
	if jti != "" && expFloat != 0 {
		exp := time.Unix(int64(expFloat), 0)
		_ = a.revokedRepo.Revoke(ctx, domain.RevokedToken{
			JIT:       jti,
			ExpiresAt: exp,
		})
	}
	if sub != "" {
		_ = a.refreshRepo.RevokeAllForUser(ctx, sub)
	}

	return nil
}

func (a *AuthService) Refresh(ctx context.Context, refreshTokenStr string) (domain.User, TokenPair, error) {
	t, err := jwt.Parse(refreshTokenStr, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(a.cfg.Auth.JWTSecret), nil
	})
	if err != nil || !t.Valid {
		return domain.User{}, TokenPair{}, ErrInvalidRefreshToken
	}
	claims, ok := t.Claims.(jwt.MapClaims)
	if !ok {
		return domain.User{}, TokenPair{}, ErrInvalidRefreshToken
	}
	typ, _ := claims["type"].(string)
	if typ != "refresh" {
		return domain.User{}, TokenPair{}, ErrInvalidRefreshToken
	}
	jti, _ := claims["jti"].(string)
	sub, _ := claims["sub"].(string)
	if jti == "" || sub == "" {
		return domain.User{}, TokenPair{}, ErrInvalidRefreshToken
	}
	stored, err := a.refreshRepo.GetBYJTI(ctx, jti)
	if err != nil {
		return domain.User{}, TokenPair{}, ErrInvalidRefreshToken
	}
	if stored.RevokedAt != nil || time.Now().After(stored.ExpiresAt) {
		return domain.User{}, TokenPair{}, ErrInvalidRefreshToken
	}
	user, err := a.repo.Get(ctx, sub)
	if err != nil {
		return domain.User{}, TokenPair{}, ErrInvalidRefreshToken
	}
	_ = a.refreshRepo.Revoke(ctx, jti)
	return a.issueTokenPairForUser(ctx, user)
}

func (a *AuthService) issueTokenPairForUser(ctx context.Context, user domain.User) (domain.User, TokenPair, error) {
	accessToken, accessExp, _, err := a.issueAccessToken(user)
	if err != nil {
		return domain.User{}, TokenPair{}, err
	}
	refreshToken, refreshExp, refreshJIT, err := a.issueRefreshToken(user)
	if err != nil {
		return domain.User{}, TokenPair{}, err
	}
	if err := a.refreshRepo.Create(ctx, domain.RefreshToken{
		JTI:       refreshJIT,
		UserID:    user.ID,
		ExpiresAt: refreshExp,
	}); err != nil {
		return domain.User{}, TokenPair{}, err
	}
	return user, TokenPair{
		AccessToken:        accessToken,
		AccessTokenExpiry:  accessExp,
		RefreshToken:       refreshToken,
		RefreshTokenExpiry: refreshExp,
	}, nil
}

func (a *AuthService) issueAccessToken(user domain.User) (string, time.Time, string, error) {
	exp := time.Now().Add(time.Duration(a.cfg.Auth.AccessTokenTTLMinute) * time.Minute)
	jti := uuid.NewString()
	claims := jwt.MapClaims{
		"sub":   user.ID,
		"email": user.Email,
		"role":  user.Role,
		"exp":   exp.Unix(),
		"iat":   time.Now().Unix(),
		"jti":   jti,
		"typ":   "access",
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString([]byte(a.cfg.Auth.JWTSecret))
	return signed, exp, jti, err
}

func (a *AuthService) issueRefreshToken(user domain.User) (string, time.Time, string, error) {
	ttl := a.cfg.Auth.RefreshTokenTTLHour
	if ttl <= 0 {
		ttl = 24 * 30
	}
	exp := time.Now().Add(time.Duration(ttl) * time.Hour)
	jti := uuid.NewString()
	claims := jwt.MapClaims{
		"sub": user.ID,
		"exp": exp.Unix(),
		"iat": time.Now().Unix(),
		"jti": jti,
		"typ": "refresh",
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString([]byte(a.cfg.Auth.JWTSecret))
	return signed, exp, jti, err
}
