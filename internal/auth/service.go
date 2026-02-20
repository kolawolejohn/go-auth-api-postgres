package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go_auth_pg/internal/user"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	userRepo  *user.Repo
	jwtSecret string
}

type RegisterInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResult struct {
	Token string          `json:"token"`
	User  user.PublicUser `json:"user"`
}

func NewService(userRepo *user.Repo, jwtSecret string) *Service {
	return &Service{userRepo: userRepo, jwtSecret: jwtSecret}
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	pass := strings.TrimSpace(input.Password)
	name := strings.TrimSpace(input.Name)

	if email == "" || pass == "" {
		return AuthResult{}, errors.New("email and password is required")
	}

	if len(pass) < 8 {
		return AuthResult{}, errors.New("password must be at least 8 characters")
	}

	_, err := s.userRepo.FindByEmail(ctx, email)
	if err == nil {
		return AuthResult{}, errors.New("email already exists, please register with a different email")
	}

	if err != nil && !errors.Is(err, user.ErrNotFound) {
		return AuthResult{}, err
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, fmt.Errorf("password hashing failed: %w", err)
	}

	u := user.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hashBytes),
		Role:         "user",
	}

	createdUser, err := s.userRepo.Create(ctx, u)
	if err != nil {
		return AuthResult{}, fmt.Errorf("error creating user: %w", err)
	}

	public := user.ToPublic(createdUser)

	signed, err := CreateToken(s.jwtSecret, public.ID, public.Role)
	if err != nil {
		return AuthResult{}, fmt.Errorf("failed to sign token: %w", err)
	}

	return AuthResult{
		Token: signed,
		User:  public,
	}, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	pass := strings.TrimSpace(input.Password)

	if email == "" || pass == "" {
		return AuthResult{}, errors.New("email and password is required")
	}

	u, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return AuthResult{}, errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(pass)); err != nil {
		return AuthResult{}, errors.New("invalid email or password")
	}

	public := user.ToPublic(u)

	signed, err := CreateToken(s.jwtSecret, public.ID, public.Role)
	if err != nil {
		return AuthResult{}, fmt.Errorf("failed to sign token: %w", err)
	}

	return AuthResult{
		Token: signed,
		User:  public,
	}, nil
}

