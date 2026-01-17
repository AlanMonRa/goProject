package models

type Libro struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Titulo      string `json:"titulo"`
	Autor       string `json:"autor"`
	Status      string `json:"status"`
	Description string `json:"description"`
}
