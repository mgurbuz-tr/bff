package repository

import (
	"context"
	"time"

	pb "github.com/mgurbuz-tr/bff/internal/pb"
)

type UserRepository interface {
	GetAll() ([]*pb.User, error)
}

type userRepository struct {
	client pb.UserServiceClient
}

func NewUserRepository(client pb.UserServiceClient) UserRepository {
	return &userRepository{client}
}

func (r *userRepository) GetAll() ([]*pb.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	res, err := r.client.GetUsers(ctx, &pb.Empty{})
	if err != nil {
		return nil, err
	}

	return res.Users, nil
}
