package handlers

import (
	"goProject/services"
	"net/http"
	"github.com/gin-gonic/gin"
)

type LibroHandler struct {
	Service *services.LibroService
}

func (h *LibroHandler) GetLibros(c *gin.Context) {
	libros, err := h.Service.ListarLibros()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, libros)
}