package mysql

import (
	"database/sql"

	"github.com/Juancesar123/testgolang/internal/domain/entity"
	domainRepo "github.com/Juancesar123/testgolang/internal/domain/repository"
)

type familyRepository struct {
	db *sql.DB
}

func NewFamilyRepository(db *sql.DB) domainRepo.FamilyRepository {
	return &familyRepository{db: db}
}

func (r *familyRepository) FindByCustomerID(customerID int) ([]entity.FamilyList, error) {
	rows, err := r.db.Query(
		`SELECT fl_id, cst_id, fl_relation, fl_name, fl_dob
		 FROM family_list WHERE cst_id=$1`, customerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var families []entity.FamilyList
	for rows.Next() {
		var f entity.FamilyList
		if err := rows.Scan(&f.ID, &f.CustomerID, &f.Relation, &f.Name, &f.DOB); err != nil {
			return nil, err
		}
		families = append(families, f)
	}
	if families == nil {
		families = []entity.FamilyList{}
	}
	return families, nil
}

func (r *familyRepository) CreateBatch(families []entity.FamilyList) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(
		`INSERT INTO family_list (cst_id, fl_relation, fl_name, fl_dob) VALUES ($1, $2, $3, $4)`,
	)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, f := range families {
		if _, err := stmt.Exec(f.CustomerID, f.Relation, f.Name, f.DOB); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (r *familyRepository) DeleteByCustomerID(customerID int) error {
	_, err := r.db.Exec(`DELETE FROM family_list WHERE cst_id=$1`, customerID)
	return err
}
