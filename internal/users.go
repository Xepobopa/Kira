package internal

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type UsersService struct {
	db *Database
}

func NewUsersService(db *Database) *UsersService {
	return &UsersService{db: db}
}

func (s *UsersService) GetByTelegramID(ctx context.Context, tgID int64) (*User, error) {
	if tgID <= 0 {
		return nil, errors.New("tg_user_id must be positive")
	}
	user, err := s.db.GetUserByTelegramID(ctx, tgID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found; the user must already exist")
	}
	return user, err
}
