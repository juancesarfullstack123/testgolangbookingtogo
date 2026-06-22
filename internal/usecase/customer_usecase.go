package usecase

import (
	"github.com/Juancesar123/testgolang/internal/domain/entity"
	"github.com/Juancesar123/testgolang/internal/domain/repository"
)

type CustomerUseCase struct {
	customerRepo    repository.CustomerRepository
	familyRepo      repository.FamilyRepository
	nationalityRepo repository.NationalityRepository
}

func NewCustomerUseCase(
	cr repository.CustomerRepository,
	fr repository.FamilyRepository,
	nr repository.NationalityRepository,
) *CustomerUseCase {
	return &CustomerUseCase{customerRepo: cr, familyRepo: fr, nationalityRepo: nr}
}

func (uc *CustomerUseCase) GetAll() ([]entity.Customer, error) {
	customers, err := uc.customerRepo.FindAll()
	if err != nil {
		return nil, err
	}
	for i, c := range customers {
		nat, _ := uc.nationalityRepo.FindByID(c.NationalityID)
		customers[i].Nationality = nat

		families, _ := uc.familyRepo.FindByCustomerID(c.ID)
		if families == nil {
			families = []entity.FamilyList{}
		}
		customers[i].Family = families
	}
	return customers, nil
}

func (uc *CustomerUseCase) GetByID(id int) (*entity.Customer, error) {
	customer, err := uc.customerRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	nat, _ := uc.nationalityRepo.FindByID(customer.NationalityID)
	customer.Nationality = nat

	families, _ := uc.familyRepo.FindByCustomerID(customer.ID)
	if families == nil {
		families = []entity.FamilyList{}
	}
	customer.Family = families
	return customer, nil
}

func (uc *CustomerUseCase) Create(customer *entity.Customer) error {
	if err := uc.customerRepo.Create(customer); err != nil {
		return err
	}
	if len(customer.Family) > 0 {
		for i := range customer.Family {
			customer.Family[i].CustomerID = customer.ID
		}
		return uc.familyRepo.CreateBatch(customer.Family)
	}
	return nil
}

func (uc *CustomerUseCase) Update(customer *entity.Customer) error {
	if err := uc.customerRepo.Update(customer); err != nil {
		return err
	}
	if err := uc.familyRepo.DeleteByCustomerID(customer.ID); err != nil {
		return err
	}
	if len(customer.Family) > 0 {
		for i := range customer.Family {
			customer.Family[i].CustomerID = customer.ID
		}
		return uc.familyRepo.CreateBatch(customer.Family)
	}
	return nil
}

func (uc *CustomerUseCase) Delete(id int) error {
	return uc.customerRepo.Delete(id)
}
