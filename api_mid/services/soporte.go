package services

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

func RegistrarActividad(idUsuario int, tipo string, descripcion string, entidad string) {

	actividad := models.RegistroActividad{
		IdUsuario:       &idUsuario,
		TipoActividad:   tipo,
		Descripcion:     descripcion,
		EntidadAfectada: entidad,
	}

	helpers.Crear(helpers.UrlCrudSoporte+"/registro_actividad", actividad, nil)
}

func estadosPorId() (map[int]string, error) {

	var estados []models.EstadoPqr

	if err := helpers.ConsultarLista(helpers.UrlCrudSoporte+"/estado_pqr?limit=1000", &estados); err != nil {
		return nil, err
	}

	nombres := map[int]string{}
	for _, estado := range estados {
		nombres[estado.Id] = estado.Nombre
	}

	return nombres, nil
}

func buscarEstado(nombre string) (models.EstadoPqr, bool) {

	var estados []models.EstadoPqr
	helpers.ConsultarLista(helpers.UrlCrudSoporte+"/estado_pqr?query=nombre:"+url.QueryEscape(nombre), &estados)

	if len(estados) == 0 {
		return models.EstadoPqr{}, false
	}

	return estados[0], true
}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// PreguntasFrecuentes devuelve las preguntas activas, en el orden de la base.
// Las usan el centro de ayuda y la linea de ayuda (no necesitan sesion).
func PreguntasFrecuentes() ([]map[string]interface{}, error) {

	var preguntas []models.PreguntaFrecuente

	url := helpers.UrlCrudSoporte + "/pregunta_frecuente?query=activo:true&sortby=orden&order=asc&limit=1000"
	if err := helpers.ConsultarLista(url, &preguntas); err != nil {
		return nil, err
	}

	lista := []map[string]interface{}{}
	for _, p := range preguntas {
		lista = append(lista, map[string]interface{}{
			"id":         p.Id,
			"categoria":  p.Categoria,
			"pregunta":   p.Pregunta,
			"respuesta":  p.Respuesta,
			"lecturaMin": p.LecturaMinutos,
		})
	}

	return lista, nil
}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
func RadicarPqr(datos models.DatosPqr) (map[string]interface{}, error) {

	// 1. Validar
	if datos.Titulo == "" || datos.Descripcion == "" {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El titulo y la descripcion son obligatorios")
	}

	if datos.Tipo != "peticion" && datos.Tipo != "queja" && datos.Tipo != "reclamo" && datos.Tipo != "sugerencia" {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El tipo debe ser: peticion, queja, reclamo o sugerencia")
	}

	if datos.Prioridad == "" {
		datos.Prioridad = "media"
	}

	// 2. Revisar el usuario y buscar el estado "Abierta"
	if _, err := BuscarUsuario(datos.IdUsuario); err != nil {
		return nil, err
	}

	estado, existe := buscarEstado("Abierta")

	if !existe {
		return nil, helpers.NuevoError(http.StatusInternalServerError, "No existe el estado Abierta en la base de datos")
	}

	pqr := models.Pqr{
		IdUsuario:   datos.IdUsuario,
		Radicado:    "PQR-" + time.Now().Format("20060102-150405"),
		Titulo:      datos.Titulo,
		Tipo:        datos.Tipo,
		Categoria:   datos.Categoria,
		Prioridad:   datos.Prioridad,
		Descripcion: datos.Descripcion,
		IdEstado:    &models.Ref{Id: estado.Id},
		Activo:      true,
	}

	if err := helpers.Crear(helpers.UrlCrudSoporte+"/pqr", pqr, &pqr); err != nil {
		return nil, err
	}

	adjuntosGuardados := 0

	for _, archivo := range datos.Adjuntos {

		adjunto := models.Adjunto{
			IdPqr:         &models.Ref{Id: pqr.Id},
			NombreArchivo: archivo.NombreArchivo,
			RutaArchivo:   archivo.RutaArchivo,
			TipoMime:      archivo.TipoMime,
			TamanoBytes:   archivo.TamanoBytes,
			Activo:        true,
		}

		if err := helpers.Crear(helpers.UrlCrudSoporte+"/adjunto", adjunto, &adjunto); err != nil {
			pqr.Activo = false
			_ = helpers.Actualizar(fmt.Sprintf("%s/pqr/%d", helpers.UrlCrudSoporte, pqr.Id), pqr)
			return nil, err
		}
		adjuntosGuardados++
	}

	RegistrarActividad(datos.IdUsuario, "CREAR_PQR", "Se radico la PQR "+pqr.Radicado, "soporte.pqr")

	return map[string]interface{}{
		"id_pqr":    pqr.Id,
		"radicado":  pqr.Radicado,
		"titulo":    pqr.Titulo,
		"tipo":      pqr.Tipo,
		"prioridad": pqr.Prioridad,
		"estado":    estado.Nombre,
		"adjuntos":  adjuntosGuardados,
	}, nil
}

func PqrUsuario(idUsuario int) ([]map[string]interface{}, error) {

	var pqrs []models.Pqr

	if err := helpers.ConsultarLista(fmt.Sprintf("%s/pqr?query=id_usuario:%d,activo:true&sortby=Id&order=desc&limit=1000", helpers.UrlCrudSoporte, idUsuario), &pqrs); err != nil {
		return nil, err
	}

	estados, err := estadosPorId()

	if err != nil {
		return nil, err
	}

	lista := []map[string]interface{}{}

	for _, pqr := range pqrs {
		lista = append(lista, map[string]interface{}{
<<<<<<< HEAD
<<<<<<< HEAD
			"id_pqr":         pqr.Id,
			"radicado":       pqr.Radicado,
			"titulo":         pqr.Titulo,
			"tipo":           pqr.Tipo,
			"categoria":      pqr.Categoria,
			"prioridad":      pqr.Prioridad,
			"estado":         estados[pqr.IdEstado.Id],
			"progreso":       pqr.Progreso,
			"descripcion":    pqr.Descripcion,
			"fecha_creacion": pqr.FechaCreacion,
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
			"id_pqr":               pqr.Id,
			"radicado":             pqr.Radicado,
			"titulo":               pqr.Titulo,
			"tipo":                 pqr.Tipo,
			"categoria":            pqr.Categoria,
			"prioridad":            pqr.Prioridad,
			"estado":               estados[pqr.IdEstado.Id],
			"progreso":             pqr.Progreso,
			"descripcion":          pqr.Descripcion,
			"asesor":               pqr.Asesor,
			"fecha_creacion":       pqr.FechaCreacion,
			"ultima_actualizacion": pqr.FechaModificacion,
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		})
	}

	return lista, nil
}

func VerPqr(radicado string, idUsuario int) (map[string]interface{}, error) {

	// 1. Buscar la PQR
	var pqrs []models.Pqr

	if err := helpers.ConsultarLista(helpers.UrlCrudSoporte+"/pqr?query=radicado:"+url.QueryEscape(radicado)+"&limit=1", &pqrs); err != nil {
		return nil, err
	}

	// Si la PQR es de otro usuario se responde como si no existiera
<<<<<<< HEAD
<<<<<<< HEAD
	if len(pqrs) == 0 || (idUsuario > 0 && pqrs[0].IdUsuario != idUsuario) {
=======
	if len(pqrs) == 0 || !pqrs[0].Activo || (idUsuario > 0 && pqrs[0].IdUsuario != idUsuario) {
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
	if len(pqrs) == 0 || !pqrs[0].Activo || (idUsuario > 0 && pqrs[0].IdUsuario != idUsuario) {
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		return nil, helpers.NuevoError(http.StatusNotFound, "No existe una PQR con ese radicado")
	}

	pqr := pqrs[0]

	// 2. Su estado
	estados, err := estadosPorId()

	if err != nil {
		return nil, err
	}

	// 3. Respuestas (de la mas vieja a la mas nueva) y adjuntos
	var respuestas []models.RespuestaPqr
	var adjuntos []models.Adjunto

<<<<<<< HEAD
<<<<<<< HEAD
	if err := helpers.ConsultarLista(fmt.Sprintf("%s/respuesta_pqr?query=id_pqr:%d,activo:true&sortby=Id&order=asc&limit=1000", helpers.UrlCrudSoporte, pqr.Id), &respuestas); err != nil {
=======
	if err := helpers.ConsultarLista(fmt.Sprintf("%s/respuesta_pqr?id_pqr=%d&activo=true", helpers.UrlCrudSoporte, pqr.Id), &respuestas); err != nil {
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
	if err := helpers.ConsultarLista(fmt.Sprintf("%s/respuesta_pqr?id_pqr=%d&activo=true", helpers.UrlCrudSoporte, pqr.Id), &respuestas); err != nil {
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		return nil, err
	}

	if err := helpers.ConsultarLista(fmt.Sprintf("%s/adjunto?query=id_pqr:%d,activo:true&limit=1000", helpers.UrlCrudSoporte, pqr.Id), &adjuntos); err != nil {
		return nil, err
	}

	listaRespuestas := []map[string]interface{}{}
	for _, respuesta := range respuestas {
		listaRespuestas = append(listaRespuestas, map[string]interface{}{"autor": respuesta.Autor, "mensaje": respuesta.Mensaje, "fecha": respuesta.FechaRespuesta})
	}

	listaAdjuntos := []map[string]interface{}{}
	for _, adjunto := range adjuntos {
		listaAdjuntos = append(listaAdjuntos, map[string]interface{}{"id": adjunto.Id, "nombre": adjunto.NombreArchivo, "ruta": fmt.Sprintf("/v1/pqr/adjunto/%d", adjunto.Id), "tipo": adjunto.TipoMime, "tamano": adjunto.TamanoBytes})
	}

	return map[string]interface{}{
		"id_pqr":               pqr.Id,
		"radicado":             pqr.Radicado,
		"titulo":               pqr.Titulo,
		"tipo":                 pqr.Tipo,
		"categoria":            pqr.Categoria,
		"prioridad":            pqr.Prioridad,
		"descripcion":          pqr.Descripcion,
		"estado":               estados[pqr.IdEstado.Id],
		"progreso":             pqr.Progreso,
		"asesor":               pqr.Asesor,
		"mensaje_respuesta":    pqr.MensajeRespuesta,
		"fecha_creacion":       pqr.FechaCreacion,
		"ultima_actualizacion": pqr.FechaModificacion,
		"respuestas":           listaRespuestas,
		"adjuntos":             listaAdjuntos,
	}, nil
}

// idUsuario > 0 es el dueno de la PQR (no admin): puede escribir, pero no
// cambiar el estado ni el progreso.
func ResponderPqr(idPqr int, datos models.DatosRespuestaPqr, idUsuario int) (map[string]interface{}, error) {

	if datos.Mensaje == "" {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El mensaje es obligatorio")
	}

<<<<<<< HEAD
<<<<<<< HEAD
	if datos.Autor == "" {
		datos.Autor = "Usuario"
	}

=======
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	// 1. La PQR
	var pqr models.Pqr
	direccion := fmt.Sprintf("%s/pqr/%d", helpers.UrlCrudSoporte, idPqr)

	if err := helpers.ConsultarUno(direccion, &pqr, "La PQR no existe"); err != nil {
		return nil, err
	}

	if idUsuario > 0 {
		if pqr.IdUsuario != idUsuario {
			return nil, helpers.NuevoError(http.StatusNotFound, "La PQR no existe")
		}
		datos.IdUsuario = idUsuario
		datos.Autor = "Usuario"
		datos.Estado = ""
		datos.Progreso = 0
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	} else {
		// Las respuestas administrativas siempre se atribuyen al asesor,
		// y se enlazan al usuario dueño de la PQR aunque el body lo omita.
		datos.Autor = "Admin"
		datos.IdUsuario = pqr.IdUsuario
	}

	if datos.Autor == "" {
		datos.Autor = "Usuario"
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	}

	// 2. Guardar la respuesta
	respuesta := models.RespuestaPqr{IdPqr: &models.Ref{Id: idPqr}, Autor: datos.Autor, Mensaje: datos.Mensaje, Activo: true}

	if datos.IdUsuario > 0 {
		respuesta.IdUsuario = &datos.IdUsuario
	}

	if err := helpers.Crear(helpers.UrlCrudSoporte+"/respuesta_pqr", respuesta, nil); err != nil {
		return nil, err
	}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	// Si respondio el asesor, se le avisa por correo al dueno (en segundo plano)
	if datos.Autor != "Usuario" {
		go AvisarRespuestaPqr(pqr, datos.Mensaje)
	}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	// 3. Actualizar la PQR: estado, progreso y ultimo mensaje del asesor
	if datos.Estado != "" {
		if estado, existe := buscarEstado(datos.Estado); existe {
			pqr.IdEstado = &models.Ref{Id: estado.Id}
		}
	}

	if datos.Progreso > 0 && datos.Progreso <= 100 {
		pqr.Progreso = datos.Progreso
	}

	if datos.Autor != "Usuario" {
		pqr.Asesor = datos.Autor
		pqr.MensajeRespuesta = datos.Mensaje
	}

	helpers.Actualizar(direccion, pqr)

	return map[string]interface{}{"mensaje": "Respuesta guardada", "radicado": pqr.Radicado, "progreso": pqr.Progreso}, nil
}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// EliminarPqr la quita del panel y de la lista del usuario (activo = false).
// No se borra de la base para conservar el registro del caso.
func EliminarPqr(idPqr int) (map[string]interface{}, error) {

	var pqr models.Pqr
	direccion := fmt.Sprintf("%s/pqr/%d", helpers.UrlCrudSoporte, idPqr)

	if err := helpers.ConsultarUno(direccion, &pqr, "La PQR no existe"); err != nil {
		return nil, err
	}

	if pqr.Id == 0 || !pqr.Activo {
		return nil, helpers.NuevoError(http.StatusNotFound, "La PQR no existe")
	}

	pqr.Activo = false

	if err := helpers.Actualizar(direccion, pqr); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "PQR eliminada", "radicado": pqr.Radicado}, nil
}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// PqrAdmin: todas las PQR con su estado y el nombre del usuario.
func PqrAdmin() ([]map[string]interface{}, error) {

	var pqrs []models.Pqr

	if err := helpers.ConsultarLista(helpers.UrlCrudSoporte+"/pqr?query=activo:true&sortby=Id&order=desc&limit=10000", &pqrs); err != nil {
		return nil, err
	}

	estados, err := estadosPorId()

	if err != nil {
		return nil, err
	}

	nombres, err := NombresUsuarios()

	if err != nil {
		return nil, err
	}

	lista := []map[string]interface{}{}

	for _, pqr := range pqrs {
		lista = append(lista, map[string]interface{}{
<<<<<<< HEAD
<<<<<<< HEAD
			"id_pqr":         pqr.Id,
			"radicado":       pqr.Radicado,
			"titulo":         pqr.Titulo,
			"tipo":           pqr.Tipo,
			"prioridad":      pqr.Prioridad,
			"estado":         estados[pqr.IdEstado.Id],
			"progreso":       pqr.Progreso,
			"usuario":        nombres[pqr.IdUsuario],
			"fecha_creacion": pqr.FechaCreacion,
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
			"id_pqr":               pqr.Id,
			"radicado":             pqr.Radicado,
			"titulo":               pqr.Titulo,
			"tipo":                 pqr.Tipo,
			"prioridad":            pqr.Prioridad,
			"estado":               estados[pqr.IdEstado.Id],
			"categoria":            pqr.Categoria,
			"progreso":             pqr.Progreso,
			"asesor":               pqr.Asesor,
			"usuario":              nombres[pqr.IdUsuario],
			"fecha_creacion":       pqr.FechaCreacion,
			"ultima_actualizacion": pqr.FechaModificacion,
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		})
	}

	return lista, nil
}
