package repository

import (
	"context"
	"time"

	pb "github.com/mgurbuz-tr/bff/internal/pb"
)

type UserXCourseRepository interface {
	GetAll() ([]*pb.UserXCourse, error)
}

type userXCourseRepository struct {
	client pb.UserXCourseServiceClient
}

func NewUserXCourseRepository(client pb.UserXCourseServiceClient) UserXCourseRepository {
	return &userXCourseRepository{client}
}

func (r *userXCourseRepository) GetAll() ([]*pb.UserXCourse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := r.client.GetUserXCourses(ctx, &pb.Empty{})
	if err != nil {
		return nil, err
	}

	return res.UserXCourses, nil
}
