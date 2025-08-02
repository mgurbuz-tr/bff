package repository

import (
	"context"
	"time"

	pb "github.com/mgurbuz-tr/bff/internal/pb"
)

type CourseRepository interface {
	GetAll() ([]*pb.Course, error)
}

type courseRepository struct {
	client pb.CourseServiceClient
}

func NewCourseRepository(client pb.CourseServiceClient) CourseRepository {
	return &courseRepository{client}
}

func (r *courseRepository) GetAll() ([]*pb.Course, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := r.client.GetCourses(ctx, &pb.Empty{})
	if err != nil {
		return nil, err
	}

	return res.Courses, nil
}
