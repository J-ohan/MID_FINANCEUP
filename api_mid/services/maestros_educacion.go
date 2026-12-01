package services

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// MAESTROS DE EDUCACION (solo panel: el filtro ya revisa el permiso)
// Escuelas e instructores: listar, crear, editar y retirar.
// Retirar no borra: deja activo = false. Reactivar es editar con activo = true.
// ============================================================

// Un slug valido: minusculas, numeros y guiones sueltos ("finanzas-personales").
var formatoSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ------------------------------------------------------------
// Escuelas
// ------------------------------------------------------------

// EscuelasAdmin trae todas las escuelas (activas y retiradas) con cuantos cursos activos tienen.
func EscuelasAdmin() ([]models.EscuelaAdmin, error) {
	var escuelas []models.Escuela
	if err := helpers.ConsultarListaEducacion(helpers.UrlCrudEducacion+"/escuela?sortby=Orden,Id&order=asc&limit=-1", &escuelas); err != nil {
		return nil, err
	}
	var cursos []models.ModuloEducativo
	if err := helpers.ConsultarListaEducacion(helpers.UrlCrudEducacion+"/modulo_educativo?query=activo:true&limit=-1", &cursos); err != nil {
		return nil, err
	}
	porEscuela := map[int]int{}
	for _, curso := range cursos {
		if curso.IdEscuela != nil {
			porEscuela[curso.IdEscuela.Id]++
		}
	}
	lista := []models.EscuelaAdmin{}
	for _, e := range escuelas {
		lista = append(lista, models.EscuelaAdmin{
			Id: e.Id, Nombre: e.Nombre, Descripcion: e.Descripcion, Slug: e.Slug,
			Orden: e.Orden, Activo: e.Activo, CursosActivos: porEscuela[e.Id],
		})
	}
	return lista, nil
}

func buscarEscuela(id int) (models.Escuela, error) {
	var escuela models.Escuela
	err := helpers.ConsultarUno(fmt.Sprintf("%s/escuela/%d", helpers.UrlCrudEducacion, id), &escuela, "La escuela no existe")
	if err == nil && escuela.Id == 0 {
		err = helpers.NuevoError(http.StatusNotFound, "La escuela no existe")
	}
	return escuela, err
}

// cursosActivosDeEscuela cuenta los cursos activos de una escuela (basta saber si hay alguno).
func cursosActivosDeEscuela(id int) (int, error) {
	var cursos []models.ModuloEducativo
	err := helpers.ConsultarListaEducacion(fmt.Sprintf("%s/modulo_educativo?query=id_escuela:%d,activo:true&limit=-1", helpers.UrlCrudEducacion, id), &cursos)
	return len(cursos), err
}

// errorEscuelaConCursos es el mensaje cuando se intenta retirar una escuela con cursos activos.
func errorEscuelaConCursos(cuantos int) error {
	palabra := "cursos activos"
	if cuantos == 1 {
		palabra = "curso activo"
	}
	return helpers.NuevoError(http.StatusConflict, fmt.Sprintf("No se puede retirar la escuela: tiene %d %s. Retira esos cursos o cámbialos de escuela primero.", cuantos, palabra))
}

// GuardarEscuelaAdmin crea (id = 0) o edita una escuela.
func GuardarEscuelaAdmin(id int, datos models.EscuelaAdmin) (map[string]interface{}, error) {
	escuela := models.Escuela{Activo: true}
	if id != 0 {
		var err error
		if escuela, err = buscarEscuela(id); err != nil {
			return nil, err
		}
	}

	datos.Nombre = strings.TrimSpace(datos.Nombre)
	datos.Descripcion = strings.TrimSpace(datos.Descripcion)
	datos.Slug = strings.ToLower(strings.TrimSpace(datos.Slug))

	if n := utf8.RuneCountInString(datos.Nombre); n < 3 || n > 100 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El nombre debe tener entre 3 y 100 caracteres")
	}
	if datos.Orden < 1 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El orden empieza en 1")
	}

	// Slug: si no lo escriben se arma con el nombre; si lo escriben se revisa que no lo use otra escuela
	if datos.Slug == "" {
		if id == 0 {
			datos.Slug = slugDisponible(datos.Nombre, helpers.UrlCrudEducacion+"/escuela")
		} else {
			datos.Slug = escuela.Slug
		}
	} else if datos.Slug != escuela.Slug {
		if len(datos.Slug) > 60 || !formatoSlug.MatchString(datos.Slug) {
			return nil, helpers.NuevoError(http.StatusBadRequest, "El slug solo lleva minúsculas, números y guiones (máximo 60)")
		}
		var iguales []models.Escuela
		if err := helpers.ConsultarListaEducacion(helpers.UrlCrudEducacion+"/escuela?query=slug:"+url.QueryEscape(datos.Slug)+"&limit=1", &iguales); err != nil {
			return nil, err
		}
		if len(iguales) > 0 {
			return nil, helpers.NuevoError(http.StatusConflict, "Ya hay una escuela con ese slug")
		}
	}

	// Pasar a retirada por aqui tambien exige que no tenga cursos activos
	if id != 0 && escuela.Activo && !datos.Activo {
		cuantos, err := cursosActivosDeEscuela(id)
		if err != nil {
			return nil, err
		}
		if cuantos > 0 {
			return nil, errorEscuelaConCursos(cuantos)
		}
	}

	escuela.Nombre = datos.Nombre
	escuela.Descripcion = datos.Descripcion
	escuela.Slug = datos.Slug
	escuela.Orden = datos.Orden
	if id != 0 {
		escuela.Activo = datos.Activo
	}

	if id == 0 {
		if err := helpers.Crear(helpers.UrlCrudEducacion+"/escuela", escuela, &escuela); err != nil {
			return nil, err
		}
		return map[string]interface{}{"mensaje": "Escuela creada", "id": escuela.Id, "slug": escuela.Slug}, nil
	}
	if err := guardar("escuela", id, escuela); err != nil {
		return nil, err
	}
	return map[string]interface{}{"mensaje": "Escuela actualizada", "id": id, "slug": escuela.Slug}, nil
}

// RetirarEscuelaAdmin deja la escuela inactiva si no tiene cursos activos.
func RetirarEscuelaAdmin(id int) (map[string]interface{}, error) {
	escuela, err := buscarEscuela(id)
	if err != nil {
		return nil, err
	}
	cuantos, err := cursosActivosDeEscuela(id)
	if err != nil {
		return nil, err
	}
	if cuantos > 0 {
		return nil, errorEscuelaConCursos(cuantos)
	}
	escuela.Activo = false
	if err := guardar("escuela", id, escuela); err != nil {
		return nil, err
	}
	return map[string]interface{}{"mensaje": "Escuela retirada", "id": id}, nil
}

// ------------------------------------------------------------
// Instructores
// ------------------------------------------------------------

// InstructoresAdmin trae todos los instructores (activos y retirados).
func InstructoresAdmin() ([]models.InstructorAdmin, error) {
	var instructores []models.Instructor
	if err := helpers.ConsultarListaEducacion(helpers.UrlCrudEducacion+"/instructor?sortby=Nombre&order=asc&limit=-1", &instructores); err != nil {
		return nil, err
	}
	lista := []models.InstructorAdmin{}
	for _, i := range instructores {
		lista = append(lista, models.InstructorAdmin{Id: i.Id, Nombre: i.Nombre, Cargo: i.Cargo, Iniciales: i.Iniciales, Activo: i.Activo})
	}
	return lista, nil
}

func buscarInstructor(id int) (models.Instructor, error) {
	var instructor models.Instructor
	err := helpers.ConsultarUno(fmt.Sprintf("%s/instructor/%d", helpers.UrlCrudEducacion, id), &instructor, "El instructor no existe")
	if err == nil && instructor.Id == 0 {
		err = helpers.NuevoError(http.StatusNotFound, "El instructor no existe")
	}
	return instructor, err
}

// inicialesEducacion arma las iniciales con las dos primeras palabras: "María Elena Ruiz" -> "ME".
func inicialesEducacion(nombre string) string {
	iniciales := ""
	for _, palabra := range strings.Fields(nombre) {
		letra, _ := utf8.DecodeRuneInString(palabra)
		iniciales += string(unicode.ToUpper(letra))
		if utf8.RuneCountInString(iniciales) == 2 {
			break
		}
	}
	return iniciales
}

// GuardarInstructorAdmin crea (id = 0) o edita un instructor.
func GuardarInstructorAdmin(id int, datos models.InstructorAdmin) (map[string]interface{}, error) {
	instructor := models.Instructor{Activo: true}
	if id != 0 {
		var err error
		if instructor, err = buscarInstructor(id); err != nil {
			return nil, err
		}
	}

	datos.Nombre = strings.TrimSpace(datos.Nombre)
	datos.Cargo = strings.TrimSpace(datos.Cargo)
	datos.Iniciales = strings.ToUpper(strings.TrimSpace(datos.Iniciales))
	if datos.Iniciales == "" {
		datos.Iniciales = inicialesEducacion(datos.Nombre)
	}

	if n := utf8.RuneCountInString(datos.Nombre); n < 3 || n > 150 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El nombre debe tener entre 3 y 150 caracteres")
	}
	if utf8.RuneCountInString(datos.Cargo) > 150 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El cargo admite máximo 150 caracteres")
	}
	if utf8.RuneCountInString(datos.Iniciales) > 5 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "Las iniciales admiten máximo 5 letras")
	}

	instructor.Nombre = datos.Nombre
	instructor.Cargo = datos.Cargo
	instructor.Iniciales = datos.Iniciales
	if id != 0 {
		instructor.Activo = datos.Activo
	}

	if id == 0 {
		if err := helpers.Crear(helpers.UrlCrudEducacion+"/instructor", instructor, &instructor); err != nil {
			return nil, err
		}
		return map[string]interface{}{"mensaje": "Instructor creado", "id": instructor.Id}, nil
	}
	if err := guardar("instructor", id, instructor); err != nil {
		return nil, err
	}
	return map[string]interface{}{"mensaje": "Instructor actualizado", "id": id}, nil
}

// RetirarInstructorAdmin deja al instructor inactivo. Sus cursos lo conservan,
// pero no se puede elegir en cursos nuevos.
func RetirarInstructorAdmin(id int) (map[string]interface{}, error) {
	instructor, err := buscarInstructor(id)
	if err != nil {
		return nil, err
	}
	instructor.Activo = false
	if err := guardar("instructor", id, instructor); err != nil {
		return nil, err
	}
	return map[string]interface{}{"mensaje": "Instructor retirado", "id": id}, nil
}
