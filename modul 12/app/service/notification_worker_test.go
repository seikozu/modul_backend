package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"testing"

	"github.com/hibiken/asynq"

	"modul12/app/model"
)

func TestNotificationWorker_ProcessTask(t *testing.T) {
	notifRepo := newFakeNotificationRepo()
	userRepo := newFakeUserRepo()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	userRepo.users[5] = model.User{
		ID:       5,
		Username: "budi",
		Email:    "budi@student.unair.ac.id",
	}

	worker := NewNotificationWorker(userRepo, notifRepo, nil, nil, logger)

	payloadBytes, _ := json.Marshal(model.NotificationEventPayload{
		EventType: model.EventEnrollmentCreated,
		Event: model.EnrollmentEvent{
			UserID:     5,
			CourseID:   10,
			CourseCode: "IF201",
			CourseName: "Struktur Data",
		},
	})

	task := asynq.NewTask(model.TypeNotificationSend, payloadBytes)
	ctx := context.Background()

	err := worker.ProcessTask(ctx, task)
	if err != nil {
		t.Fatalf("ProcessTask gagal: %v", err)
	}

	if len(notifRepo.notifications) != 1 {
		t.Fatalf("jumlah notifikasi tersimpan = %d, seharusnya 1", len(notifRepo.notifications))
	}

	n := notifRepo.notifications[0]
	if n.UserID != 5 {
		t.Errorf("UserID notifikasi = %d, seharusnya 5", n.UserID)
	}
	if n.Channel != "email" {
		t.Errorf("Channel = %q, seharusnya email", n.Channel)
	}
}