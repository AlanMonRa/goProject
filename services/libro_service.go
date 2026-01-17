package services

import (
	"goProject/models"
	"goProject/repositories"
)

type LibroService struct {
	Repo *repositories.LibroRepository
}

func (s *LibroService) ListarLibros() ([]models.Libro, error) {
	// Aquí podrías añadir lógica: ej. filtrar libros prohibidos
	return s.Repo.GetTodos()
}