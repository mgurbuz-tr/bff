package service

import (
	"github.com/mgurbuz-tr/bff/internal/repository"
)

type MobileCourse struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type MobileUserCourse struct {
	UserName string         `json:"userName"`
	Courses  []MobileCourse `json:"courses"`
}

type GetAllMobileService struct {
	UserRepo   repository.UserRepository
	CourseRepo repository.CourseRepository
	UxcRepo    repository.UserXCourseRepository
}

func NewGetAllMobileService(userRepo repository.UserRepository, courseRepo repository.CourseRepository, uxcRepo repository.UserXCourseRepository) *GetAllMobileService {
	return &GetAllMobileService{
		UserRepo:   userRepo,
		CourseRepo: courseRepo,
		UxcRepo:    uxcRepo,
	}
}

func (s *GetAllMobileService) Fetch() ([]MobileUserCourse, error) {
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

	courseMap := make(map[string]string)
	for _, c := range courses {
		courseMap[c.Id] = c.Title
	}

	userCoursesMap := make(map[string][]MobileCourse)
	for _, rel := range relations {
		title := courseMap[rel.CourseId]
		userCoursesMap[rel.UserId] = append(userCoursesMap[rel.UserId], MobileCourse{
			ID:    rel.CourseId,
			Title: title,
		})
	}

	var result []MobileUserCourse
	for userID, courses := range userCoursesMap {
		result = append(result, MobileUserCourse{
			UserName: userMap[userID],
			Courses:  courses,
		})
	}

	return result, nil
}
