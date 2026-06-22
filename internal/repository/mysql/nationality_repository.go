package mysql

import (
	"database/sql"

	"github.com/Juancesar123/testgolang/internal/domain/entity"
	domainRepo "github.com/Juancesar123/testgolang/internal/domain/repository"
)

type nationalityRepository struct {
	db *sql.DB
}

func NewNationalityRepository(db *sql.DB) domainRepo.NationalityRepository {
	return &nationalityRepository{db: db}
}

func (r *nationalityRepository) FindAll() ([]entity.Nationality, error) {
	rows, err := r.db.Query(
		`SELECT nationality_id, nationality_name, nationality_code FROM nationality ORDER BY nationality_name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []entity.Nationality
	for rows.Next() {
		var n entity.Nationality
		if err := rows.Scan(&n.ID, &n.Name, &n.Code); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	if list == nil {
		list = []entity.Nationality{}
	}
	return list, nil
}

func (r *nationalityRepository) FindByID(id int) (*entity.Nationality, error) {
	var n entity.Nationality
	err := r.db.QueryRow(
		`SELECT nationality_id, nationality_name, nationality_code FROM nationality WHERE nationality_id=$1`, id,
	).Scan(&n.ID, &n.Name, &n.Code)
	if err != nil {
		return nil, err
	}
	return &n, nil
}
