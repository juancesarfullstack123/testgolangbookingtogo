package entity

type Customer struct {
	ID            int          `json:"cst_id"`
	NationalityID int          `json:"nationality_id"`
	Name          string       `json:"cst_name"`
	DOB           string       `json:"cst_dob"`
	PhoneNum      string       `json:"cst_phoneNum"`
	Email         string       `json:"cst_email"`
	Nationality   *Nationality `json:"nationality,omitempty"`
	Family        []FamilyList `json:"family"`
}
