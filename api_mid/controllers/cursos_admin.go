package controllers

import (
	"net/http"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
	"api_mid_financeup/services"
)

// POST /v1/admin/cursos  body: {"id_escuela", "titulo", "descripcion", "categoria", "nivel", "formato", "duracion"}
func (c *EducacionController) PostCursoAdmin() {

	var datos models.DatosCursoAdmin
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.CrearCurso(datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusCreated, resultado)
}

// PUT /v1/admin/cursos/:id  (mismo body que el POST)
func (c *EducacionController) PutCursoAdmin() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	var datos models.DatosCursoAdmin
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.EditarCurso(id, datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// DELETE /v1/admin/cursos/:id  (no borra: lo deja inactivo)
func (c *EducacionController) DeleteCursoAdmin() {

	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	resultado, err := services.RetirarCurso(id)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

// GET /v1/admin/cursos/retirados
func (c *EducacionController) GetCursosRetirados() {
	resultado, err := services.CursosRetirados()
	c.contestar(http.StatusOK, resultado, err)
}

// PUT /v1/admin/cursos/:id/reactivar
func (c *EducacionController) PutCursoReactivar() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.ReactivarCurso(id)
	c.contestar(http.StatusOK, resultado, err)
}

// GET /v1/admin/instructores  (activos; con ?todos=true tambien los retirados)
func (c *EducacionController) GetInstructoresAdmin() {
	if c.GetString("todos") == "true" {
		resultado, err := services.InstructoresAdmin()
		c.contestar(200, resultado, err)
		return
	}
	resultado, err := services.InstructoresActivos()
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	helpers.Responder(&c.Controller, 200, resultado)
}

func (c *EducacionController) GetLeccionesAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.LeccionesAdmin(id)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	helpers.Responder(&c.Controller, 200, resultado)
}

func (c *EducacionController) GetDetallesAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.DetallesAdmin(id)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	helpers.Responder(&c.Controller, 200, resultado)
}

func (c *EducacionController) PostLeccionAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	datos := models.LeccionAdmin{Activo: true}
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.GuardarLeccionAdmin(id, 0, datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	helpers.Responder(&c.Controller, 201, resultado)
}

func (c *EducacionController) PutLeccionAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	datos := models.LeccionAdmin{Activo: true}
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.GuardarLeccionAdmin(0, id, datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	helpers.Responder(&c.Controller, 200, resultado)
}

func (c *EducacionController) DeleteLeccionAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.RetirarLeccionAdmin(id)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	helpers.Responder(&c.Controller, 200, resultado)
}

func (c *EducacionController) PostDetalleAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	datos := models.DetalleAdmin{Activo: true}
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.GuardarDetalleAdmin(id, 0, datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	helpers.Responder(&c.Controller, 201, resultado)
}

func (c *EducacionController) PutDetalleAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	datos := models.DetalleAdmin{Activo: true}
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.GuardarDetalleAdmin(0, id, datos)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	helpers.Responder(&c.Controller, 200, resultado)
}

func (c *EducacionController) DeleteDetalleAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.RetirarDetalleAdmin(id)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	helpers.Responder(&c.Controller, 200, resultado)
}
