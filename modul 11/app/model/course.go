package model

import "time"

type Course struct {
	ID            int       `json:"id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Credits       int       `json:"credits"`
	Quota         int       `json:"quota"`
	Capacity      int    	`json:"capacity"`
	EnrolledCount int       `json:"enrolled_count"`
	Version       int       `json:"version"`
	CreatedAt     time.Time `json:"created_at"`
}

type EnrollmentResult struct {
	Course Course `json:"course"`
}

type SwapEnrollmentRequest struct {
	FromCourseID int `json:"from_course_id" validate:"required"`
	ToCourseID   int `json:"to_course_id"   validate:"required"`
}