package config

import (
	"fmt"
	"goProject/models"

	"github.com/glebarez/sqlite" // Driver que no necesita CGO (mejor para evitar errores en Windows)
	"gorm.io/gorm"
)

// DB es la instancia global de la base de datos (Como el Facade DB en Laravel)
var DB *gorm.DB

func Connect() {
	var err error
	// Intentamos abrir la conexión al archivo test.db
	// Si el archivo no existe, SQLite lo creará automáticamente
	DB, err = gorm.Open(sqlite.Open("test.db"), &gorm.Config{})

	if err != nil {
		fmt.Println("Falló la conexión a la base de datos:", err)
		panic(err)
	}
	DB.AutoMigrate(&models.Libro{})

	fmt.Println("Conexión a la base de datos establecida correctamente")
}
