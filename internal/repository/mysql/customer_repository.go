package mysql

import (
	"database/sql"

	"github.com/Juancesar123/testgolang/internal/domain/entity"
	domainRepo "github.com/Juancesar123/testgolang/internal/domain/repository"
)

type customerRepository struct {
	db *sql.DB
}

func NewCustomerRepository(db *sql.DB) domainRepo.CustomerRepository {
	return &customerRepository{db: db}
}

func (r *customerRepository) FindAll() ([]entity.Customer, error) {
	rows, err := r.db.Query(
		`SELECT cst_id, nationality_id, cst_name, cst_dob::text, "cst_phoneNum", cst_email
		 FROM customer ORDER BY cst_id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []entity.Customer
	for rows.Next() {
		var c entity.Customer
		if err := rows.Scan(&c.ID, &c.NationalityID, &c.Name, &c.DOB, &c.PhoneNum, &c.Email); err != nil {
			return nil, err
		}
		customers = append(customers, c)
	}
	if customers == nil {
		customers = []entity.Customer{}
	}
	return customers, nil
}

func (r *customerRepository) FindByID(id int) (*entity.Customer, error) {
	var c entity.Customer
	err := r.db.QueryRow(
		`SELECT cst_id, nationality_id, cst_name, cst_dob::text, "cst_phoneNum", cst_email
		 FROM customer WHERE cst_id = $1`, id,
	).Scan(&c.ID, &c.NationalityID, &c.Name, &c.DOB, &c.PhoneNum, &c.Email)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *customerRepository) Create(customer *entity.Customer) error {
	return r.db.QueryRow(
		`INSERT INTO customer (nationality_id, cst_name, cst_dob, "cst_phoneNum", cst_email)
		 VALUES ($1, $2, $3, $4, $5) RETURNING cst_id`,
		customer.NationalityID, customer.Name, customer.DOB, customer.PhoneNum, customer.Email,
	).Scan(&customer.ID)
}

func (r *customerRepository) Update(customer *entity.Customer) error {
	_, err := r.db.Exec(
		`UPDATE customer SET nationality_id=$1, cst_name=$2, cst_dob=$3, "cst_phoneNum"=$4, cst_email=$5
		 WHERE cst_id=$6`,
		customer.NationalityID, customer.Name, customer.DOB, customer.PhoneNum, customer.Email, customer.ID,
	)
	return err
}

func (r *customerRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM customer WHERE cst_id=$1`, id)
	return err
}
