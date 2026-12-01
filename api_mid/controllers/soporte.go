package controllers

import (
	"net/http"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
	"api_mid_financeup/services"

	beego "github.com/beego/beego/v2/server/web"
)

type SoporteController struct {
	beego.Controller
}

<<<<<<< HEAD
=======
// GET /v1/preguntas-frecuentes (publica)
func (c *SoporteController) GetPreguntasFrecuentes() {

	resultado, err := services.PreguntasFrecuentes()
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
func (c *SoporteController) PostPqr() {

	var datos models.DatosPqr
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.RadicarPqr(datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusCreated, resultado)
}

func (c *SoporteController) GetPqrUsuario() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.PqrUsuario(id)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

func (c *SoporteController) GetPqr() {

	resultado, err := services.VerPqr(c.Ctx.Input.Param(":radicado"), helpers.DuenoQuePide(&c.Controller))
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

<<<<<<< HEAD
=======
// PostRespuestaPqr: el dueño de la PQR escribe un mensaje en su caso.
// No puede cambiar el estado ni el progreso (lo revisa services.ResponderPqr).
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
func (c *SoporteController) PostRespuestaPqr() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	var datos models.DatosRespuestaPqr
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.ResponderPqr(id, datos, helpers.DuenoQuePide(&c.Controller))
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusCreated, resultado)
}

<<<<<<< HEAD
=======
// PostRespuestaPqrAdmin permite que solo un administrador responda una PQR.
// El filtro de autenticacion protege las rutas bajo /v1/admin/.
func (c *SoporteController) PostRespuestaPqrAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	var datos models.DatosRespuestaPqr
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.ResponderPqr(id, datos, 0)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusCreated, resultado)
}

>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
func (c *SoporteController) GetPqrAdmin() {

	resultado, err := services.PqrAdmin()
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}
<<<<<<< HEAD
=======

// DELETE /v1/admin/pqr/:id  (no borra: la deja inactiva)
func (c *SoporteController) DeletePqrAdmin() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.EliminarPqr(id)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// GET /v1/admin/actividad  (registro_actividad + auditoria_login, lo mas reciente primero)
func (c *SoporteController) GetActividadAdmin() {

	resultado, err := services.ActividadAdmin()
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
