package services

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// CUESTIONARIOS (clases tipo quiz)
// La pagina recibe las preguntas sin saber cual opcion es la correcta;
// el MID califica y, si se aprueba, marca la clase como completada.
// ============================================================

// PorcentajeAprobacion es el minimo de aciertos (en %) para aprobar.
const PorcentajeAprobacion = 70

// notaMinimaDe devuelve la nota minima del curso de la clase; sin dato usa PorcentajeAprobacion.
func notaMinimaDe(idLeccion int) int {
	leccion, err := buscarLeccionActiva(idLeccion)
	if err != nil || leccion.IdModulo == nil {
		return PorcentajeAprobacion
	}
	curso, err := buscarCurso(leccion.IdModulo.Id)
	if err != nil {
		return PorcentajeAprobacion
	}
	return notaMinimaDeCurso(curso)
}

// notaMinimaDeCurso es la nota del curso, o 70 si no la tiene.
func notaMinimaDeCurso(curso models.ModuloEducativo) int {
	if curso.NotaMinima < 1 || curso.NotaMinima > 100 {
		return PorcentajeAprobacion
	}
	return curso.NotaMinima
}

func preguntasDeLeccion(idLeccion int, soloActivas bool) ([]models.QuizPregunta, error) {
	filtro := fmt.Sprintf("id_leccion:%d", idLeccion)
	if soloActivas {
		filtro += ",activo:true"
	}
	lista := []models.QuizPregunta{}
	err := helpers.ConsultarListaEducacion(fmt.Sprintf("%s/quiz_pregunta?query=%s&sortby=Orden,Id&order=asc&limit=-1", helpers.UrlCrudEducacion, filtro), &lista)
	return lista, err
}

func opcionesDePregunta(idPregunta int, soloActivas bool) ([]models.QuizOpcion, error) {
	filtro := fmt.Sprintf("id_pregunta:%d", idPregunta)
	if soloActivas {
		filtro += ",activo:true"
	}
	lista := []models.QuizOpcion{}
	err := helpers.ConsultarListaEducacion(fmt.Sprintf("%s/quiz_opcion?query=%s&sortby=Orden,Id&order=asc&limit=-1", helpers.UrlCrudEducacion, filtro), &lista)
	return lista, err
}

// Quiz devuelve las preguntas activas de una clase con sus opciones, sin la respuesta.
func Quiz(idLeccion int) (map[string]interface{}, error) {
	if _, err := buscarLeccionActiva(idLeccion); err != nil {
		return nil, err
	}
	preguntas, err := preguntasDeLeccion(idLeccion, true)
	if err != nil {
		return nil, err
	}
	lista := []map[string]interface{}{}
	for _, pregunta := range preguntas {
		opciones, err := opcionesDePregunta(pregunta.Id, true)
		if err != nil {
			return nil, err
		}
		textos := []map[string]interface{}{}
		for _, opcion := range opciones {
			textos = append(textos, map[string]interface{}{"id": opcion.Id, "texto": opcion.Texto})
		}
		lista = append(lista, map[string]interface{}{"id": pregunta.Id, "enunciado": pregunta.Enunciado, "opciones": textos})
	}
	return map[string]interface{}{
		"id_leccion":            idLeccion,
		"porcentaje_aprobacion": notaMinimaDe(idLeccion),
		"preguntas":             lista,
	}, nil
}

// ResponderQuiz califica las respuestas. Solo si aprueba marca la clase como completada.
func ResponderQuiz(idLeccion int, datos models.RespuestasQuiz) (map[string]interface{}, error) {
	if datos.IdUsuario == 0 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "Falta el id_usuario")
	}
	leccion, err := buscarLeccionActiva(idLeccion)
	if err != nil {
		return nil, err
	}
	preguntas, err := preguntasDeLeccion(idLeccion, true)
	if err != nil {
		return nil, err
	}
	if len(preguntas) == 0 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "Esta clase no tiene cuestionario")
	}

	elegida := map[int]int{}
	for _, respuesta := range datos.Respuestas {
		elegida[respuesta.IdPregunta] = respuesta.IdOpcion
	}

	aciertos := 0
	detalle := []map[string]interface{}{}
	for _, pregunta := range preguntas {
		opciones, err := opcionesDePregunta(pregunta.Id, true)
		if err != nil {
			return nil, err
		}
		acerto := false
		correcta := 0
		for _, opcion := range opciones {
			if opcion.EsCorrecta {
				correcta = opcion.Id
				if opcion.Id == elegida[pregunta.Id] {
					acerto = true
				}
			}
		}
		if acerto {
			aciertos++
		}
		// Se revela la correcta solo despues de calificar, para pintarla en verde
		detalle = append(detalle, map[string]interface{}{
			"id_pregunta":        pregunta.Id,
			"id_opcion_elegida":  elegida[pregunta.Id],
			"id_opcion_correcta": correcta,
			"acerto":             acerto,
			"explicacion":        pregunta.Explicacion,
		})
	}

	porcentaje := aciertos * 100 / len(preguntas)
	notaMinima := notaMinimaDe(idLeccion)
	resultado := map[string]interface{}{
		"aciertos":   aciertos,
		"total":      len(preguntas),
		"porcentaje": porcentaje,
		"aprobado":   porcentaje >= notaMinima,
		"detalle":    detalle,
	}
	if porcentaje >= notaMinima {
		avance, err := marcarLeccionEducacion(leccion, datos.IdUsuario)
		if err != nil {
			return nil, err
		}
		resultado["avance"] = avance
	}
	return resultado, nil
}

// ------------------------------------------------------------
// Editor del panel
// ------------------------------------------------------------

// leccionQuiz trae la clase y revisa que sea tipo quiz y que su curso siga activo.
func leccionQuiz(idLeccion int) (models.Leccion, error) {
	leccion, err := buscarLeccion(idLeccion)
	if err != nil {
		return leccion, err
	}
	if _, err := buscarCursoActivo(leccion.IdModulo.Id); err != nil {
		return leccion, err
	}
	if leccion.Tipo != "quiz" {
		return leccion, helpers.NuevoError(http.StatusBadRequest, "Solo las clases tipo quiz tienen preguntas")
	}
	return leccion, nil
}

// PreguntasAdmin trae todas las preguntas de una clase (tambien las retiradas) con sus opciones.
func PreguntasAdmin(idLeccion int) ([]models.PreguntaAdmin, error) {
	if _, err := leccionQuiz(idLeccion); err != nil {
		return nil, err
	}
	preguntas, err := preguntasDeLeccion(idLeccion, false)
	if err != nil {
		return nil, err
	}
	lista := []models.PreguntaAdmin{}
	for _, p := range preguntas {
		opciones, err := opcionesDePregunta(p.Id, false)
		if err != nil {
			return nil, err
		}
		datos := models.PreguntaAdmin{Id: p.Id, Enunciado: p.Enunciado, Explicacion: p.Explicacion, Orden: p.Orden, Activo: p.Activo, Opciones: []models.OpcionAdmin{}}
		for _, o := range opciones {
			datos.Opciones = append(datos.Opciones, models.OpcionAdmin{Id: o.Id, Texto: o.Texto, EsCorrecta: o.EsCorrecta, Orden: o.Orden, Activo: o.Activo})
		}
		lista = append(lista, datos)
	}
	return lista, nil
}

func buscarPregunta(id int) (models.QuizPregunta, error) {
	var pregunta models.QuizPregunta
	err := helpers.ConsultarUno(fmt.Sprintf("%s/quiz_pregunta/%d", helpers.UrlCrudEducacion, id), &pregunta, "La pregunta no existe")
	if err == nil && (pregunta.Id == 0 || pregunta.IdLeccion == nil) {
		err = helpers.NuevoError(http.StatusNotFound, "La pregunta no existe")
	}
	return pregunta, err
}

// validarPregunta limpia los textos y exige al menos dos opciones activas y una sola correcta.
func validarPregunta(datos *models.PreguntaAdmin) error {
	datos.Enunciado = strings.TrimSpace(datos.Enunciado)
	if datos.Enunciado == "" || utf8.RuneCountInString(datos.Enunciado) > 500 {
		return helpers.NuevoError(http.StatusBadRequest, "Escribe un enunciado de hasta 500 caracteres")
	}
	datos.Explicacion = strings.TrimSpace(datos.Explicacion)
	if utf8.RuneCountInString(datos.Explicacion) > 600 {
		return helpers.NuevoError(http.StatusBadRequest, "La explicación puede tener hasta 600 caracteres")
	}
	if datos.Orden < 1 {
		return helpers.NuevoError(http.StatusBadRequest, "El orden empieza en 1")
	}
	activas, correctas := 0, 0
	for i := range datos.Opciones {
		opcion := &datos.Opciones[i]
		opcion.Texto = strings.TrimSpace(opcion.Texto)
		if opcion.Texto == "" || utf8.RuneCountInString(opcion.Texto) > 300 {
			return helpers.NuevoError(http.StatusBadRequest, "Cada opción necesita un texto de hasta 300 caracteres")
		}
		if opcion.Orden < 1 {
			opcion.Orden = i + 1
		}
		if !opcion.Activo {
			opcion.EsCorrecta = false
			continue
		}
		activas++
		if opcion.EsCorrecta {
			correctas++
		}
	}
	if activas < 2 {
		return helpers.NuevoError(http.StatusBadRequest, "La pregunta necesita al menos dos opciones activas")
	}
	if correctas != 1 {
		return helpers.NuevoError(http.StatusBadRequest, "Marca exactamente una opción correcta")
	}
	return nil
}

// GuardarPreguntaAdmin crea (id = 0) o edita una pregunta junto con sus opciones.
// Las opciones con id se editan; las de id 0 se crean. Para retirar una opcion se manda con activo = false.
func GuardarPreguntaAdmin(idLeccion, id int, datos models.PreguntaAdmin) (map[string]int, error) {
	pregunta := models.QuizPregunta{IdLeccion: &models.Ref{Id: idLeccion}}
	if id != 0 {
		var err error
		if pregunta, err = buscarPregunta(id); err != nil {
			return nil, err
		}
		idLeccion = pregunta.IdLeccion.Id
	}
	if _, err := leccionQuiz(idLeccion); err != nil {
		return nil, err
	}
	if err := validarPregunta(&datos); err != nil {
		return nil, err
	}

	// Las opciones que ya existen deben ser de esta pregunta
	existentes := map[int]models.QuizOpcion{}
	if id != 0 {
		opciones, err := opcionesDePregunta(id, false)
		if err != nil {
			return nil, err
		}
		for _, o := range opciones {
			existentes[o.Id] = o
		}
		// Las opciones activas que no llegaron siguen contando: no pueden dejar dos correctas
		enviadas := map[int]bool{}
		for _, o := range datos.Opciones {
			enviadas[o.Id] = true
		}
		for _, o := range opciones {
			if !enviadas[o.Id] && o.Activo && o.EsCorrecta {
				return nil, helpers.NuevoError(http.StatusBadRequest, "Marca exactamente una opción correcta")
			}
		}
	}
	for _, o := range datos.Opciones {
		if _, existe := existentes[o.Id]; o.Id != 0 && !existe {
			return nil, helpers.NuevoError(http.StatusBadRequest, "Una de las opciones no es de esta pregunta")
		}
	}

	pregunta.Enunciado = datos.Enunciado
	pregunta.Explicacion = datos.Explicacion
	pregunta.Orden = datos.Orden
	pregunta.Activo = datos.Activo
	if id == 0 {
		pregunta.Activo = true
		if err := helpers.Crear(helpers.UrlCrudEducacion+"/quiz_pregunta", pregunta, &pregunta); err != nil {
			return nil, err
		}
	} else if err := guardar("quiz_pregunta", id, pregunta); err != nil {
		return nil, err
	}

	for _, datosOpcion := range datos.Opciones {
		opcion := models.QuizOpcion{IdPregunta: &models.Ref{Id: pregunta.Id}}
		if datosOpcion.Id != 0 {
			opcion = existentes[datosOpcion.Id]
			opcion.IdPregunta = &models.Ref{Id: pregunta.Id}
		}
		opcion.Texto = datosOpcion.Texto
		opcion.EsCorrecta = datosOpcion.EsCorrecta
		opcion.Orden = datosOpcion.Orden
		opcion.Activo = datosOpcion.Activo
		if err := guardar("quiz_opcion", opcion.Id, opcion); err != nil {
			return nil, err
		}
	}
	return map[string]int{"id": pregunta.Id}, nil
}

// RetirarPreguntaAdmin deja la pregunta inactiva (no sale en el cuestionario).
func RetirarPreguntaAdmin(id int) (map[string]int, error) {
	pregunta, err := buscarPregunta(id)
	if err != nil {
		return nil, err
	}
	if _, err := leccionQuiz(pregunta.IdLeccion.Id); err != nil {
		return nil, err
	}
	pregunta.Activo = false
	return map[string]int{"id": id}, guardar("quiz_pregunta", id, pregunta)
}
