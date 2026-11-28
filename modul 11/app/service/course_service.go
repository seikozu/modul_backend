package service

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"modul11/app/model"
	"modul11/app/repository"
	"modul11/helper"
)

type CourseService struct {
	courses repository.CourseRepository
	outbox  repository.OutboxRepository
	tx      *repository.TxManager
}

func NewCourseService(
	courses repository.CourseRepository,
	outbox repository.OutboxRepository,
	tx *repository.TxManager,
) *CourseService {
	return &CourseService{courses: courses, outbox: outbox, tx: tx}
}

func (s *CourseService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	courses, err := s.courses.FindAll(ctx)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "daftar kelas berhasil diambil", courses)
}

func (s *CourseService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id kelas tidak valid")
	}

	course, err := s.courses.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("kelas tidak ditemukan")
		}
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "detail kelas berhasil diambil", course)
}

func (s *CourseService) Mine(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	current, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("belum terautentikasi")
	}

	courses, err := s.courses.FindByUser(ctx, current.UserID)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "krs berhasil diambil", courses)
}

func (s *CourseService) Enroll(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	current, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("belum terautentikasi")
	}

	courseID, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id kelas tidak valid")
	}

	var result model.EnrollmentResult
	err := s.tx.WithTx(ctx, func(tx repository.DBTX) error {
		repo := s.courses.WithTx(tx)

		// 1. Ambil data kelas
		course, err := repo.FindByID(ctx, courseID)
		if err != nil {
			return err
		}

		// 2. Tambah jumlah pendaftar
		enrolled, err := repo.IncrementEnrolled(ctx, courseID)
		if err != nil {
			return err
		}

		// 3. Catat event ke outbox dalam transaksi yang sama
		if err := s.outbox.WithTx(tx).Insert(ctx, model.EventEnrollmentCreated, model.EnrollmentEvent{
			UserID:     current.UserID,
			CourseID:   enrolled.ID,
			CourseCode: enrolled.Code,
			CourseName: enrolled.Name,
		}); err != nil {
			return err
		}

		// 4. Masukkan baris pendaftaran
		if err := repo.InsertEnrollment(ctx, courseID, current.UserID); err != nil {
			return err
		}

		result = model.EnrollmentResult{Course: course}
		return nil
	})

	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("kelas tidak ditemukan")
		}
		if errors.Is(err, repository.ErrCourseFull) {
			return helper.NewError(fiber.StatusConflict, "COURSE_FULL", "kuota kelas sudah penuh")
		}
		if errors.Is(err, repository.ErrAlreadyEnrolled) {
			return helper.NewError(fiber.StatusConflict, "ALREADY_ENROLLED", "sudah terdaftar di kelas ini")
		}
		return helper.Internal(err)
	}

	return helper.Created(c, "berhasil mendaftar kelas", result, "")
}

func (s *CourseService) Drop(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	current, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("belum terautentikasi")
	}

	courseID, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id kelas tidak valid")
	}

	err := s.tx.WithTx(ctx, func(tx repository.DBTX) error {
		repo := s.courses.WithTx(tx)

		if err := repo.DeleteEnrollment(ctx, courseID, current.UserID); err != nil {
			return err
		}
		course, err := repo.DecrementEnrolled(ctx, courseID)
		if err != nil {
			return err
		}

		return s.outbox.WithTx(tx).Insert(ctx, model.EventEnrollmentDropped, model.EnrollmentEvent{
			UserID:     current.UserID,
			CourseID:   course.ID,
			CourseCode: course.Code,
			CourseName: course.Name,
		})
	})

	if err != nil {
		if errors.Is(err, repository.ErrNotEnrolled) {
			return helper.NotFound("anda tidak terdaftar di kelas ini")
		}
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("kelas tidak ditemukan")
		}
		return helper.Internal(err)
	}

	return helper.NoContent(c)
}

func (s *CourseService) Swap(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	current, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("belum terautentikasi")
	}

	var req model.SwapEnrollmentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body request tidak valid")
	}

	err := s.tx.WithTx(ctx, func(tx repository.DBTX) error {
		repo := s.courses.WithTx(tx)

		if err := repo.DeleteEnrollment(ctx, req.FromCourseID, current.UserID); err != nil {
			return err
		}
		from, err := repo.DecrementEnrolled(ctx, req.FromCourseID)
		if err != nil {
			return err
		}

		to, err := repo.IncrementEnrolled(ctx, req.ToCourseID)
		if err != nil {
			return err
		}
		if err := repo.InsertEnrollment(ctx, req.ToCourseID, current.UserID); err != nil {
			return err
		}

		return s.outbox.WithTx(tx).Insert(ctx, model.EventEnrollmentSwapped, model.EnrollmentEvent{
			UserID:         current.UserID,
			CourseID:       to.ID,
			CourseCode:     to.Code,
			CourseName:     to.Name,
			FromCourseCode: from.Code,
			FromCourseName: from.Name,
		})
	})

	if err != nil {
		if errors.Is(err, repository.ErrNotEnrolled) {
			return helper.NotFound("anda tidak terdaftar di kelas asal")
		}
		if errors.Is(err, repository.ErrCourseFull) {
			return helper.NewError(fiber.StatusConflict, "COURSE_FULL", "kuota kelas tujuan sudah penuh")
		}
		if errors.Is(err, repository.ErrAlreadyEnrolled) {
			return helper.NewError(fiber.StatusConflict, "ALREADY_ENROLLED", "sudah terdaftar di kelas tujuan")
		}
		return helper.Internal(err)
	}

	return helper.Success(c, fiber.StatusOK, "berhasil pindah kelas", nil)
}