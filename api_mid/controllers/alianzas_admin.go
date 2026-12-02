package controllers

import (
	"net/http"
	"strconv"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
	"api_mid_financeup/services"
)

// ============================================================
// PANEL DE ALIANZAS: aliados, asesores, ficha de cada oferta y
// textos de la pagina. Cada controlador lee la URL y el body,
// llama al service y responde.
// ============================================================

// responderNegocio responde el resultado o el error del service.
func (c *NegocioController) responderNegocio(codigo int, resultado interface{}, err error) {
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	helpers.Responder(&c.Controller, codigo, resultado)
}

// leerFila lee el :fila de la URL (id de un asesor o de una fila de la ficha).
func (c *NegocioController) leerFila() (int, error) {
	texto := c.Ctx.Input.Param(":fila")
	fila, err := strconv.Atoi(texto)
	if err != nil || !helpers.SoloNumeros(texto) {
		return 0, helpers.NuevoError(http.StatusBadRequest, "El ID de la fila debe ser numerico")
	}
	return fila, nil
}

// ---------------- Aliados ----------------

// GET /v1/admin/aliados  (todos los bancos, activos y retirados)
func (c *NegocioController) GetAliadosAdmin() {
	resultado, err := services.AliadosAdmin()
	c.responderNegocio(http.StatusOK, resultado, err)
}

// POST /v1/admin/aliados  body: {"nombre", "tipo", "siglas", "color", "descripcion", "url_logo"}
func (c *NegocioController) PostAliadoAdmin() {
	var datos models.DatosAliadoAdmin
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.CrearAliado(datos)
	c.responderNegocio(http.StatusCreated, resultado, err)
}

// PUT /v1/admin/aliados/:id  (mismo body que el POST mas "activo"; activo = true lo reactiva)
func (c *NegocioController) PutAliadoAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	var datos models.DatosAliadoAdmin
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.EditarAliado(id, datos)
	c.responderNegocio(http.StatusOK, resultado, err)
}

// DELETE /v1/admin/aliados/:id  (no borra: lo deja retirado)
func (c *NegocioController) DeleteAliadoAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.RetirarAliado(id)
	c.responderNegocio(http.StatusOK, resultado, err)
}

// ---------------- Asesores de un aliado ----------------

// GET /v1/admin/aliados/:id/asesores
func (c *NegocioController) GetAsesoresAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.AsesoresAliado(id)
	c.responderNegocio(http.StatusOK, resultado, err)
}

// POST /v1/admin/aliados/:id/asesores  body: {"nombre", "apellido", "email", "telefono", "especialidad"}
func (c *NegocioController) PostAsesorAdmin() {
	c.guardarAsesor(false)
}

// PUT /v1/admin/aliados/:id/asesores/:fila  (mismo body mas "activo")
func (c *NegocioController) PutAsesorAdmin() {
	c.guardarAsesor(true)
}

// guardarAsesor crea o edita segun la ruta.
func (c *NegocioController) guardarAsesor(editar bool) {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	fila, codigo := 0, http.StatusCreated
	if editar {
		if fila, err = c.leerFila(); err != nil {
			helpers.ResponderError(&c.Controller, err)
			return
		}
		codigo = http.StatusOK
	}
	var datos models.DatosAsesorAdmin
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.GuardarAsesor(id, fila, datos)
	c.responderNegocio(codigo, resultado, err)
}

// DELETE /v1/admin/aliados/:id/asesores/:fila  (no borra: lo deja inactivo)
func (c *NegocioController) DeleteAsesorAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	fila, err := c.leerFila()
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.RetirarAsesor(id, fila)
	c.responderNegocio(http.StatusOK, resultado, err)
}

// ---------------- Ficha de una oferta ----------------
// :recurso es detalles, tarifas o preguntas

// GET /v1/admin/ofertas/:id/:recurso
func (c *NegocioController) GetFilasFichaAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.FilasFicha(id, c.Ctx.Input.Param(":recurso"))
	c.responderNegocio(http.StatusOK, resultado, err)
}

// POST /v1/admin/ofertas/:id/:recurso
// body detalles: {"tipo", "texto", "orden"}; tarifas: {"concepto", "valor", "orden"}; preguntas: {"pregunta", "respuesta", "orden"}
func (c *NegocioController) PostFilaFichaAdmin() {
	c.guardarFilaFicha(false)
}

// PUT /v1/admin/ofertas/:id/:recurso/:fila  (mismo body que el POST)
func (c *NegocioController) PutFilaFichaAdmin() {
	c.guardarFilaFicha(true)
}

// guardarFilaFicha crea o edita segun la ruta.
func (c *NegocioController) guardarFilaFicha(editar bool) {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	fila, codigo := 0, http.StatusCreated
	if editar {
		if fila, err = c.leerFila(); err != nil {
			helpers.ResponderError(&c.Controller, err)
			return
		}
		codigo = http.StatusOK
	}
	var datos models.FilaFichaAdmin
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.GuardarFilaFicha(id, c.Ctx.Input.Param(":recurso"), fila, datos)
	c.responderNegocio(codigo, resultado, err)
}

// DELETE /v1/admin/ofertas/:id/:recurso/:fila  (no borra: la deja inactiva)
func (c *NegocioController) DeleteFilaFichaAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	fila, err := c.leerFila()
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.RetirarFilaFicha(id, c.Ctx.Input.Param(":recurso"), fila)
	c.responderNegocio(http.StatusOK, resultado, err)
}

// ---------------- Textos de la pagina ----------------

// GET /v1/textos/alianzas  (publico: mapa clave -> valor)
func (c *NegocioController) GetTextosAlianzas() {
	resultado, err := services.TextosAlianzas()
	c.responderNegocio(http.StatusOK, resultado, err)
}

// GET /v1/admin/textos/alianzas
func (c *NegocioController) GetTextosAlianzasAdmin() {
	resultado, err := services.TextosAlianzasAdmin()
	c.responderNegocio(http.StatusOK, resultado, err)
}

// GET /v1/admin/textos/alianzas/:clave
func (c *NegocioController) GetTextoAlianzasAdmin() {
	resultado, err := services.TextoAlianzasAdmin(c.Ctx.Input.Param(":clave"))
	c.responderNegocio(http.StatusOK, resultado, err)
}

// PUT /v1/admin/textos/alianzas/:clave  body: {"valor"}
func (c *NegocioController) PutTextoAlianzasAdmin() {
	var datos models.DatosTextoAlianzas
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.EditarTextoAlianzas(c.Ctx.Input.Param(":clave"), datos)
	c.responderNegocio(http.StatusOK, resultado, err)
}
