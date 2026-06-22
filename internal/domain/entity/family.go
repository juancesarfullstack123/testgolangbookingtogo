package entity

type FamilyList struct {
	ID         int    `json:"fl_id"`
	CustomerID int    `json:"cst_id"`
	Relation   string `json:"fl_relation"`
	Name       string `json:"fl_name"`
	DOB        string `json:"fl_dob"`
}
