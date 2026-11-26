package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ShivpujanKr-NITJsr/internal/model"
	"github.com/ShivpujanKr-NITJsr/internal/repository"
)

var ErrInvalidCat = errors.New("invalid cat")

type CatService interface {
	GetCats() ([]model.Cat, error)
	GetCat(id int) (*model.Cat, error)
	CreateCat(cat *model.Cat) error
	UpdateCat(id int, cat *model.Cat) error
	DeleteCat(id int) error
}

type catService struct {
	repository repository.CatRepository
}

func NewCatService(repo repository.CatRepository) CatService {
	return &catService{repository: repo}
}

func (s *catService) GetCats() ([]model.Cat, error) {
	return s.repository.GetCats()
}

func (s *catService) GetCat(id int) (*model.Cat, error) {
	if id < 1 {
		return nil, errors.New("invalid cat id")
	}
	return s.repository.GetCat(id)
}

func (s *catService) CreateCat(cat *model.Cat) error {
	if err := validateCat(cat); err != nil {
		return err
	}
	return s.repository.CreateCat(cat)
}

func (s *catService) UpdateCat(id int, cat *model.Cat) error {
	if id < 1 {
		return errors.New("invalid cat id")
	}
	if err := validateCat(cat); err != nil {
		return err
	}
	return s.repository.UpdateCat(id, cat)
}

func (s *catService) DeleteCat(id int) error {
	if id < 1 {
		return errors.New("invalid cat id")
	}
	return s.repository.DeleteCat(id)
}

func validateCat(cat *model.Cat) error {
	if cat == nil {
		return fmt.Errorf("%w: cat cannot be nil", ErrInvalidCat)
	}
	if strings.TrimSpace(cat.Name) == "" {
		return fmt.Errorf("%w: cat name is required", ErrInvalidCat)
	}
	if cat.Price < 0 {
		return fmt.Errorf("%w: cat price cannot be negative", ErrInvalidCat)
	}
	return nil
}
