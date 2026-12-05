package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type userRepo struct {
	db *gorm.DB
}

// NewUserRepository instantiates a PostgreSQL-backed UserRepository.
func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) Create(ctx context.Context, u *domain.User) error {
	m := model.FromDomainUser(u)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	*u = *m.ToDomain()
	return nil
}

func (r *userRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var m model.UserModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("user", id)
		}
		return nil, fmt.Errorf("failed to find user by id: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var m model.UserModel
	// GORM automatically appends "deleted_at IS NULL" for models with gorm.DeletedAt
	err := r.db.WithContext(ctx).Where("LOWER(email) = LOWER(?)", email).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("user", email)
		}
		return nil, fmt.Errorf("failed to find user by email: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *userRepo) Update(ctx context.Context, u *domain.User) error {
	m := model.FromDomainUser(u)
	res := r.db.WithContext(ctx).
		Model(&model.UserModel{}).
		Where("id = ?", u.ID).
		Updates(map[string]any{
			"name":                 m.Name,
			"email":                m.Email,
			"phone":                m.Phone,
			"password_hash":        m.PasswordHash,
			"role":                 m.Role,
			"status":               m.Status,
			"organizer_id":         m.OrganizerID,
			"must_change_password": m.MustChangePassword,
			"last_login_at":        m.LastLoginAt,
		})
	if res.Error != nil {
		return fmt.Errorf("failed to update user: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.NewNotFound("user", u.ID)
	}
	return nil
}

func (r *userRepo) AnonymizeAndDelete(ctx context.Context, id uuid.UUID, anonEmail string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Anonymize personal identifiable information (GDPR compliant)
		res := tx.Model(&model.UserModel{}).
			Where("id = ?", id).
			Updates(map[string]any{
				"name":          "[deleted]",
				"email":         anonEmail,
				"password_hash": "",
			})
		if res.Error != nil {
			return fmt.Errorf("failed to anonymize user data: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return domain.NewNotFound("user", id)
		}

		// 2. Soft delete using GORM (sets deleted_at = NOW())
		if err := tx.Where("id = ?", id).Delete(&model.UserModel{}).Error; err != nil {
			return fmt.Errorf("failed to soft delete user record: %w", err)
		}

		return nil
	})
}

func (r *userRepo) ListByOrganizer(ctx context.Context, organizerID uuid.UUID) ([]*domain.User, error) {
	var rows []model.UserModel
	query := r.db.WithContext(ctx).Where("deleted_at IS NULL")
	// Staff accounts are POS or scanner users.
	if organizerID == uuid.Nil {
		// Administrator viewing all staff across the platform.
		query = query.Where("role IN (?, ?)", string(domain.RolePOS), string(domain.RoleScanner))
	} else {
		query = query.Where("organizer_id = ? AND role IN (?, ?)", organizerID, string(domain.RolePOS), string(domain.RoleScanner))
	}
	if err := query.Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list users by organizer: %w", err)
	}
	users := make([]*domain.User, 0, len(rows))
	for i := range rows {
		users = append(users, rows[i].ToDomain())
	}
	return users, nil
}
