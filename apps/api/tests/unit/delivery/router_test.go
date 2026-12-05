package delivery_test

import (
	"testing"

	httpDelivery "github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http"
	v1 "github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/handler"
	"github.com/stretchr/testify/assert"
)

func TestNewRouter_AllV1RoutesMountWithoutPanic(t *testing.T) {
	assert.NotPanics(t, func() {
		router := httpDelivery.NewRouter(httpDelivery.RouterConfig{
			Env: "test",
			V1Handlers: v1.Handlers{
				Auth:       &handler.AuthHandler{},
				Upload:     &handler.UploadHandler{},
				Organizer:  &handler.OrganizerHandler{},
				Event:      &handler.EventHandler{},
				TicketType: &handler.TicketTypeHandler{},
				Staff:      &handler.StaffHandler{},
				Booking:    &handler.BookingHandler{},
				Ticket:     &handler.TicketHandler{},
				Finance:    &handler.FinanceHandler{},
			},
		})
		assert.NotNil(t, router)
	})
}

