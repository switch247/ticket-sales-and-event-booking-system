package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type organizerRepo struct {
	db *gorm.DB
}

// NewOrganizerRepository instantiates a PostgreSQL-backed OrganizerRepository.
func NewOrganizerRepository(db *gorm.DB) domain.OrganizerRepository {
	return &organizerRepo{db: db}
}

func (r *organizerRepo) Create(ctx context.Context, o *domain.OrganizerProfile) error {
	m := model.FromDomainOrganizer(o)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("failed to create organizer profile: %w", err)
	}
	*o = *m.ToDomain()
	return nil
}

func (r *organizerRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.OrganizerProfile, error) {
	var m model.OrganizerProfileModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("organizer", id)
		}
		return nil, fmt.Errorf("failed to find organizer by id: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *organizerRepo) FindByUserID(ctx context.Context, userID uuid.UUID) (*domain.OrganizerProfile, error) {
	var m model.OrganizerProfileModel
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("organizer", userID)
		}
		return nil, fmt.Errorf("failed to find organizer by user id: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *organizerRepo) Update(ctx context.Context, o *domain.OrganizerProfile) error {
	m := model.FromDomainOrganizer(o)
	res := r.db.WithContext(ctx).
		Model(&model.OrganizerProfileModel{}).
		Where("id = ?", o.ID).
		Updates(map[string]any{
			"business_name":    m.BusinessName,
			"business_phone":   m.BusinessPhone,
			"tax_id":           m.TaxID,
			"description":      m.Description,
			"approval_status":  m.ApprovalStatus,
			"rejection_reason": m.RejectionReason,
			"approved_by":      m.ApprovedBy,
			"approved_at":      m.ApprovedAt,
		})
	if res.Error != nil {
		return fmt.Errorf("failed to update organizer profile: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.NewNotFound("organizer", o.ID)
	}
	return nil
}

func (r *organizerRepo) List(ctx context.Context, status domain.OrganizerApprovalStatus, page, limit int) ([]*domain.OrganizerProfile, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	query := r.db.WithContext(ctx).Model(&model.OrganizerProfileModel{})
	if strings.TrimSpace(string(status)) != "" {
		query = query.Where("approval_status = ?", string(status))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count organizer profiles: %w", err)
	}

	var rows []model.OrganizerProfileModel
	if err := query.
		Order("created_at ASC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list organizer profiles: %w", err)
	}

	profiles := make([]*domain.OrganizerProfile, 0, len(rows))
	for i := range rows {
		profiles = append(profiles, rows[i].ToDomain())
	}
	return profiles, total, nil
}
