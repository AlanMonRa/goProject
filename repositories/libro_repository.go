package repositories

import (
	"goProject/models"
	"gorm.io/gorm"
)

type LibroRepository struct {
	DB *gorm.DB
}

func (r *LibroRepository) GetTodos() ([]models.Libro, error) {
	var libros []models.Libro
	err := r.DB.Find(&libros).Error
	return libros, err
}