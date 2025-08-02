package service

import (
	"github.com/mgurbuz-tr/bff/internal/pb"
	"github.com/mgurbuz-tr/bff/internal/repository"
)

type EnrichedData struct {
	UserName    string `json:"userName"`
	CourseTitle string `json:"courseTitle"`
	Description string `json:"description"`
}

type GetAllService struct {
	UserRepo   repository.UserRepository
	CourseRepo repository.CourseRepository
	UxcRepo    repository.UserXCourseRepository
}

func NewGetAllService(userRepo repository.UserRepository, courseRepo repository.CourseRepository, uxcRepo repository.UserXCourseRepository) *GetAllService {
	return &GetAllService{
		UserRepo:   userRepo,
		CourseRepo: courseRepo,
		UxcRepo:    uxcRepo,
	}
}

func (s *GetAllService) Fetch() ([]EnrichedData, error) {
	users, err := s.UserRepo.GetAll()
	if err != nil {
		return nil, err
	}
	courses, err := s.CourseRepo.GetAll()
	if err != nil {
		return nil, err
	}
	relations, err := s.UxcRepo.GetAll()
	if err != nil {
		return nil, err
	}

	userMap := make(map[string]string)
	for _, u := range users {
		userMap[u.Id] = u.Name
	}

	courseMap := make(map[string]*pb.Course)
	for _, c := range courses {
		courseMap[c.Id] = c
	}

	var result []EnrichedData
	for _, rel := range relations {
		course := courseMap[rel.CourseId]
		userName := userMap[rel.UserId]

		result = append(result, EnrichedData{
			UserName:    userName,
			CourseTitle: course.Title,
			Description: course.Description,
		})
	}

	return result, nil
}
