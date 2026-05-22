package service

import (
	"QuickSlot/internal/model"
	"QuickSlot/internal/repository"
	"QuickSlot/pkg/events"
	"QuickSlot/pkg/kafka"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"
)

type AppointmentService struct {
	repo      repository.AppointmentRepository
	users     repository.UserRepository
	publisher kafka.Publisher
}

func NewAppointmentService(
	r repository.AppointmentRepository,
	users repository.UserRepository,
	publisher kafka.Publisher,
) *AppointmentService {
	return &AppointmentService{repo: r, users: users, publisher: publisher}
}

func (s *AppointmentService) BookSlot(ctx context.Context, userID, slotID int64) (*model.Appointment, error) {
	appointment, err := s.repo.BookSlot(ctx, userID, slotID)
	if err != nil {
		return nil, err
	}

	s.emitNotification(ctx, events.TypeAppointmentBooked, userID, appointment.ID, appointment.SlotID)
	return appointment, nil
}

func (s *AppointmentService) CancelBooking(ctx context.Context, userID, appointmentID int64) error {
	appointment, err := s.repo.CancelBooking(ctx, userID, appointmentID)
	if err != nil {
		return err
	}

	s.emitNotification(ctx, events.TypeAppointmentCancelled, userID, appointment.ID, appointment.SlotID)
	return nil
}

func (s *AppointmentService) GetUserHistory(ctx context.Context, userID int64, from, to *time.Time) ([]model.AppointmentHistoryItem, error) {
	return s.repo.GetUserHistory(ctx, userID, from, to)
}

func (s *AppointmentService) emitNotification(ctx context.Context, eventType string, userID, appointmentID, slotID int64) {
	if s.publisher == nil {
		return
	}

	user, err := s.users.GetUserByID(userID)
	if err != nil {
		log.Printf("notification skipped: user lookup failed: %v", err)
		return
	}

	event := events.NewNotificationEvent(eventType, userID, user.Email, appointmentID, slotID)
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf("notification skipped: marshal failed: %v", err)
		return
	}

	key := fmt.Sprintf("%d", appointmentID)
	if err := s.publisher.Publish(ctx, events.TopicNotifications, key, payload); err != nil {
		log.Printf("notification publish failed: %v", err)
	}
}
