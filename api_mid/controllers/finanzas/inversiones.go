// GUÍA: CONTROLLER de inversiones: GET/POST/PUT/DELETE /v1/inversiones.

package finanzas

import (
	"net/http"

	"api_mid_financeup/helpers"
<<<<<<< HEAD
<<<<<<< HEAD
=======
	"api_mid_financeup/models"
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
	"api_mid_financeup/models"
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	servicio "api_mid_financeup/services/finanzas"
)

// GetInversiones atiende GET /v1/inversiones/usuario/:id (pantalla Inversiones).
<<<<<<< HEAD
<<<<<<< HEAD
//
// Crear, editar o borrar una inversion no pasa por el MID:
// la pagina lo hace directo en crud_finanzas (puerto 8082).
=======
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
func (c *FinanzasController) GetInversiones() {

	// 1. Leer el id del usuario
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. Pedir las inversiones con su balance y grafica al service
	resultado, err := servicio.InversionesUsuario(id)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 3. Responder
	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

// PostInversion atiende POST /v1/inversiones.
// Body de ejemplo: {"nombre": "CDT Banco Andino", "monto": 2000000, "rendimiento": 0, "riesgo": "Bajo", "duracion": "1 año"}
// El dueno es el usuario del token, no uno que llegue en el body.
func (c *FinanzasController) PostInversion() {

	// 1. Leer los datos (del body)
	var datos models.DatosInversion
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. El service revisa y guarda
	resultado, err := servicio.CrearInversion(helpers.IdUsuarioDeLaSesion(&c.Controller), datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 3. Responder
	helpers.Responder(&c.Controller, http.StatusCreated, resultado)
}

// PutInversion atiende PUT /v1/inversiones/:id.
// Body de ejemplo: el mismo de PostInversion
// Si el registro es de otro usuario, responde 404 (el admin puede con todos).
func (c *FinanzasController) PutInversion() {

	// 1. Leer el id (de la URL)
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. Leer los datos (del body)
	var datos models.DatosInversion
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 3. El service revisa y guarda
	resultado, err := servicio.EditarInversion(id, helpers.DuenoQuePide(&c.Controller), datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 4. Responder
	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// DeleteInversion atiende DELETE /v1/inversiones/:id (la deja con Activo = false).
// Si el registro es de otro usuario, responde 404 (el admin puede con todos).
func (c *FinanzasController) DeleteInversion() {

	// 1. Leer el id (de la URL)
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. El service lo deja como borrado
	resultado, err := servicio.BorrarInversion(id, helpers.DuenoQuePide(&c.Controller))
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 3. Responder
	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
