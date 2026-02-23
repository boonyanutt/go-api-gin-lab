package services

import (
	"errors"

	"example.com/student-api/models"
	"example.com/student-api/repositories"
)

type StudentService struct {
	Repo *repositories.StudentRepository
}

func (s *StudentService) GetStudents() ([]models.Student, error) {
	return s.Repo.GetAll()
}

func (s *StudentService) GetStudentByID(id string) (*models.Student, error) {
	return s.Repo.GetByID(id)
}

func (s *StudentService) CreateStudent(student models.Student) error {
	return s.Repo.Create(student)
}
func (s *StudentService) UpdateStudent(id string, student models.Student) (*models.Student, error) {

	if student.Name == "" {
		return nil, errors.New("name must not be empty")
	}

	if student.GPA < 0.0 || student.GPA > 4.0 {
		return nil, errors.New("gpa must be between 0.00 and 4.00")
	}

	updated, err := s.Repo.Update(id, student)
	if err != nil {
		return nil, errors.New("internal server error")
	}

	if !updated {
		return nil, errors.New("student not found")
	}

	return s.Repo.GetByID(id)
}
func (s *StudentService) DeleteStudent(id string) error {

	deleted, err := s.Repo.Delete(id)
	if err != nil {
		return errors.New("internal server error")
	}

	if !deleted {
		return errors.New("student not found")
	}

	return nil
}
