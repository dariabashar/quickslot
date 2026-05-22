package notify

import (
	"context"
	"fmt"
	"log"
)

type Sender interface {
	Send(ctx context.Context, to, subject, body string) error
}

type LogSender struct{}

func (LogSender) Send(_ context.Context, to, subject, body string) error {
	log.Printf("[notification] to=%s subject=%q body=%s", to, subject, body)
	return nil
}

func SubjectFor(eventType string) string {
	switch eventType {
	case "appointment.booked":
		return "QuickSlot: запись подтверждена"
	case "appointment.cancelled":
		return "QuickSlot: запись отменена"
	default:
		return "QuickSlot: уведомление"
	}
}

func BodyFor(eventType string, appointmentID, slotID int64) string {
	switch eventType {
	case "appointment.booked":
		return fmt.Sprintf("Ваша запись #%d на слот #%d подтверждена.", appointmentID, slotID)
	case "appointment.cancelled":
		return fmt.Sprintf("Запись #%d (слот #%d) отменена.", appointmentID, slotID)
	default:
		return fmt.Sprintf("Событие %s: appointment=%d slot=%d", eventType, appointmentID, slotID)
	}
}
