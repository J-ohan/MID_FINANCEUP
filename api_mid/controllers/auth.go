package controllers

import (
	"net/http"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
	"api_mid_financeup/services"

	beego "github.com/beego/beego/v2/server/web"
)

// AuthController atiende las rutas de usuarios.
// Cada funcion hace 3 cosas:
//  1. leer lo que llega (id o JSON)
//  2. llamar al service que hace el trabajo
//  3. responder (el resultado o el error)
type AuthController struct {
	beego.Controller
}

// GET /v1/perfil/:id
func (c *AuthController) GetPerfil() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	perfil, err := services.ObtenerPerfil(id)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, perfil)
}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// PUT /v1/perfil/:id
func (c *AuthController) PutPerfil() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	var datos models.DatosPerfil
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	perfil, err := services.ActualizarPerfil(id, datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, perfil)
}

// PUT /v1/perfil/:id/politica  (aceptar la politica de datos vigente)
func (c *AuthController) PutAceptarPolitica() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	var datos models.DatosPolitica
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	perfil, err := services.AceptarPolitica(id, datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, perfil)
}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// POST /v1/registro
func (c *AuthController) PostRegistro() {

	var datos models.DatosRegistro
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.Registrar(datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

<<<<<<< HEAD
<<<<<<< HEAD
=======
	// Con codigos por correo: token temporal para confirmar la cuenta (como el paso 2 del login)
	if err := agregarTokenVerificacion(resultado); err != nil {
=======
	// Con codigos por correo: el id del registro pendiente se cambia por un token
	// temporal firmado, para que la pagina no pueda inventar otro id
	if idPendiente, ok := resultado["id_registro_pendiente"].(int); ok {
		token, err := helpers.CrearTokenRegistro(idPendiente)
		if err != nil {
			helpers.ResponderError(&c.Controller, err)
			return
		}
		resultado["token_verificacion"] = token
		delete(resultado, "id_registro_pendiente")
	}

	helpers.Responder(&c.Controller, http.StatusCreated, resultado)
}

<<<<<<< HEAD
=======
// GET /v1/politica/vigente  (publica)
// Responde la version de la politica de datos que rige hoy:
// {"version": "1.0", "fecha_vigencia": "2026-11-27", "resumen": "..."}
func (c *AuthController) GetPoliticaVigente() {

	// 1. No hay nada que leer de la peticion
	// 2. El service la busca en la tabla auth.version_politica
	resultado := services.DatosPoliticaVigente()

	// 3. Responder
	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

>>>>>>> f9ac36d0e99fa81e060ccdf1bef5c72dd704ce02
// POST /v1/registro/verificar  (codigo del registro; body: {"token_verificacion", "codigo"})
// Con el codigo correcto se crea la cuenta y se entrega la sesion.
func (c *AuthController) PostVerificarRegistro() {

	var datos models.DatosCodigoRegistro
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// El registro pendiente sale del token, no de lo que mande la pagina
	idPendiente, err := helpers.LeerTokenRegistro(datos.TokenVerificacion)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	datos.IdRegistroPendiente = idPendiente

	resultado, err := services.VerificarRegistro(datos)
	if err != nil {
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		helpers.ResponderError(&c.Controller, err)
		return
	}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	helpers.Responder(&c.Controller, http.StatusCreated, resultado)
}

// POST /v1/registro/reenviar  (boton "Reenviar codigo" del registro; body: {"token_verificacion"})
func (c *AuthController) PostReenviarRegistro() {

	var datos models.DatosCodigoRegistro
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	idPendiente, err := helpers.LeerTokenRegistro(datos.TokenVerificacion)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	datos.IdRegistroPendiente = idPendiente

	resultado, err := services.ReenviarCodigoRegistro(datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// POST /v1/login  (paso 1: correo y clave)
func (c *AuthController) PostLogin() {

	var datos models.DatosLogin
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// Para la auditoria
	datos.Ip = c.Ctx.Input.IP()
	datos.Navegador = c.Ctx.Input.UserAgent()

	resultado, err := services.IniciarSesion(datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// Token temporal para el paso 2 (verificar o reenviar el codigo)
<<<<<<< HEAD
<<<<<<< HEAD
	if idUsuario, ok := resultado["id_usuario"].(int); ok && resultado["requiere_codigo"] == true {
		token, err := helpers.CrearTokenVerificacion(idUsuario)
		if err != nil {
			helpers.ResponderError(&c.Controller, err)
			return
		}
		resultado["token_verificacion"] = token
=======
	if err := agregarTokenVerificacion(resultado); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
	if err := agregarTokenVerificacion(resultado); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// agregarTokenVerificacion: si la respuesta pide codigo, agrega el token temporal
// con el que la pagina verifica o reenvia ese codigo.
func agregarTokenVerificacion(resultado map[string]interface{}) error {

	idUsuario, ok := resultado["id_usuario"].(int)
	if !ok || resultado["requiere_codigo"] != true {
		return nil
	}

	token, err := helpers.CrearTokenVerificacion(idUsuario)
	if err != nil {
		return err
	}

	resultado["token_verificacion"] = token
	return nil
}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// POST /v1/login/verificar  (paso 2: codigo de 6 numeros)
func (c *AuthController) PostVerificarCodigo() {

	var datos models.DatosCodigo
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// El usuario sale del token del paso 1, no de lo que mande la pagina
	idUsuario, err := helpers.LeerTokenVerificacion(datos.TokenVerificacion)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	datos.IdUsuario = idUsuario

	resultado, err := services.VerificarCodigo(datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// POST /v1/login/reenviar  (boton "Reenviar codigo"; body: {"token_verificacion": "..."})
func (c *AuthController) PostReenviarCodigo() {

	var datos models.DatosReenviar
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// El usuario sale del token del paso 1, no de lo que mande la pagina
	idUsuario, err := helpers.LeerTokenVerificacion(datos.TokenVerificacion)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	datos.IdUsuario = idUsuario

	resultado, err := services.ReenviarCodigo(datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// POST /v1/logout  (cierra la sesion del token que llega en Authorization)
func (c *AuthController) PostLogout() {

	// El filtro ya reviso el token; aqui solo se toman sus datos
	token, ok := helpers.TokenDeLaSesion(&c.Controller)
	if !ok {
		helpers.ResponderError(&c.Controller, helpers.NuevoError(http.StatusUnauthorized, "No hay una sesion activa"))
		return
	}

	resultado := services.CerrarSesion(token, c.Ctx.Input.IP(), c.Ctx.Input.UserAgent())

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// POST /v1/logout/todas  (con token: cierra la sesion en todos los navegadores)
func (c *AuthController) PostLogoutTodas() {

	token, ok := helpers.TokenDeLaSesion(&c.Controller)
	if !ok {
		helpers.ResponderError(&c.Controller, helpers.NuevoError(http.StatusUnauthorized, "No hay una sesion activa"))
		return
	}

	resultado := services.CerrarTodasLasSesiones(token, c.Ctx.Input.IP(), c.Ctx.Input.UserAgent())

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// POST /v1/login/social  (body: {"proveedor": "google", "id_token": "..."})
func (c *AuthController) PostLoginSocial() {

	var datos models.DatosLoginSocial
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// Para la auditoria
	datos.Ip = c.Ctx.Input.IP()
	datos.Navegador = c.Ctx.Input.UserAgent()

	resultado, err := services.IniciarSesionSocial(datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// POST /v1/recuperar-contrasena  (pide el codigo)
func (c *AuthController) PostRecuperarContrasena() {

	var datos models.DatosContrasena
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.PedirCodigoRecuperacion(datos.Email)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// PUT /v1/recuperar-contrasena  (codigo + clave nueva)
func (c *AuthController) PutRestablecerContrasena() {

	var datos models.DatosContrasena
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// Para la auditoria
	datos.Ip = c.Ctx.Input.IP()
	datos.Navegador = c.Ctx.Input.UserAgent()

	resultado, err := services.RestablecerContrasena(datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// PUT /v1/perfil/:id/contrasena
func (c *AuthController) PutCambiarContrasena() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	var datos models.DatosContrasena
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// Para la auditoria
	datos.Ip = c.Ctx.Input.IP()
	datos.Navegador = c.Ctx.Input.UserAgent()

	resultado, err := services.CambiarContrasena(id, datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}
