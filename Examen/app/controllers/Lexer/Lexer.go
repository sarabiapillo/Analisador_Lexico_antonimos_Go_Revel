package controllers

import (
	"Examen/app/models"
	"Examen/app/routes"

	"github.com/revel/revel"
)

type Lexer struct {
	*revel.Controller
}

// Index muestra el formulario del analizador léxico
func (c Lexer) Index() revel.Result {
	return c.Render()
}

// Analizar procesa el código enviado
func (c Lexer) Analizar(codigo string) revel.Result {
	// Validar que hay código
	c.Validation.Required(codigo).Message("Debe ingresar código para analizar")

	if c.Validation.HasErrors() {
		c.Validation.Keep()
		c.FlashParams()
		c.Flash.Error("Por favor ingrese código para analizar")
		return c.Redirect(routes.Lexer.Index())
	}

	// Crear analizador léxico
	analizador := models.NuevoAnalizadorLexico(codigo)

	// Analizar el código
	tokens := analizador.Analizar()

	// Contar tokens por tipo
	contador := models.ContarPorTipo(tokens)

	// Renderizar resultado
	return c.Render(codigo, tokens, contador)
}
