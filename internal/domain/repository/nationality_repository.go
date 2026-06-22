package repository

import "github.com/Juancesar123/testgolang/internal/domain/entity"

type NationalityRepository interface {
	FindAll() ([]entity.Nationality, error)
	FindByID(id int) (*entity.Nationality, error)
}
