package controllers

import (
	"net/http"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
	"api_mid_financeup/services"
)

// Escuelas, instructores, cuestionarios y textos de Educacion.
// Cada metodo lee lo que llega, llama al service y responde.

// contestar responde el resultado o el error del service.
func (c *EducacionController) contestar(codigo int, resultado interface{}, err error) {
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	helpers.Responder(&c.Controller, codigo, resultado)
}

// leerIdYBody lee el :id de la URL y el JSON del body. Si algo falla ya respondio el error.
func (c *EducacionController) leerIdYBody(destino interface{}) (int, bool) {
	id, err := helpers.LeerId(&c.Controller)
	if err == nil {
		err = helpers.LeerBody(&c.Controller, destino)
	}
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return 0, false
	}
	return id, true
}

// ---------------- Escuelas ----------------

// GET /v1/admin/escuelas
func (c *EducacionController) GetEscuelasAdmin() {
	resultado, err := services.EscuelasAdmin()
	c.contestar(200, resultado, err)
}

// POST /v1/admin/escuelas  body: {"nombre", "descripcion", "slug", "orden"}
func (c *EducacionController) PostEscuelaAdmin() {
	datos := models.EscuelaAdmin{Activo: true}
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.GuardarEscuelaAdmin(0, datos)
	c.contestar(201, resultado, err)
}

// PUT /v1/admin/escuelas/:id  body: {"nombre", "descripcion", "slug", "orden", "activo"}
func (c *EducacionController) PutEscuelaAdmin() {
	datos := models.EscuelaAdmin{Activo: true}
	if id, ok := c.leerIdYBody(&datos); ok {
		resultado, err := services.GuardarEscuelaAdmin(id, datos)
		c.contestar(200, resultado, err)
	}
}

// DELETE /v1/admin/escuelas/:id  (no borra: la deja inactiva)
func (c *EducacionController) DeleteEscuelaAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.RetirarEscuelaAdmin(id)
	c.contestar(200, resultado, err)
}

// ---------------- Instructores ----------------

// POST /v1/admin/instructores  body: {"nombre", "cargo", "iniciales"}
func (c *EducacionController) PostInstructorAdmin() {
	datos := models.InstructorAdmin{Activo: true}
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.GuardarInstructorAdmin(0, datos)
	c.contestar(201, resultado, err)
}

// PUT /v1/admin/instructores/:id  body: {"nombre", "cargo", "iniciales", "activo"}
func (c *EducacionController) PutInstructorAdmin() {
	datos := models.InstructorAdmin{Activo: true}
	if id, ok := c.leerIdYBody(&datos); ok {
		resultado, err := services.GuardarInstructorAdmin(id, datos)
		c.contestar(200, resultado, err)
	}
}

// DELETE /v1/admin/instructores/:id  (no borra: lo deja inactivo)
func (c *EducacionController) DeleteInstructorAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.RetirarInstructorAdmin(id)
	c.contestar(200, resultado, err)
}

// ---------------- Cuestionario de la clase ----------------

// GET /v1/clase/:id/quiz  (sin la respuesta correcta)
func (c *EducacionController) GetQuiz() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.Quiz(id)
	c.contestar(200, resultado, err)
}

// POST /v1/clase/:id/quiz/responder  body: {"respuestas": [{"id_pregunta", "id_opcion"}]}
func (c *EducacionController) PostResponderQuiz() {
	var datos models.RespuestasQuiz
	if id, ok := c.leerIdYBody(&datos); ok {
		// El avance siempre es de quien inicio sesion; el id_usuario del body no se usa
		// (asi ni un admin puede responder a nombre de otro usuario)
		datos.IdUsuario = helpers.IdUsuarioDeLaSesion(&c.Controller)
		if datos.IdUsuario == 0 {
			helpers.ResponderError(&c.Controller, helpers.NuevoError(http.StatusUnauthorized, "Inicia sesion para responder el cuestionario"))
			return
		}
		resultado, err := services.ResponderQuiz(id, datos)
		c.contestar(200, resultado, err)
	}
}

// GET /v1/admin/lecciones/:id/preguntas
func (c *EducacionController) GetPreguntasAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.PreguntasAdmin(id)
	c.contestar(200, resultado, err)
}

// POST /v1/admin/lecciones/:id/preguntas  body: {"enunciado", "orden", "opciones": [{"texto", "es_correcta", "orden", "activo"}]}
func (c *EducacionController) PostPreguntaAdmin() {
	datos := models.PreguntaAdmin{Activo: true}
	if id, ok := c.leerIdYBody(&datos); ok {
		resultado, err := services.GuardarPreguntaAdmin(id, 0, datos)
		c.contestar(201, resultado, err)
	}
}

// PUT /v1/admin/preguntas/:id  (mismo body; las opciones con "id" se editan)
func (c *EducacionController) PutPreguntaAdmin() {
	datos := models.PreguntaAdmin{Activo: true}
	if id, ok := c.leerIdYBody(&datos); ok {
		resultado, err := services.GuardarPreguntaAdmin(0, id, datos)
		c.contestar(200, resultado, err)
	}
}

// DELETE /v1/admin/preguntas/:id  (no borra: la deja inactiva)
func (c *EducacionController) DeletePreguntaAdmin() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.RetirarPreguntaAdmin(id)
	c.contestar(200, resultado, err)
}

// ---------------- Textos de la pagina ----------------

// GET /v1/textos/educacion  (publico: mapa clave -> valor)
func (c *EducacionController) GetTextosEducacion() {
	resultado, err := services.TextosEducacion()
	c.contestar(200, resultado, err)
}

// GET /v1/admin/textos/educacion
func (c *EducacionController) GetTextosEducacionAdmin() {
	resultado, err := services.TextosEducacionAdmin()
	c.contestar(200, resultado, err)
}

// GET /v1/admin/textos/educacion/:clave
func (c *EducacionController) GetTextoEducacionAdmin() {
	resultado, err := services.TextoEducacionAdmin(c.Ctx.Input.Param(":clave"))
	c.contestar(200, resultado, err)
}

// PUT /v1/admin/textos/educacion/:clave  body: {"valor"}
func (c *EducacionController) PutTextoEducacionAdmin() {
	var datos struct {
		Valor string `json:"valor"`
	}
	if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	resultado, err := services.EditarTextoEducacion(c.Ctx.Input.Param(":clave"), datos.Valor)
	c.contestar(200, resultado, err)
}
