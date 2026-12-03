package application_test

import (
	"context"
	"time"

	"github.com/brothers-it/ticket-platform/api/internal/domain"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/jwt"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, u *domain.User) error {
	args := m.Called(ctx, u)
	return args.Error(0)
}

func (m *MockUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, u *domain.User) error {
	args := m.Called(ctx, u)
	return args.Error(0)
}

func (m *MockUserRepository) AnonymizeAndDelete(ctx context.Context, id uuid.UUID, anonEmail string) error {
	args := m.Called(ctx, id, anonEmail)
	return args.Error(0)
}

type MockOrganizerRepository struct {
	mock.Mock
}

func (m *MockOrganizerRepository) Create(ctx context.Context, p *domain.OrganizerProfile) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *MockOrganizerRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.OrganizerProfile, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.OrganizerProfile), args.Error(1)
}

func (m *MockOrganizerRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (*domain.OrganizerProfile, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.OrganizerProfile), args.Error(1)
}

func (m *MockOrganizerRepository) Update(ctx context.Context, p *domain.OrganizerProfile) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *MockOrganizerRepository) List(ctx context.Context, status domain.OrganizerApprovalStatus, page, limit int) ([]*domain.OrganizerProfile, int64, error) {
	args := m.Called(ctx, status, page, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*domain.OrganizerProfile), args.Get(1).(int64), args.Error(2)
}

type MockSessionRepository struct {
	mock.Mock
}

func (m *MockSessionRepository) Create(ctx context.Context, s *domain.Session) error {
	args := m.Called(ctx, s)
	return args.Error(0)
}

func (m *MockSessionRepository) FindByTokenHash(ctx context.Context, tokenHash string) (*domain.Session, error) {
	args := m.Called(ctx, tokenHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Session), args.Error(1)
}

func (m *MockSessionRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSessionRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockSessionRepository) DeleteByTokenHash(ctx context.Context, tokenHash string) error {
	args := m.Called(ctx, tokenHash)
	return args.Error(0)
}

type MockPasswordResetTokenRepository struct {
	mock.Mock
}

func (m *MockPasswordResetTokenRepository) Create(ctx context.Context, token *domain.PasswordResetToken) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}

func (m *MockPasswordResetTokenRepository) FindByTokenHash(ctx context.Context, tokenHash string) (*domain.PasswordResetToken, error) {
	args := m.Called(ctx, tokenHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.PasswordResetToken), args.Error(1)
}

func (m *MockPasswordResetTokenRepository) MarkAsUsed(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockPasswordResetTokenRepository) DeleteExpired(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

type MockJWTManager struct {
	mock.Mock
}

func (m *MockJWTManager) Generate(userID uuid.UUID, email string, role domain.Role, ttl time.Duration) (string, string, error) {
	args := m.Called(userID, email, role, ttl)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *MockJWTManager) Verify(tokenString string) (*jwt.Claims, error) {
	args := m.Called(tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jwt.Claims), args.Error(1)
}

type MockEmailDispatcher struct {
	mock.Mock
}

func (m *MockEmailDispatcher) DispatchWelcomeEmail(ctx context.Context, email, name string) error {
	args := m.Called(ctx, email, name)
	return args.Error(0)
}

func (m *MockEmailDispatcher) DispatchPasswordResetEmail(ctx context.Context, email, resetToken string) error {
	args := m.Called(ctx, email, resetToken)
	return args.Error(0)
}

func (m *MockEmailDispatcher) Close() {
	m.Called()
}

type MockEventRepository struct {
	mock.Mock
}

func (m *MockEventRepository) Create(ctx context.Context, e *domain.Event) error {
	args := m.Called(ctx, e)
	if args.Get(0) != nil {
		*e = *args.Get(0).(*domain.Event)
	}
	return args.Error(0)
}

func (m *MockEventRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Event), args.Error(1)
}

func (m *MockEventRepository) FindBySlug(ctx context.Context, slug string) (*domain.Event, error) {
	args := m.Called(ctx, slug)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Event), args.Error(1)
}

func (m *MockEventRepository) Update(ctx context.Context, e *domain.Event) error {
	args := m.Called(ctx, e)
	return args.Error(0)
}

func (m *MockEventRepository) ListPublished(ctx context.Context, filter domain.EventFilter) ([]*domain.Event, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*domain.Event), args.Get(1).(int64), args.Error(2)
}

func (m *MockEventRepository) ListByOrganizer(ctx context.Context, organizerID uuid.UUID, page, limit int) ([]*domain.Event, int64, error) {
	args := m.Called(ctx, organizerID, page, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*domain.Event), args.Get(1).(int64), args.Error(2)
}

func (m *MockEventRepository) CanPublish(ctx context.Context, eventID, organizerID uuid.UUID) (*domain.Event, error) {
	args := m.Called(ctx, eventID, organizerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Event), args.Error(1)
}

func (m *MockEventRepository) CanCancel(ctx context.Context, eventID, organizerID uuid.UUID) (*domain.Event, error) {
	args := m.Called(ctx, eventID, organizerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Event), args.Error(1)
}

func (m *MockEventRepository) ExpirePastEvents(ctx context.Context, now time.Time) (int64, error) {
	args := m.Called(ctx, now)
	return args.Get(0).(int64), args.Error(1)
}

type MockTicketTypeRepository struct {
	mock.Mock
}

func (m *MockTicketTypeRepository) Create(ctx context.Context, t *domain.TicketType) error {
	args := m.Called(ctx, t)
	if args.Get(0) != nil {
		*t = *args.Get(0).(*domain.TicketType)
	}
	return args.Error(0)
}

func (m *MockTicketTypeRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.TicketType, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.TicketType), args.Error(1)
}

func (m *MockTicketTypeRepository) ListByEvent(ctx context.Context, eventID uuid.UUID) ([]*domain.TicketType, error) {
	args := m.Called(ctx, eventID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.TicketType), args.Error(1)
}

func (m *MockTicketTypeRepository) Update(ctx context.Context, t *domain.TicketType) error {
	args := m.Called(ctx, t)
	return args.Error(0)
}

type MockEventAssignmentRepository struct {
	mock.Mock
}

func (m *MockEventAssignmentRepository) Create(ctx context.Context, a *domain.EventAssignment) error {
	args := m.Called(ctx, a)
	if args.Get(0) != nil {
		*a = *args.Get(0).(*domain.EventAssignment)
	}
	return args.Error(0)
}

func (m *MockEventAssignmentRepository) ListByEvent(ctx context.Context, eventID uuid.UUID) ([]*domain.EventAssignment, error) {
	args := m.Called(ctx, eventID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.EventAssignment), args.Error(1)
}

func (m *MockEventAssignmentRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]*domain.EventAssignment, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.EventAssignment), args.Error(1)
}

func (m *MockEventAssignmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockEventAssignmentRepository) Exists(ctx context.Context, eventID, userID uuid.UUID, role domain.Role) (bool, error) {
	args := m.Called(ctx, eventID, userID, role)
	return args.Bool(0), args.Error(1)
}

func (m *MockEventAssignmentRepository) IsStaff(ctx context.Context, eventID, userID uuid.UUID) (bool, error) {
	args := m.Called(ctx, eventID, userID)
	return args.Bool(0), args.Error(1)
}
