package usecase

import (
	"github.com/Juancesar123/testgolang/internal/domain/entity"
	"github.com/Juancesar123/testgolang/internal/domain/repository"
)

type NationalityUseCase struct {
	repo repository.NationalityRepository
}

func NewNationalityUseCase(repo repository.NationalityRepository) *NationalityUseCase {
	return &NationalityUseCase{repo: repo}
}

func (uc *NationalityUseCase) GetAll() ([]entity.Nationality, error) {
	return uc.repo.FindAll()
}
