package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
)

type passwordResetRepo struct {
	db *gorm.DB
}

// NewPasswordResetTokenRepository instantiates a PostgreSQL-backed PasswordResetTokenRepository.
func NewPasswordResetTokenRepository(db *gorm.DB) domain.PasswordResetTokenRepository {
	return &passwordResetRepo{db: db}
}

func (r *passwordResetRepo) Create(ctx context.Context, token *domain.PasswordResetToken) error {
	m := model.FromDomainPasswordResetToken(token)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("failed to create password reset token: %w", err)
	}
	*token = *m.ToDomain()
	return nil
}

func (r *passwordResetRepo) FindByTokenHash(ctx context.Context, tokenHash string) (*domain.PasswordResetToken, error) {
	var m model.PasswordResetTokenModel
	err := r.db.WithContext(ctx).Where("token_hash = ?", tokenHash).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("password_reset_token", "hash")
		}
		return nil, fmt.Errorf("failed to find password reset token: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *passwordResetRepo) MarkAsUsed(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).
		Model(&model.PasswordResetTokenModel{}).
		Where("id = ? AND used_at IS NULL", id).
		Update("used_at", now)
	if res.Error != nil {
		return fmt.Errorf("failed to mark token as used: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.NewConflict("token", "token has already been used or does not exist")
	}
	return nil
}

func (r *passwordResetRepo) DeleteExpired(ctx context.Context) error {
	if err := r.db.WithContext(ctx).Where("expires_at < ?", time.Now().UTC()).Delete(&model.PasswordResetTokenModel{}).Error; err != nil {
		return fmt.Errorf("failed to delete expired reset tokens: %w", err)
	}
	return nil
}
