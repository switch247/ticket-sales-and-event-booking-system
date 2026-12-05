package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
)

type eventAssignmentRepo struct {
	db *gorm.DB
}

// NewEventAssignmentRepository instantiates a PostgreSQL-backed repository for event assignments.
func NewEventAssignmentRepository(db *gorm.DB) domain.EventAssignmentRepository {
	return &eventAssignmentRepo{db: db}
}

func (r *eventAssignmentRepo) Create(ctx context.Context, a *domain.EventAssignment) error {
	m := model.FromDomainEventAssignment(a)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("failed to create event assignment: %w", err)
	}
	*a = *m.ToDomain()
	return nil
}

func (r *eventAssignmentRepo) ListByEvent(ctx context.Context, eventID uuid.UUID) ([]*domain.EventAssignment, error) {
	var rows []model.EventAssignmentModel
	if err := r.db.WithContext(ctx).
		Where("event_id = ?", eventID).
		Order("created_at ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list event assignments: %w", err)
	}
	assignments := make([]*domain.EventAssignment, 0, len(rows))
	for i := range rows {
		assignments = append(assignments, rows[i].ToDomain())
	}
	return assignments, nil
}

func (r *eventAssignmentRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]*domain.EventAssignment, error) {
	var rows []model.EventAssignmentModel
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list user assignments: %w", err)
	}
	assignments := make([]*domain.EventAssignment, 0, len(rows))
	for i := range rows {
		assignments = append(assignments, rows[i].ToDomain())
	}
	return assignments, nil
}

func (r *eventAssignmentRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.EventAssignmentModel{})
	if res.Error != nil {
		return fmt.Errorf("failed to delete event assignment: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.NewNotFound("event_assignment", id)
	}
	return nil
}

func (r *eventAssignmentRepo) DeleteByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("event_id = ? AND user_id = ?", eventID, userID).
		Delete(&model.EventAssignmentModel{})
	if res.Error != nil {
		return fmt.Errorf("failed to delete event assignment: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.NewNotFound("event_assignment", uuid.Nil)
	}
	return nil
}

func (r *eventAssignmentRepo) Exists(ctx context.Context, eventID, userID uuid.UUID, role domain.Role) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.EventAssignmentModel{}).
		Where("event_id = ? AND user_id = ? AND assignment_role = ?", eventID, userID, string(role)).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check event assignment existence: %w", err)
	}
	return count > 0, nil
}

// IsStaff checks whether the user has a pos or scanner assignment for the given event.
func (r *eventAssignmentRepo) IsStaff(ctx context.Context, eventID, userID uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.EventAssignmentModel{}).
		Where("event_id = ? AND user_id = ? AND assignment_role IN (?, ?)",
			eventID, userID, string(domain.RolePOS), string(domain.RoleScanner)).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check staff status: %w", err)
	}
	return count > 0, nil
}

var _ = errors.Is
