package service

import (
	"context"
	"fmt"
	"slices"

	"modul12/app/model"
	"modul12/app/repository"
)

type fakeReviewRepo struct {
	reviews []model.Review
	nextID  int
}

func newFakeReviewRepo() *fakeReviewRepo {
	return &fakeReviewRepo{nextID: 1}
}

func (f *fakeReviewRepo) Insert(ctx context.Context, rev model.Review) (model.Review, error) {
	rev.ID = fmt.Sprintf("rev-%d", f.nextID)
	f.nextID++
	f.reviews = append(f.reviews, rev)
	return rev, nil
}

func (f *fakeReviewRepo) FindByID(ctx context.Context, id string) (model.Review, error) {
	for _, r := range f.reviews {
		if r.ID == id {
			return r, nil
		}
	}
	return model.Review{}, repository.ErrNotFound
}

func (f *fakeReviewRepo) FindByCourseID(ctx context.Context, courseID int, limit int, before string) ([]model.Review, bool, error) {
	var out []model.Review
	for _, r := range f.reviews {
		if r.CourseID == courseID {
			out = append(out, r)
		}
	}
	return out, false, nil
}

func (f *fakeReviewRepo) Update(ctx context.Context, id string, userID int, rating int, comment string, tags []string) (model.Review, error) {
	for i, r := range f.reviews {
		if r.ID == id {
			if r.UserID != userID {
				return model.Review{}, repository.ErrNotFound
			}
			f.reviews[i].Rating = rating
			f.reviews[i].Comment = comment
			f.reviews[i].Tags = tags
			return f.reviews[i], nil
		}
	}
	return model.Review{}, repository.ErrNotFound
}

func (f *fakeReviewRepo) Delete(ctx context.Context, id string, userID int) error {
	for i, r := range f.reviews {
		if r.ID == id {
			if r.UserID != userID {
				return repository.ErrNotFound
			}
			f.reviews = slices.Delete(f.reviews, i, i+1)
			return nil
		}
	}
	return repository.ErrNotFound
}

func (f *fakeReviewRepo) AddReply(ctx context.Context, id string, reply model.Reply) (model.Review, error) {
	for i, r := range f.reviews {
		if r.ID == id {
			f.reviews[i].Replies = append(f.reviews[i].Replies, reply)
			return f.reviews[i], nil
		}
	}
	return model.Review{}, repository.ErrNotFound
}

func (f *fakeReviewRepo) IncrementHelpful(ctx context.Context, id string) error {
	for i, r := range f.reviews {
		if r.ID == id {
			f.reviews[i].HelpfulCount++
			return nil
		}
	}
	return repository.ErrNotFound
}

func (f *fakeReviewRepo) SummaryByCourseID(ctx context.Context, courseID int) (model.ReviewSummary, error) {
	var sum model.ReviewSummary
	sum.CourseID = courseID
	for _, r := range f.reviews {
		if r.CourseID == courseID {
			sum.TotalReviews++
		}
	}
	return sum, nil
}

type fakeCourseRepo struct {
	courses map[int]model.Course
}

func newFakeCourseRepo() *fakeCourseRepo {
	return &fakeCourseRepo{courses: make(map[int]model.Course)}
}

func (f *fakeCourseRepo) FindByID(ctx context.Context, id int) (model.Course, error) {
	c, ok := f.courses[id]
	if !ok {
		return model.Course{}, repository.ErrNotFound
	}
	return c, nil
}

func (f *fakeCourseRepo) FindAll(ctx context.Context) ([]model.Course, error) {
	var list []model.Course
	for _, c := range f.courses {
		list = append(list, c)
	}
	return list, nil
}

func (f *fakeCourseRepo) FindByUser(ctx context.Context, userID int) ([]model.Course, error) {
	return nil, nil
}

func (f *fakeCourseRepo) IncrementEnrolled(ctx context.Context, id int) (model.Course, error) {
	return model.Course{}, nil
}

func (f *fakeCourseRepo) DecrementEnrolled(ctx context.Context, id int) (model.Course, error) {
	return model.Course{}, nil
}

func (f *fakeCourseRepo) InsertEnrollment(ctx context.Context, courseID, userID int) error {
	return nil
}

func (f *fakeCourseRepo) DeleteEnrollment(ctx context.Context, courseID, userID int) error {
	return nil
}

func (f *fakeCourseRepo) UpdateQuota(ctx context.Context, id int, quota int, version int) (model.Course, error) {
	return model.Course{}, nil
}

func (f *fakeCourseRepo) WithTx(tx repository.DBTX) repository.CourseRepository {
	return f
}

type fakeNotificationRepo struct {
	notifications []model.Notification
}

func newFakeNotificationRepo() *fakeNotificationRepo {
	return &fakeNotificationRepo{}
}

func (f *fakeNotificationRepo) Create(ctx context.Context, n model.Notification) (model.Notification, error) {
	n.ID = int64(len(f.notifications) + 1)
	f.notifications = append(f.notifications, n)
	return n, nil
}

func (f *fakeNotificationRepo) FindByUser(ctx context.Context, userID int, limit int) ([]model.Notification, error) {
	var out []model.Notification
	for _, n := range f.notifications {
		if n.UserID == userID {
			out = append(out, n)
		}
	}
	return out, nil
}

func (f *fakeNotificationRepo) Count(ctx context.Context) (int64, error) {
	return int64(len(f.notifications)), nil
}

type fakeUserRepo struct {
	users map[int]model.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: make(map[int]model.User)}
}

func (f *fakeUserRepo) FindByID(ctx context.Context, id int) (model.User, error) {
	u, ok := f.users[id]
	if !ok {
		return model.User{}, repository.ErrNotFound
	}
	return u, nil
}

func (f *fakeUserRepo) FindByUsername(ctx context.Context, username string) (model.User, error) {
	return model.User{}, nil
}

func (f *fakeUserRepo) Create(ctx context.Context, u model.User) (model.User, error) {
	return u, nil
}