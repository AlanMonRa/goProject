package main

import (
	"goProject/config"
	"goProject/handlers"
	"goProject/repositories"
	"goProject/routes"
	"goProject/services"

	"github.com/gin-gonic/gin"
)

func main() {
	config.Connect() // Inicializa config.DB

	// 1. Inicializar capas (Inyección manual)
	repo := &repositories.LibroRepository{DB: config.DB}
	svc := &services.LibroService{Repo: repo}
	hdl := &handlers.LibroHandler{Service: svc}

	// 2. Setup Gin
	r := gin.Default()
	routes.SetupRoutes(r, hdl)

	r.Run(":8080")
}

/* package main

import (
	"fmt"
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// 1. EL MODELO (Igual que una clase Model en Laravel)
type Libro struct {
	ID 		uint	`gorm:"primaryKey" json:"id"`
	Titulo 	string 	`json:"titulo"`
	Autor  	string 	`json:"autor"`
	Status 	string 	`json:"status"`
}

var db *gorm.DB

func main() {
	// 2. CONFIGURACIÓN DE DB (Como el .env y las migraciones)
	var err error
	//db, err = gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	//if err != nil {
	//	panic("Error al conectar a la base de datos")
	//}

	db, err = gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		// Esto te dirá el error real (ej: "CGO_ENABLED=0", "Permission denied", etc.)
		fmt.Println("Error exacto:", err)
		panic("Error al conectar a la base de datos")
	}

	// Esto crea la tabla automáticamente (como php artisan migrate)
	db.AutoMigrate(&Libro{})

	// 3. RUTAS (Como routes/api.php)
	r := gin.Default()

	r.POST("/libros", crearLibro)       	// Create
	r.GET("/libros", obtenerLibros)   		// Read All
	r.GET("/libros/:id", obtenerLibro)  	// Read One
	r.PUT("/libros/:id", actualizarLibro) 	// Update
	r.DELETE("/libros/:id", borrarLibro)   	// Delete

	r.Run(":8080") // Inicia el servidor en el puerto 8080
}

// --- HANDLERS (Equivalente a los métodos del Controlador en Laravel) ---

func crearLibro(c *gin.Context) {
	var nuevoLibro Libro
	// Validamos el JSON de entrada (como $request->validate)
	if err := c.ShouldBindJSON(&nuevoLibro); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db.Create(&nuevoLibro) // Eloquent: Libro::create($request->all())
	c.JSON(http.StatusOK, nuevoLibro)
}

func obtenerLibros(c *gin.Context) {
	var libros []Libro
	db.Find(&libros) // Eloquent: Libro::all()
	c.JSON(http.StatusOK, libros)
}

func obtenerLibro(c *gin.Context) {
	var libro Libro
	id := c.Param("id")
	if err := db.First(&libro, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Libro no encontrado"})
		return
	}
	c.JSON(http.StatusOK, libro)
}

func actualizarLibro(c *gin.Context) {
	var libro Libro
	id := c.Param("id")
	if err := db.First(&libro, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "No existe"})
		return
	}
	c.ShouldBindJSON(&libro)
	db.Save(&libro)
	c.JSON(http.StatusOK, libro)
}

func borrarLibro(c *gin.Context) {
	id := c.Param("id")
	db.Delete(&Libro{}, id)
	c.JSON(http.StatusAccepted, gin.H{"message": "Eliminado correctamente"})
}
*/
