package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"modul11/app/model"
)

var (
	ErrCourseFull      = errors.New("kuota kelas sudah penuh")
	ErrAlreadyEnrolled = errors.New("sudah terdaftar di kelas ini")
	ErrNotEnrolled     = errors.New("tidak terdaftar di kelas ini")
)

type CourseRepository interface {
	WithTx(tx DBTX) CourseRepository
	FindAll(ctx context.Context) ([]model.Course, error)
	FindByID(ctx context.Context, id int) (model.Course, error)
	FindByUser(ctx context.Context, userID int) ([]model.Course, error)
	IncrementEnrolled(ctx context.Context, courseID int) (model.Course, error)
	DecrementEnrolled(ctx context.Context, courseID int) (model.Course, error)
	InsertEnrollment(ctx context.Context, courseID, userID int) error
	DeleteEnrollment(ctx context.Context, courseID, userID int) error
	IsEnrolled(ctx context.Context, courseID, userID int) (bool, error)
}

type coursePostgresRepository struct {
	db DBTX
}

func NewCourseRepository(db DBTX) CourseRepository {
	return &coursePostgresRepository{db: db}
}

func (r *coursePostgresRepository) WithTx(tx DBTX) CourseRepository {
	return &coursePostgresRepository{db: tx}
}

func (r *coursePostgresRepository) FindAll(ctx context.Context) ([]model.Course, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, code, name, capacity, enrolled_count
		FROM courses
		ORDER BY code ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("mengambil daftar kelas: %w", err)
	}
	defer rows.Close()

	var courses []model.Course
	for rows.Next() {
		var c model.Course
		if err := rows.Scan(&c.ID, &c.Code, &c.Name, &c.Capacity, &c.EnrolledCount); err != nil {
			return nil, fmt.Errorf("membaca row kelas: %w", err)
		}
		courses = append(courses, c)
	}
	return courses, rows.Err()
}

func (r *coursePostgresRepository) FindByID(ctx context.Context, id int) (model.Course, error) {
	var c model.Course
	err := r.db.QueryRow(ctx, `
		SELECT id, code, name, capacity, enrolled_count
		FROM courses
		WHERE id = $1
	`, id).Scan(&c.ID, &c.Code, &c.Name, &c.Capacity, &c.EnrolledCount)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Course{}, ErrNotFound
	}
	if err != nil {
		return model.Course{}, fmt.Errorf("mengambil detail kelas: %w", err)
	}
	return c, nil
}

func (r *coursePostgresRepository) FindByUser(ctx context.Context, userID int) ([]model.Course, error) {
	rows, err := r.db.Query(ctx, `
		SELECT c.id, c.code, c.name, c.capacity, c.enrolled_count
		FROM courses c
		JOIN enrollments e ON e.course_id = c.id
		WHERE e.user_id = $1
		ORDER BY c.code ASC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("mengambil krs mahasiswa: %w", err)
	}
	defer rows.Close()

	var courses []model.Course
	for rows.Next() {
		var c model.Course
		if err := rows.Scan(&c.ID, &c.Code, &c.Name, &c.Capacity, &c.EnrolledCount); err != nil {
			return nil, fmt.Errorf("membaca row krs: %w", err)
		}
		courses = append(courses, c)
	}
	return courses, rows.Err()
}

func (r *coursePostgresRepository) IncrementEnrolled(ctx context.Context, courseID int) (model.Course, error) {
	var c model.Course
	err := r.db.QueryRow(ctx, `
		UPDATE courses
		SET enrolled_count = enrolled_count + 1
		WHERE id = $1
		RETURNING id, code, name, capacity, enrolled_count
	`, courseID).Scan(&c.ID, &c.Code, &c.Name, &c.Capacity, &c.EnrolledCount)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Course{}, ErrNotFound
	}
	if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23514" { // check_violation
		return model.Course{}, ErrCourseFull
	}
	if err != nil {
		return model.Course{}, fmt.Errorf("menambah peserta kelas: %w", err)
	}
	return c, nil
}

func (r *coursePostgresRepository) DecrementEnrolled(ctx context.Context, courseID int) (model.Course, error) {
	var c model.Course
	err := r.db.QueryRow(ctx, `
		UPDATE courses
		SET enrolled_count = enrolled_count - 1
		WHERE id = $1
		RETURNING id, code, name, capacity, enrolled_count
	`, courseID).Scan(&c.ID, &c.Code, &c.Name, &c.Capacity, &c.EnrolledCount)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Course{}, ErrNotFound
	}
	if err != nil {
		return model.Course{}, fmt.Errorf("mengurangi peserta kelas: %w", err)
	}
	return c, nil
}

func (r *coursePostgresRepository) InsertEnrollment(ctx context.Context, courseID, userID int) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO enrollments (course_id, user_id)
		VALUES ($1, $2)
	`, courseID, userID)

	if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" { // unique_violation
		return ErrAlreadyEnrolled
	}
	if err != nil {
		return fmt.Errorf("mencatat pendaftaran: %w", err)
	}
	return nil
}

func (r *coursePostgresRepository) DeleteEnrollment(ctx context.Context, courseID, userID int) error {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM enrollments
		WHERE course_id = $1 AND user_id = $2
	`, courseID, userID)

	if err != nil {
		return fmt.Errorf("menghapus pendaftaran: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotEnrolled
	}
	return nil
}

func (r *coursePostgresRepository) IsEnrolled(ctx context.Context, courseID, userID int) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM enrollments
			WHERE course_id = $1 AND user_id = $2
		)
	`, courseID, userID).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("mengecek pendaftaran: %w", err)
	}
	return exists, nil
}