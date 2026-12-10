// GUÍA: CONTROLLER de metas: GET/POST/PUT/DELETE /v1/metas y el abono.

package finanzas

import (
	"net/http"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
	servicio "api_mid_financeup/services/finanzas"
)

// GetMetas atiende GET /v1/metas/usuario/:id (pantalla Metas).
<<<<<<< HEAD
<<<<<<< HEAD
//
// Crear, editar o borrar una meta no pasa por el MID:
// la pagina lo hace directo en crud_finanzas (puerto 8082).
=======
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
func (c *FinanzasController) GetMetas() {

	// 1. Leer el id del usuario
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. Pedir las metas con su porcentaje al service
	resultado, err := servicio.MetasUsuario(id)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 3. Responder
	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// PutAbonoMeta atiende PUT /v1/metas/:id/abono (boton "Abonar").
// Body de ejemplo: {"valor": 50000}
func (c *FinanzasController) PutAbonoMeta() {

	// 1. Leer el id de la meta (de la URL) y el valor del abono (del body)
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	var datos models.DatosAbono
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. El service suma el abono a la meta
	resultado, err := servicio.AbonarMeta(id, datos.Valor, helpers.DuenoQuePide(&c.Controller))
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 3. Responder como quedo la meta
	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

// PostMeta atiende POST /v1/metas.
// Body de ejemplo: {"nombre": "Viaje", "icono": "plane", "objetivo": 3000000, "actual": 0, "fechaLimite": "2027-06-30"}
// El dueno es el usuario del token, no uno que llegue en el body.
func (c *FinanzasController) PostMeta() {

	// 1. Leer los datos (del body)
	var datos models.DatosMeta
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. El service revisa y guarda
	resultado, err := servicio.CrearMeta(helpers.IdUsuarioDeLaSesion(&c.Controller), datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 3. Responder
	helpers.Responder(&c.Controller, http.StatusCreated, resultado)
}

// PutMeta atiende PUT /v1/metas/:id.
// Body de ejemplo: el mismo de PostMeta
// Si el registro es de otro usuario, responde 404 (el admin puede con todos).
func (c *FinanzasController) PutMeta() {

	// 1. Leer el id (de la URL)
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. Leer los datos (del body)
	var datos models.DatosMeta
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 3. El service revisa y guarda
	resultado, err := servicio.EditarMeta(id, helpers.DuenoQuePide(&c.Controller), datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 4. Responder
	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// DeleteMeta atiende DELETE /v1/metas/:id (la deja con Activo = false).
// Si el registro es de otro usuario, responde 404 (el admin puede con todos).
func (c *FinanzasController) DeleteMeta() {

	// 1. Leer el id (de la URL)
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. El service lo deja como borrado
	resultado, err := servicio.BorrarMeta(id, helpers.DuenoQuePide(&c.Controller))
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
