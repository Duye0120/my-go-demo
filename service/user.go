package service

import (
	"my-go-demo/model"
	"my-go-demo/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetById(id uint) (*model.User, error) {
	return s.repo.GetById(id)
}

func (s *UserService) CreateUser(name string, age int) (*model.User, error) {
	user := &model.User{
		Name: name,
		Age:  age,
	}
	err := s.repo.Create(user)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) UpdateUser(id uint, name string, age int) error {
	user, err := s.repo.GetById(id)
	if err != nil {
		return err
	}

	// 允许部分更新
	if name != "" {
		user.Name = name
	}
	if age >= 0 {
		user.Age = age
	}

	return s.repo.Update(user)
}

func (s *UserService) DeleteUser(id uint) error {
	return s.repo.Delete(id)
}

func (s *UserService) ListUsers(pageNum, pageSize int) ([]model.User, int64, error) {
	return s.repo.ListPage(pageNum, pageSize)
}
