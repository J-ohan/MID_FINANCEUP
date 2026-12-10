// GUÍA: CONTROLLER de movimientos: GET/POST/PUT/DELETE /v1/movimientos.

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

// GetMovimientos atiende GET /v1/movimientos/usuario/:id
// (pantalla Libro mayor). Acepta los filtros de leerFiltros.
<<<<<<< HEAD
<<<<<<< HEAD
//
// Crear, editar o borrar un movimiento no pasa por el MID:
// la pagina lo hace directo en crud_finanzas (puerto 8082).
=======
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
func (c *FinanzasController) GetMovimientos() {

	// 1. Leer el id del usuario
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. Pedir los movimientos filtrados al service
	resultado, err := servicio.LibroMayor(id, c.leerFiltros())
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 3. Responder la lista
	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

// PostMovimiento atiende POST /v1/movimientos.
// Body de ejemplo: {"fecha": "2026-11-29", "concepto": "Mercado", "categoria": "Alimentacion", "tipo": "gasto", "valor": 120000, "metodoPago": "Efectivo"}
// El dueno es el usuario del token, no uno que llegue en el body.
func (c *FinanzasController) PostMovimiento() {

	// 1. Leer los datos (del body)
	var datos models.FilaExcel
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. El service revisa y guarda
	resultado, err := servicio.CrearMovimiento(helpers.IdUsuarioDeLaSesion(&c.Controller), datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 3. Responder
	helpers.Responder(&c.Controller, http.StatusCreated, resultado)
}

// PutMovimiento atiende PUT /v1/movimientos/:id.
// Body de ejemplo: el mismo de PostMovimiento
// Si el registro es de otro usuario, responde 404 (el admin puede con todos).
func (c *FinanzasController) PutMovimiento() {

	// 1. Leer el id (de la URL)
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. Leer los datos (del body)
	var datos models.FilaExcel
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 3. El service revisa y guarda
	resultado, err := servicio.EditarMovimiento(id, helpers.DuenoQuePide(&c.Controller), datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 4. Responder
	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// DeleteMovimiento atiende DELETE /v1/movimientos/:id (lo deja con Activo = false).
// Si el registro es de otro usuario, responde 404 (el admin puede con todos).
func (c *FinanzasController) DeleteMovimiento() {

	// 1. Leer el id (de la URL)
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	// 2. El service lo deja como borrado
	resultado, err := servicio.BorrarMovimiento(id, helpers.DuenoQuePide(&c.Controller))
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
