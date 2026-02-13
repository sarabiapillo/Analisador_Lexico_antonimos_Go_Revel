package controllers

import (
	"Examen/app/routes"

	"github.com/revel/revel"
)

type Auth struct {
	*revel.Controller
}

func (c Auth) Login() revel.Result {
	return c.Render()
}

func (c Auth) DoLogin(username, password string, remember bool) revel.Result {
	c.Validation.Required(username).Message("El usuario es requerido")
	c.Validation.Required(password).Message("La contraseña es requerida")

	if c.Validation.HasErrors() {
		c.Validation.Keep()
		c.FlashParams()
		return c.Redirect(routes.Auth.Login())
	}

	// Demo: usuario admin/admin
	if username == "admin" && password == "admin" {
		c.Session["user"] = username
		c.Flash.Success("Inicio de sesión exitoso")
		return c.Redirect(routes.App.Index())
	}

	c.Flash.Error("Usuario o contraseña incorrectos")
	return c.Redirect(routes.Auth.Login())
}
