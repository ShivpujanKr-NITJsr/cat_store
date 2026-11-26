package repository

import (
	"errors"

	"github.com/ShivpujanKr-NITJsr/internal/model"
)

var ErrCatNotFound = errors.New("cat not found")

type CatRepository interface {
	GetCats() ([]model.Cat, error)
	GetCat(id int) (*model.Cat, error)
	CreateCat(cat *model.Cat) error
	UpdateCat(id int, cat *model.Cat) error
	DeleteCat(id int) error
}

func IsNotFound(err error) bool {
	return errors.Is(err, ErrCatNotFound)
}
