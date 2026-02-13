package controllers

import (
	"Examen/app/models"
	"Examen/app/routes"

	"github.com/revel/revel"
)

type Lexer2 struct {
	*revel.Controller
}

// Index muestra el formulario del analizador de antónimos
func (c Lexer2) Index() revel.Result {
	return c.Render()
}

// Analizar procesa el texto y busca palabras con antónimos
func (c Lexer2) Analizar(texto string) revel.Result {
	// Validar que hay texto
	if texto == "" {
		c.Flash.Error("Por favor ingresa un texto para analizar")
		return c.Redirect(routes.Lexer2.Index())
	}

	// Crear analizador
	analizador := models.NuevoAnalizadorAntonimos(texto)

	// Realizar análisis
	palabras := analizador.Analizar()
	estadisticas := analizador.ObtenerEstadisticas()

	// Separar verbos y adjetivos
	verbos := []models.PalabraConAntonimo{}
	adjetivos := []models.PalabraConAntonimo{}

	for _, palabra := range palabras {
		if palabra.EsVerbo {
			verbos = append(verbos, palabra)
		} else {
			adjetivos = append(adjetivos, palabra)
		}
	}

	return c.Render(texto, palabras, verbos, adjetivos, estadisticas)
}
