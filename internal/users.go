package internal

import (
	"context"
	"errors"
	"strconv"

	"gorm.io/gorm"
)

type UsersService struct {
	db        *Database
	ownerTGID int64
}

func NewUsersService(db *Database, ownerTGID int64) *UsersService {
	return &UsersService{db: db, ownerTGID: ownerTGID}
}

// GetOwner resolves the single owner configured via TG_USER_ID.
func (s *UsersService) GetOwner(ctx context.Context) (*User, error) {
	return s.GetByTelegramID(ctx, s.ownerTGID)
}

func (s *UsersService) GetByTelegramID(ctx context.Context, tgID int64) (*User, error) {
	if tgID <= 0 {
		return nil, errors.New("tg_user_id must be positive")
	}
	user, err := s.db.GetUserByTelegramID(ctx, tgID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found; the user must already exist, provided: " + strconv.FormatInt(tgID, 10))
	}
	return user, err
}
