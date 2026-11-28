package service

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"

	"modul10/app/model"
	"modul10/app/repository"
	"modul10/helper"
)

type PortfolioService struct {
	portfolios repository.PortfolioRepository
	students   repository.StudentRepository
}

func NewPortfolioService(portfolios repository.PortfolioRepository, students repository.StudentRepository) *PortfolioService {
	return &PortfolioService{portfolios: portfolios, students: students}
}

func (s *PortfolioService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	studentID, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id mahasiswa tidak valid")
	}

	pf, err := s.portfolios.GetByStudentID(ctx, studentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("portofolio belum dibuat")
		}
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "portofolio ditemukan", pf)
}

func (s *PortfolioService) Upsert(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	studentID, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id mahasiswa tidak valid")
	}

	var req model.UpsertPortfolioRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	// Pastikan student ada di PostgreSQL
	if _, err := s.students.FindByID(ctx, studentID); err != nil {
		return helper.NotFound("mahasiswa tidak ditemukan di PostgreSQL")
	}

	pf, err := s.portfolios.Upsert(ctx, studentID, req)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "portofolio berhasil diperbarui", pf)
}

func (s *PortfolioService) AddProject(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	studentID, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id mahasiswa tidak valid")
	}

	var req model.AddProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}
	req.Technologies = NormalizeTags(req.Technologies)
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	pf, err := s.portfolios.AddProject(ctx, studentID, model.Project{
		Title: req.Title, Technologies: req.Technologies, Link: req.Link, Year: req.Year,
	})
	if err != nil {
		if errors.Is(err, repository.ErrProjectLimit) {
			return helper.NewError(fiber.StatusConflict, "PROJECT_LIMIT", "jumlah proyek sudah mencapai batas maksimum 20")
		}
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("portofolio belum dibuat")
		}
		return helper.Internal(err)
	}
	return helper.Created(c, "proyek berhasil ditambahkan", pf, "")
}

func (s *PortfolioService) DeleteProject(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	studentID, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id mahasiswa tidak valid")
	}
	projectID := strings.TrimSpace(c.Params("projectId"))

	if err := s.portfolios.DeleteProject(ctx, studentID, projectID); err != nil {
		if errors.Is(err, repository.ErrInvalidID) {
			return helper.BadRequest("format id proyek tidak valid")
		}
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("portofolio tidak ditemukan")
		}
		return helper.Internal(err)
	}
	return helper.NoContent(c)
}

func (s *PortfolioService) TopTechnologies(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	stats, err := s.portfolios.TopTechnologies(ctx)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "10 teknologi terpopuler berhasil diambil", stats)
}