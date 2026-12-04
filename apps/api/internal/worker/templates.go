package worker

import (
	"bytes"
	"embed"
	"html/template"
	"path"
	"strings"
)

//go:embed templates
var templateFS embed.FS

// renderTemplate renders a named English email template with the given data.
func renderTemplate(name string, data any) (string, error) {
	return renderTemplateWithLocale("en", name, data)
}

// renderTemplateWithLocale renders a localized email template from templates/<locale>/<name>.html,
// falling back to templates/en/<name>.html when the requested locale is missing.
func renderTemplateWithLocale(locale, name string, data any) (string, error) {
	loc := strings.ToLower(strings.TrimSpace(locale))
	if loc == "" {
		loc = "en"
	}

	candidates := []string{
		path.Join("templates", loc, name+".html"),
		path.Join("templates", "en", name+".html"),
	}

	var tmpl *template.Template
	var err error
	for _, p := range candidates {
		tmpl, err = template.ParseFS(templateFS, p)
		if err == nil {
			break
		}
	}
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// renderWelcomeEmail renders the welcome email template.
func renderWelcomeEmail(name string) string {
	body, _ := renderTemplate("welcome", map[string]any{"Name": name})
	return body
}

// renderPasswordResetEmail renders the password reset email template.
func renderPasswordResetEmail(resetToken string) string {
	body, _ := renderTemplate("password_reset", map[string]any{"ResetToken": resetToken})
	return body
}

// renderTicketSaleEmail renders the ticket sale confirmation email template.
func renderTicketSaleEmail(name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, totalAmount string) string {
	body, _ := renderTemplate("ticket_sale", map[string]any{
		"Name":             name,
		"EventTitle":       eventTitle,
		"EventVenue":       eventVenue,
		"EventDate":        eventDate,
		"TicketNumber":     ticketNumber,
		"QRToken":          qrToken,
		"BookingReference": bookingReference,
		"TotalAmount":      totalAmount,
	})
	return body
}

// renderRefundEmail renders the refund confirmation email template.
func renderRefundEmail(name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, refundAmount, platformFeeKept string) string {
	body, _ := renderTemplate("refund_approved", map[string]any{
		"Name":             name,
		"EventTitle":       eventTitle,
		"EventVenue":       eventVenue,
		"EventDate":        eventDate,
		"TicketNumber":     ticketNumber,
		"QRToken":          qrToken,
		"BookingReference": bookingReference,
		"RefundAmount":     refundAmount,
		"PlatformFeeKept":  platformFeeKept,
	})
	return body
}

// renderEventCancelledEmail renders the event cancellation + full refund email template.
func renderEventCancelledEmail(name, eventTitle, eventVenue, eventDate, bookingReference, refundAmount string) string {
	body, _ := renderTemplate("event_cancelled", map[string]any{
		"Name":             name,
		"EventTitle":       eventTitle,
		"EventVenue":       eventVenue,
		"EventDate":        eventDate,
		"BookingReference": bookingReference,
		"RefundAmount":     refundAmount,
	})
	return body
}
