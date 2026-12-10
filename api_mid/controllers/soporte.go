package controllers

import (
	"mime"
	"net/http"
	"os"
	"strings"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
	"api_mid_financeup/services"

	beego "github.com/beego/beego/v2/server/web"
)

type SoporteController struct {
	beego.Controller
}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// GET /v1/preguntas-frecuentes (publica)
func (c *SoporteController) GetPreguntasFrecuentes() {

	resultado, err := services.PreguntasFrecuentes()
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
func (c *SoporteController) PostPqr() {
	var datos models.DatosPqr
	rutaAdjunto := ""

	if strings.HasPrefix(c.Ctx.Request.Header.Get("Content-Type"), "multipart/form-data") {
		const maxPeticion = int64(5*1024*1024 + 256*1024)
		c.Ctx.Request.Body = http.MaxBytesReader(c.Ctx.ResponseWriter, c.Ctx.Request.Body, maxPeticion)
		if err := c.Ctx.Request.ParseMultipartForm(1 << 20); err != nil {
			helpers.ResponderError(&c.Controller, helpers.NuevoError(http.StatusBadRequest, "No se pudo leer el formulario o el archivo supera 5 MB"))
			return
		}
		datos.Titulo = c.GetString("titulo")
		datos.Tipo = c.GetString("tipo")
		datos.Categoria = c.GetString("categoria")
		datos.Prioridad = c.GetString("prioridad")
		datos.Descripcion = c.GetString("descripcion")

		archivo, cabecera, err := c.Ctx.Request.FormFile("archivo")
		if err == nil {
			defer archivo.Close()
			meta, err := services.GuardarAdjuntoPqr(archivo, cabecera.Filename)
			if err != nil {
				helpers.ResponderError(&c.Controller, err)
				return
			}
			rutaAdjunto = meta.RutaArchivo
			datos.Adjuntos = []models.ArchivoAdjunto{meta}
		} else if err != http.ErrMissingFile {
			helpers.ResponderError(&c.Controller, helpers.NuevoError(http.StatusBadRequest, "No se pudo leer el archivo adjunto"))
			return
		}
	} else {
		if err := helpers.LeerBody(&c.Controller, &datos); err != nil {
			helpers.ResponderError(&c.Controller, err)
			return
		}
		// No aceptar rutas ni metadatos de adjuntos declarados por el cliente.
		datos.Adjuntos = nil
	}

	// La identidad siempre sale del token, nunca del formulario.
	datos.IdUsuario = helpers.IdUsuarioDeLaSesion(&c.Controller)
	resultado, err := services.RadicarPqr(datos)
	if err != nil {
		services.BorrarAdjuntoPqr(rutaAdjunto)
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

	resultado, err := services.VerPqr(c.Ctx.Input.Param(":radicado"), idUsuarioQuePuedeVerPqr(&c.Controller))
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}

<<<<<<< HEAD
<<<<<<< HEAD
=======
// PostRespuestaPqr: el dueño de la PQR escribe un mensaje en su caso.
// No puede cambiar el estado ni el progreso (lo revisa services.ResponderPqr).
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
// GET /v1/pqr/adjunto/:id entrega archivos solo al dueño o al equipo de soporte autorizado.
func (c *SoporteController) GetAdjuntoPqr() {
	id, err := helpers.LeerId(&c.Controller)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	adjunto, err := services.ObtenerAdjuntoPqr(id, idUsuarioQuePuedeVerPqr(&c.Controller))
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	ruta, err := services.RutaCompletaAdjuntoPqr(adjunto.RutaArchivo)
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}
	archivo, err := os.Open(ruta)
	if err != nil {
		helpers.ResponderError(&c.Controller, helpers.NuevoError(http.StatusNotFound, "No se encontró el archivo adjunto"))
		return
	}
	defer archivo.Close()
	info, err := archivo.Stat()
	if err != nil {
		helpers.ResponderError(&c.Controller, helpers.NuevoError(http.StatusNotFound, "No se encontró el archivo adjunto"))
		return
	}
	c.Ctx.Output.Header("Content-Type", adjunto.TipoMime)
	c.Ctx.Output.Header("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": adjunto.NombreArchivo}))
	c.Ctx.Output.Header("Cache-Control", "private, no-store")
	c.Ctx.Output.Header("X-Content-Type-Options", "nosniff")
	http.ServeContent(c.Ctx.ResponseWriter, c.Ctx.Request, adjunto.NombreArchivo, info.ModTime(), archivo)
}

func idUsuarioQuePuedeVerPqr(c *beego.Controller) int {
	if helpers.EsAdmin(c) {
		return 0
	}
	if token, ok := helpers.TokenDeLaSesion(c); ok {
		for _, permiso := range token.Permisos {
			if permiso == "pqr.ver" {
				return 0
			}
		}
	}
	return helpers.IdUsuarioDeLaSesion(c)
}

// PostRespuestaPqr: el dueño de la PQR escribe un mensaje en su caso.
// No puede cambiar el estado ni el progreso (lo revisa services.ResponderPqr).
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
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
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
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

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
func (c *SoporteController) GetPqrAdmin() {

	resultado, err := services.PqrAdmin()
	if err != nil {
		helpers.ResponderError(&c.Controller, err)
		return
	}

	helpers.Responder(&c.Controller, http.StatusOK, resultado)
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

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
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
