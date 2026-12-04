package worker

import (
	"bytes"
	"html/template"
	"path/filepath"
)

// renderTemplate renders a named template with the given data.
func renderTemplate(name string, data any) (string, error) {
	tmpl, err := template.ParseFiles(filepath.Join("templates", name+".html"))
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
