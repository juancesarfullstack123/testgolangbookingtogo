package repository

import "github.com/Juancesar123/testgolang/internal/domain/entity"

type FamilyRepository interface {
	FindByCustomerID(customerID int) ([]entity.FamilyList, error)
	CreateBatch(families []entity.FamilyList) error
	DeleteByCustomerID(customerID int) error
}
