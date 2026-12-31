package service

import (
	"errors"
	"strings"

	"finvera-be/internal/dto"
	"finvera-be/internal/repository"
	"finvera-be/pkg/utils"

	"github.com/google/uuid"
)

type UserService interface {
	GetProfile(userID uuid.UUID) (*dto.UserResponse, error)
	UpdateProfile(userID uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	UpdateSettings(userID uuid.UUID, req dto.UpdateSettingsRequest) (*dto.UserResponse, error)
	ChangePassword(userID uuid.UUID, req dto.ChangePasswordRequest) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetProfile(userID uuid.UUID) (*dto.UserResponse, error) {
	user, err := s.repo.GetUserByID(userID.String())
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	return &dto.UserResponse{
		ID:              user.ID,
		Username:        user.Username,
		Email:           user.Email,
		DefaultCurrency: user.DefaultCurrency,
		Theme:           user.Theme,
	}, nil
}

func (s *userService) UpdateProfile(userID uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	user, err := s.repo.GetUserByID(userID.String())
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if len(req.Username) < 3 {
		return nil, errors.New("username must be at least 3 characters")
	}

	// Check if username is already taken by someone else
	if req.Username != user.Username {
		existingUser, err := s.repo.GetUserByUsername(req.Username)
		if err != nil {
			return nil, err
		}
		if existingUser != nil {
			return nil, errors.New("username already exists")
		}
	}

	// Check if email is already taken by someone else
	if req.Email != user.Email {
		existingEmail, err := s.repo.GetUserByEmail(req.Email)
		if err != nil {
			return nil, err
		}
		if existingEmail != nil {
			return nil, errors.New("email already exists")
		}
	}

	user.Username = req.Username
	user.Email = req.Email

	if err := s.repo.UpdateUser(user); err != nil {
		return nil, err
	}

	return &dto.UserResponse{
		ID:              user.ID,
		Username:        user.Username,
		Email:           user.Email,
		DefaultCurrency: user.DefaultCurrency,
		Theme:           user.Theme,
	}, nil
}

func (s *userService) UpdateSettings(userID uuid.UUID, req dto.UpdateSettingsRequest) (*dto.UserResponse, error) {
	user, err := s.repo.GetUserByID(userID.String())
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	if req.DefaultCurrency != "" {
		user.DefaultCurrency = req.DefaultCurrency
	}
	if req.Theme != "" {
		user.Theme = req.Theme
	}

	if err := s.repo.UpdateUser(user); err != nil {
		return nil, err
	}

	return &dto.UserResponse{
		ID:              user.ID,
		Username:        user.Username,
		Email:           user.Email,
		DefaultCurrency: user.DefaultCurrency,
		Theme:           user.Theme,
	}, nil
}

// ChangePassword validates the current password and replaces it with a new hash.
// The caller (handler) is responsible for blacklisting the current token after success
// so the user is forced to log in again with the new password.
func (s *userService) ChangePassword(userID uuid.UUID, req dto.ChangePasswordRequest) error {
	user, err := s.repo.GetUserByID(userID.String())
	if err != nil || user == nil {
		return errors.New("user not found")
	}

	// Verify current password — do NOT trim (matches login behaviour)
	if !utils.CheckPasswordHash(req.CurrentPassword, user.PasswordHash) {
		return errors.New("current password is incorrect")
	}

	// Reject if new password is the same as the current one
	if utils.CheckPasswordHash(req.NewPassword, user.PasswordHash) {
		return errors.New("new password must be different from current password")
	}

	newHash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	user.PasswordHash = newHash
	return s.repo.UpdateUser(user)
}
