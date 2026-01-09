package main

import (
	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()

	// Servir archivos estáticos
	e.Static("/static", "static")

	// Ruta principal
	e.GET("/", func(c echo.Context) error {
		return c.File("Templates/index.html")
	})

	e.Logger.Fatal(e.Start(":8080"))
}
