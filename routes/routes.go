package routes

import (
	"goProject/handlers"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, h *handlers.LibroHandler) {
	r.GET("/libros", h.GetLibros)
	/* r.POST("/libros", crearLibro)       	// Create
	r.GET("/libros", obtenerLibros)   		// Read All
	r.GET("/libros/:id", obtenerLibro)  	// Read One
	r.PUT("/libros/:id", actualizarLibro) 	// Update
	r.DELETE("/libros/:id", borrarLibro) */   	// Delete
}