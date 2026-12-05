package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// TicketTypeModel represents the persistence schema for ticket types in PostgreSQL.
type TicketTypeModel struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventID       uuid.UUID `gorm:"type:uuid;not null;index"`
	Name          string    `gorm:"type:varchar(120);not null"`
	Description   *string   `gorm:"type:text"`
	PriceMinor    int64     `gorm:"type:bigint;not null"`
	Currency      string    `gorm:"type:char(3);not null;default:'ETB'"`
	QuantityTotal int       `gorm:"type:integer;not null"`
	QuantitySold  int       `gorm:"type:integer;not null;default:0"`
	SaleStart     time.Time `gorm:"type:timestamptz;not null"`
	SaleEnd       time.Time `gorm:"type:timestamptz;not null"`
	MaxPerOrder   int       `gorm:"type:integer;not null;default:10"`
	Status        string    `gorm:"type:varchar(20);not null;default:'active';index"`
	SortOrder     int       `gorm:"type:integer;not null;default:0"`
	CreatedAt     time.Time `gorm:"type:timestamptz;not null"`
	UpdatedAt     time.Time `gorm:"type:timestamptz;not null"`
}

func (TicketTypeModel) TableName() string {
	return "ticket_types"
}

// ToDomain maps the GORM persistence model to the pure business domain entity.
func (m *TicketTypeModel) ToDomain() *domain.TicketType {
	if m == nil {
		return nil
	}
	return &domain.TicketType{
		ID:            m.ID,
		EventID:       m.EventID,
		Name:          m.Name,
		Description:   m.Description,
		PriceMinor:    m.PriceMinor,
		Currency:      m.Currency,
		QuantityTotal: m.QuantityTotal,
		QuantitySold:  m.QuantitySold,
		SaleStart:     m.SaleStart,
		SaleEnd:       m.SaleEnd,
		MaxPerOrder:   m.MaxPerOrder,
		Status:        domain.TicketTypeStatus(m.Status),
		SortOrder:     m.SortOrder,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
	}
}

// FromDomainTicketType creates a GORM persistence model from a domain TicketType entity.
func FromDomainTicketType(t *domain.TicketType) *TicketTypeModel {
	if t == nil {
		return nil
	}
	status := string(t.Status)
	if status == "" {
		status = string(domain.TicketTypeActive)
	}
	return &TicketTypeModel{
		ID:            t.ID,
		EventID:       t.EventID,
		Name:          t.Name,
		Description:   t.Description,
		PriceMinor:    t.PriceMinor,
		Currency:      t.Currency,
		QuantityTotal: t.QuantityTotal,
		QuantitySold:  t.QuantitySold,
		SaleStart:     t.SaleStart,
		SaleEnd:       t.SaleEnd,
		MaxPerOrder:   t.MaxPerOrder,
		Status:        status,
		SortOrder:     t.SortOrder,
		CreatedAt:     t.CreatedAt,
		UpdatedAt:     t.UpdatedAt,
	}
}
