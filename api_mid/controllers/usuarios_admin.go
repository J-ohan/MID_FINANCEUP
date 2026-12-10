package controllers

import (
	"net/http"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
	"api_mid_financeup/services"
)

// GET /v1/admin/usuarios  (todos los usuarios con su rol)
func (c *AuthController) GetAdminUsuarios() {

	usuarios, err := services.ListarUsuariosAdmin()
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, usuarios)
}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// POST /v1/admin/usuarios  body: {"nombre", "apellido", "email", "contrasena", "cedula", "telefono", "rol"}
// "rol" puede ser "admin", "user" o el nombre de un rol (Asesor, Gerente...).
func (c *AuthController) PostAdminUsuario() {

	var datos models.DatosUsuarioAdmin
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// Con usuarios.crear se crean cuentas normales; otro rol solo lo da el Administrador
	if !helpers.EsAdmin(&c.Controller) && !services.EsRolUsuario(datos.Rol) {
		helpers.ResponderError(&c.Controller, helpers.NuevoError(http.StatusForbidden, "Solo un Administrador puede crear cuentas con otro rol"))
		return
	}

	resultado, err := services.CrearUsuarioAdmin(helpers.IdUsuarioDeLaSesion(&c.Controller), datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusCreated, resultado)
}

// PUT /v1/admin/usuarios/:id  body: {"nombre", "apellido", "cedula", "telefono"}
func (c *AuthController) PutAdminUsuario() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	if err := c.protegerAdministrador(id); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	var datos models.DatosUsuarioAdmin
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.EditarUsuarioAdmin(helpers.IdUsuarioDeLaSesion(&c.Controller), id, datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// PUT /v1/admin/usuarios/:id/rol  body: {"rol": "admin"}
func (c *AuthController) PutRolUsuario() {
	c.cambiarUsuario(services.CambiarRolUsuario)
}

// PUT /v1/admin/usuarios/:id/estado  body: {"estado": "suspendido", "motivo": "..."}
func (c *AuthController) PutEstadoUsuario() {
<<<<<<< HEAD
<<<<<<< HEAD
	c.cambiarUsuario(services.CambiarEstadoUsuario)
}

=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

	id, err := helpers.LeerId(&c.Controller)
	if err == nil {
		err = c.protegerAdministrador(id)
	}
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	c.cambiarUsuario(services.CambiarEstadoUsuario)
}

// protegerAdministrador: quien no es Administrador no toca cuentas de Administrador.
func (c *AuthController) protegerAdministrador(idUsuario int) error {
	if helpers.EsAdmin(&c.Controller) {
		return nil
	}
	return services.ProtegerAdministrador(idUsuario)
}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// cambiarUsuario lee el :id y el body, y llama al service con el id del admin que lo pide.
func (c *AuthController) cambiarUsuario(cambio func(int, int, models.DatosAdminUsuario) (map[string]interface{}, error)) {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	var datos models.DatosAdminUsuario
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := cambio(helpers.IdUsuarioDeLaSesion(&c.Controller), id, datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}
