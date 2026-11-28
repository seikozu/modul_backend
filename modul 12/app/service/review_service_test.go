package service

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"modul12/app/model"
	"modul12/helper"
)

func TestReviewService_Create(t *testing.T) {
	reviewRepo := newFakeReviewRepo()
	courseRepo := newFakeCourseRepo()
	courseRepo.courses[1] = model.Course{ID: 1, Code: "IF101", Name: "Pemrograman Web"}

	perms := helper.NewPermissionSet(map[string][]string{
		"user": {"review:create"},
	})

	svc := NewReviewService(reviewRepo, courseRepo, perms)
	app := fiber.New()

	app.Post("/courses/:id/reviews", func(c *fiber.Ctx) error {
		c.Locals("user", helper.AuthUser{UserID: 10, Role: "user"})
		return svc.Create(c)
	})

	t.Run("berhasil membuat ulasan", func(t *testing.T) {
		reqBody, _ := json.Marshal(model.CreateReviewRequest{
			Rating:  5,
			Comment: "Materi sangat jelas dan praktis",
			Tags:    []string{" JELAS ", "praktis"},
		})

		req := httptest.NewRequest("POST", "/courses/1/reviews", bytes.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("gagal eksekusi request: %v", err)
		}

		if resp.StatusCode != fiber.StatusCreated {
			t.Errorf("status code = %d, seharusnya 201", resp.StatusCode)
		}
	})

	t.Run("kelas tidak ditemukan", func(t *testing.T) {
		reqBody, _ := json.Marshal(model.CreateReviewRequest{Rating: 4, Comment: "Cukup baik"})
		req := httptest.NewRequest("POST", "/courses/999/reviews", bytes.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("gagal eksekusi request: %v", err)
		}

		if resp.StatusCode != fiber.StatusNotFound {
			t.Errorf("status code = %d, seharusnya 404", resp.StatusCode)
		}
	})
}