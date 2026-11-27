package controllers

import (
	"net/http"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
	"api_mid_financeup/services"
)

// GET /v1/admin/permisos  (catalogo de permisos agrupado por modulo)
func (c *AuthController) GetPermisosAdmin() {

	resultado, err := services.PermisosAdmin()
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// GET /v1/admin/roles  (roles activos con sus permisos y cuantos usuarios tienen)
func (c *AuthController) GetRolesAdmin() {

	resultado, err := services.RolesAdmin()
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// POST /v1/admin/roles  body: {"nombre", "descripcion"}
func (c *AuthController) PostRolAdmin() {

	var datos models.DatosRol
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.CrearRol(helpers.IdUsuarioDeLaSesion(&c.Controller), datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusCreated, resultado)
}

// PUT /v1/admin/roles/:id  body: {"nombre", "descripcion"}
func (c *AuthController) PutRolAdmin() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	var datos models.DatosRol
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.EditarRol(helpers.IdUsuarioDeLaSesion(&c.Controller), id, datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// PUT /v1/admin/roles/:id/permisos  body: {"permisos": ["usuarios.ver", ...]}
func (c *AuthController) PutPermisosRolAdmin() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	var datos models.DatosPermisosRol
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.GuardarPermisosRol(helpers.IdUsuarioDeLaSesion(&c.Controller), id, datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// DELETE /v1/admin/roles/:id  (no borra: lo deja inactivo)
func (c *AuthController) DeleteRolAdmin() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.EliminarRol(helpers.IdUsuarioDeLaSesion(&c.Controller), id)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}
