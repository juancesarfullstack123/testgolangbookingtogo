package repository

import "github.com/Juancesar123/testgolang/internal/domain/entity"

type CustomerRepository interface {
	FindAll() ([]entity.Customer, error)
	FindByID(id int) (*entity.Customer, error)
	Create(customer *entity.Customer) error
	Update(customer *entity.Customer) error
	Delete(id int) error
}
