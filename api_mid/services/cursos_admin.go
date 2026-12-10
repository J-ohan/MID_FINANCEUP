package services

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// ADMINISTRAR CURSOS (solo admin: el filtro ya lo revisa)
// Crear, editar y retirar cursos (tabla modulo_educativo).
// Retirar no borra: deja el curso con activo = false para no
// perder el avance ni los certificados de los usuarios.
// ============================================================

// Valores que acepta la tabla (ver los CHECK en sql/02_crear_tablas.sql)
var nivelesCurso = map[string]bool{"basico": true, "intermedio": true, "avanzado": true}
var formatosCurso = map[string]bool{"video": true, "articulo": true, "quiz": true}
var categoriasCurso = map[string]bool{"fundamentos": true, "credito": true, "ahorro": true, "deuda": true, "fraude": true}

// CrearCurso guarda un curso nuevo dentro de una escuela.
func CrearCurso(datos models.DatosCursoAdmin) (map[string]interface{}, error) {

	if err := validarCurso(&datos); err != nil {
		return nil, err
	}

	curso := models.ModuloEducativo{
		Slug:   slugDisponible(datos.Titulo, helpers.UrlCrudEducacion+"/modulo_educativo"),
		Activo: true,
	}
	pasarDatosCurso(&curso, datos)

	var creado models.ModuloEducativo
	if err := helpers.Crear(helpers.UrlCrudEducacion+"/modulo_educativo", curso, &creado); err != nil {
		return nil, err
	}

	// Avisar por correo a los usuarios (en segundo plano: el admin no espera)
	curso.Id = creado.Id
	go AvisarCursoNuevo(curso)

	return map[string]interface{}{"mensaje": "Curso creado", "id": creado.Id}, nil
}

// EditarCurso cambia los datos de un curso que ya existe.
func EditarCurso(id int, datos models.DatosCursoAdmin) (map[string]interface{}, error) {

	curso, err := buscarCursoActivo(id)
	if err != nil {
		return nil, err
	}

	if err := validarCurso(&datos); err != nil {
		return nil, err
	}

	pasarDatosCurso(&curso, datos)

	// El CRUD reemplaza el registro: se manda el curso completo
	if err := helpers.Actualizar(fmt.Sprintf("%s/modulo_educativo/%d", helpers.UrlCrudEducacion, id), curso); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Curso actualizado", "id": id}, nil
}

// RetirarCurso quita el curso del catalogo (activo = false).
func RetirarCurso(id int) (map[string]interface{}, error) {

	curso, err := buscarCursoActivo(id)
	if err != nil {
		return nil, err
	}

	curso.Activo = false

	if err := helpers.Actualizar(fmt.Sprintf("%s/modulo_educativo/%d", helpers.UrlCrudEducacion, id), curso); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Curso retirado", "id": id}, nil
}

// ReactivarCurso vuelve a poner un curso retirado en el catalogo.
func ReactivarCurso(id int) (map[string]interface{}, error) {

	curso, err := buscarCurso(id)
	if err != nil {
		return nil, err
	}

	if curso.Activo {
		return nil, helpers.NuevoError(http.StatusConflict, "El curso ya esta activo")
	}

	curso.Activo = true

	if err := helpers.Actualizar(fmt.Sprintf("%s/modulo_educativo/%d", helpers.UrlCrudEducacion, id), curso); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Curso reactivado", "id": id}, nil
}

// CursosRetirados lista los cursos con activo = false para poder reactivarlos.
func CursosRetirados() ([]map[string]interface{}, error) {

	var cursos []models.ModuloEducativo
	if err := helpers.ConsultarListaEducacion(helpers.UrlCrudEducacion+"/modulo_educativo?query=activo:false&sortby=Titulo&order=asc&limit=-1", &cursos); err != nil {
		return nil, err
	}

	lista := []map[string]interface{}{}
	for _, curso := range cursos {
		lista = append(lista, map[string]interface{}{"id": curso.Id, "titulo": curso.Titulo, "categoria": curso.Categoria, "formato": curso.Formato})
	}

	return lista, nil
}

// buscarCursoActivo trae el curso o responde 404 si no existe o ya se retiro.
func buscarCursoActivo(id int) (models.ModuloEducativo, error) {

	curso, err := buscarCurso(id)
	if err != nil {
		return curso, err
	}

	if !curso.Activo {
		return curso, helpers.NuevoError(http.StatusNotFound, "El curso no existe")
	}

	return curso, nil
}

var portadaLocal = regexp.MustCompile(`^/?assets/([\w-]+/)*[\w.-]+\.(?i:webp|png|jpe?g|svg|gif|avif)$`)

// validarCurso limpia los textos, revisa los valores fijos y que la escuela exista.
// validarNotaMinima acepta un entero de 1 a 100; nil deja la nota actual.
func validarNotaMinima(nota *int) error {
	if nota != nil && (*nota < 1 || *nota > 100) {
		return helpers.NuevoError(400, "La nota mínima debe estar entre 1 y 100")
	}
	return nil
}

func validarCurso(datos *models.DatosCursoAdmin) error {
	if err := validarNotaMinima(datos.NotaMinima); err != nil {
		return err
	}

	datos.Contenido = strings.TrimSpace(datos.Contenido)
	if datos.Contenido == "" {
		return helpers.NuevoError(400, "Escribe el contenido del curso")
	}
	if datos.UrlThumbnail != nil {
		ruta := strings.TrimSpace(*datos.UrlThumbnail)
		if utf8.RuneCountInString(ruta) > 500 {
			return helpers.NuevoError(400, "La portada puede tener hasta 500 caracteres")
		}
		if ruta != "" && !portadaLocal.MatchString(ruta) {
			u, err := url.ParseRequestURI(ruta)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || strings.ContainsAny(ruta, " \t\r\n\\") {
				return helpers.NuevoError(400, "Usa una imagen de assets/ o un enlace http:// o https:// para la portada")
			}
		}
	}
	datos.Titulo = strings.TrimSpace(datos.Titulo)
	datos.Descripcion = strings.TrimSpace(datos.Descripcion)
	datos.Duracion = strings.TrimSpace(datos.Duracion)
	datos.Categoria = strings.ToLower(strings.TrimSpace(datos.Categoria))
	datos.Nivel = strings.ToLower(strings.TrimSpace(datos.Nivel))
	datos.Formato = strings.ToLower(strings.TrimSpace(datos.Formato))

	if utf8.RuneCountInString(datos.Titulo) < 3 {
		return helpers.NuevoError(http.StatusBadRequest, "El titulo debe tener minimo 3 letras")
	}

	if !nivelesCurso[datos.Nivel] {
		return helpers.NuevoError(http.StatusBadRequest, "El nivel debe ser basico, intermedio o avanzado")
	}

	if !formatosCurso[datos.Formato] {
		return helpers.NuevoError(http.StatusBadRequest, "El formato debe ser video, articulo o quiz")
	}

	if !categoriasCurso[datos.Categoria] {
		return helpers.NuevoError(http.StatusBadRequest, "La categoria debe ser fundamentos, credito, ahorro, deuda o fraude")
	}

	if datos.IdInstructor != nil && *datos.IdInstructor != 0 {
		var instructor models.Instructor
		if err := helpers.ConsultarUno(fmt.Sprintf("%s/instructor/%d", helpers.UrlCrudEducacion, *datos.IdInstructor), &instructor, "Instructor no encontrado"); err != nil {
			return err
		}
		if !instructor.Activo {
			return helpers.NuevoError(400, "El instructor está retirado")
		}
	}
	var escuela models.Escuela
	if err := helpers.ConsultarUno(fmt.Sprintf("%s/escuela/%d", helpers.UrlCrudEducacion, datos.IdEscuela), &escuela, "La escuela no existe"); err != nil {
		return err
	}

	if escuela.Id == 0 {
		return helpers.NuevoError(http.StatusNotFound, "La escuela no existe")
	}

	return nil
}

// pasarDatosCurso copia lo que llena el admin en el curso.
func pasarDatosCurso(curso *models.ModuloEducativo, datos models.DatosCursoAdmin) {
	curso.IdEscuela = &models.Ref{Id: datos.IdEscuela}
	if datos.IdInstructor != nil {
		curso.IdInstructor = nil
		if *datos.IdInstructor > 0 {
			curso.IdInstructor = &models.Ref{Id: *datos.IdInstructor}
		}
	}
	if datos.UrlThumbnail != nil {
		curso.UrlThumbnail = strings.TrimSpace(*datos.UrlThumbnail)
	}
	if datos.OtorgaCertificado != nil {
		curso.OtorgaCertificado = *datos.OtorgaCertificado
	}
	curso.Contenido = &datos.Contenido
	curso.Titulo = datos.Titulo
	curso.Descripcion = datos.Descripcion
	curso.Categoria = datos.Categoria
	curso.Nivel = datos.Nivel
	curso.Formato = datos.Formato
	curso.Duracion = datos.Duracion
	if datos.NotaMinima != nil {
		curso.NotaMinima = *datos.NotaMinima
	} else if curso.NotaMinima == 0 {
		curso.NotaMinima = PorcentajeAprobacion
	}
}

func InstructoresActivos() ([]models.Instructor, error) {
	lista := []models.Instructor{}
	err := helpers.ConsultarListaEducacion(helpers.UrlCrudEducacion+"/instructor?query=activo:true&sortby=Nombre&order=asc&limit=-1", &lista)
	return lista, err
}

func LeccionesAdmin(idCurso int) ([]models.LeccionAdmin, error) {
	if _, err := buscarCursoActivo(idCurso); err != nil {
		return nil, err
	}
	var lecciones []models.Leccion
	if err := helpers.ConsultarListaEducacion(fmt.Sprintf("%s/leccion?query=id_modulo:%d&sortby=NumeroLeccion,Id&order=asc&limit=-1", helpers.UrlCrudEducacion, idCurso), &lecciones); err != nil {
		return nil, err
	}
	lista := []models.LeccionAdmin{}
	for _, leccion := range lecciones {
		datos := models.LeccionAdmin{
			Id: leccion.Id, Titulo: leccion.Titulo, Tipo: leccion.Tipo,
			Resumen: leccion.Descripcion, UrlVideo: leccion.UrlVideo,
			Minutos: leccion.DuracionMinutos, Orden: leccion.NumeroLeccion, Activo: leccion.Activo,
		}
		if leccion.IdContenido != nil {
			var contenido models.Contenido
			if err := helpers.ConsultarUno(fmt.Sprintf("%s/contenido/%d", helpers.UrlCrudEducacion, leccion.IdContenido.Id), &contenido, "Contenido no disponible"); err != nil {
				return nil, err
			}
			datos.IdContenido = contenido.Id
			datos.Cuerpo = contenido.Descripcion
			if datos.UrlVideo == "" {
				datos.UrlVideo = contenido.UrlVideo
			}
		}
		lista = append(lista, datos)
	}
	return lista, nil
}

func buscarLeccion(id int) (models.Leccion, error) {
	var leccion models.Leccion
	err := helpers.ConsultarUno(fmt.Sprintf("%s/leccion/%d", helpers.UrlCrudEducacion, id), &leccion, "No se encontró la lección")
	if err == nil && leccion.IdModulo == nil {
		err = helpers.NuevoError(404, "No se encontró el curso de la lección")
	}
	return leccion, err
}

func GuardarLeccionAdmin(idCurso, id int, datos models.LeccionAdmin) (map[string]int, error) {
	leccion := models.Leccion{IdModulo: &models.Ref{Id: idCurso}}
	if id != 0 {
		var err error
		leccion, err = buscarLeccion(id)
		if err != nil {
			return nil, err
		}
		idCurso = leccion.IdModulo.Id
	}
	if _, err := buscarCursoActivo(idCurso); err != nil {
		return nil, err
	}
	leccion.Titulo = strings.TrimSpace(datos.Titulo)
	if leccion.Titulo == "" || utf8.RuneCountInString(leccion.Titulo) > 200 {
		return nil, helpers.NuevoError(400, "Escribe un título de hasta 200 caracteres")
	}
	if datos.Tipo != "video" && datos.Tipo != "lectura" && datos.Tipo != "video_lectura" && datos.Tipo != "quiz" {
		return nil, helpers.NuevoError(400, "El tipo debe ser video, lectura, video_lectura o quiz")
	}
	if datos.Minutos < 0 || datos.Orden < 1 {
		return nil, helpers.NuevoError(400, "Los minutos deben ser cero o más y el orden empieza en uno")
	}

	leccion.Tipo = datos.Tipo
	leccion.Descripcion = datos.Resumen
	leccion.UrlVideo = strings.TrimSpace(datos.UrlVideo)
	if (leccion.Tipo == "video" || leccion.Tipo == "video_lectura") && leccion.UrlVideo == "" {
		return nil, helpers.NuevoError(400, "Indica la URL del video de la lección")
	}
	if leccion.Tipo == "video_lectura" && strings.TrimSpace(datos.Cuerpo) == "" {
		return nil, helpers.NuevoError(400, "Escribe el artículo de la lección")
	}
	leccion.NumeroLeccion = datos.Orden
	leccion.DuracionMinutos = datos.Minutos
	leccion.Activo = datos.Activo
	if id == 0 {
		leccion.Slug = slugDisponible(fmt.Sprintf("curso-%d-clase-%d", idCurso, datos.Orden), helpers.UrlCrudEducacion+"/leccion")
	}
	registro := struct {
		models.Leccion
		Cuerpo string
	}{leccion, datos.Cuerpo}
	if id == 0 {
		if err := helpers.Crear(helpers.UrlCrudEducacion+"/leccion", registro, &leccion); err != nil {
			return nil, err
		}
	} else if err := helpers.Actualizar(fmt.Sprintf("%s/leccion/%d", helpers.UrlCrudEducacion, id), registro); err != nil {
		return nil, err
	}
	return map[string]int{"id": leccion.Id}, nil
}

func RetirarLeccionAdmin(id int) (map[string]int, error) {
	leccion, err := buscarLeccion(id)
	if err != nil {
		return nil, err
	}
	if _, err := buscarCursoActivo(leccion.IdModulo.Id); err != nil {
		return nil, err
	}
	leccion.Activo = false
	return map[string]int{"id": id}, guardar("leccion", id, leccion)
}

func DetallesAdmin(idCurso int) ([]models.DetalleAdmin, error) {
	if _, err := buscarCursoActivo(idCurso); err != nil {
		return nil, err
	}
	var filas []models.ModuloDetalle
	if err := helpers.ConsultarListaEducacion(fmt.Sprintf("%s/modulo_detalle?query=id_modulo:%d&sortby=Orden,Id&order=asc&limit=-1", helpers.UrlCrudEducacion, idCurso), &filas); err != nil {
		return nil, err
	}
	lista := []models.DetalleAdmin{}
	for _, detalle := range filas {
		lista = append(lista, models.DetalleAdmin{Id: detalle.Id, Tipo: detalle.Tipo, Texto: detalle.Texto, Orden: detalle.Orden, Activo: detalle.Activo})
	}
	return lista, nil
}

func buscarDetalle(id int) (models.ModuloDetalle, error) {
	var detalle models.ModuloDetalle
	err := helpers.ConsultarUno(fmt.Sprintf("%s/modulo_detalle/%d", helpers.UrlCrudEducacion, id), &detalle, "El detalle no existe")
	if err == nil && detalle.IdModulo == nil {
		err = helpers.NuevoError(404, "El detalle no tiene curso")
	}
	return detalle, err
}

func GuardarDetalleAdmin(idCurso, id int, datos models.DetalleAdmin) (map[string]int, error) {
	detalle := models.ModuloDetalle{IdModulo: &models.Ref{Id: idCurso}}
	if id != 0 {
		var err error
		detalle, err = buscarDetalle(id)
		if err != nil {
			return nil, err
		}
		idCurso = detalle.IdModulo.Id
	}
	if _, err := buscarCursoActivo(idCurso); err != nil {
		return nil, err
	}
	detalle.Texto = strings.TrimSpace(datos.Texto)
	if detalle.Texto == "" || utf8.RuneCountInString(detalle.Texto) > 255 || datos.Orden < 1 || (datos.Tipo != "aprendizaje" && datos.Tipo != "requisito") {
		return nil, helpers.NuevoError(400, "Revisa el texto, el tipo y el orden del detalle")
	}
	detalle.Orden = datos.Orden
	detalle.Tipo = datos.Tipo
	detalle.Activo = datos.Activo
	if id == 0 {
		if err := helpers.Crear(helpers.UrlCrudEducacion+"/modulo_detalle", detalle, &detalle); err != nil {
			return nil, err
		}
	} else if err := guardar("modulo_detalle", id, detalle); err != nil {
		return nil, err
	}
	return map[string]int{"id": detalle.Id}, nil
}

func RetirarDetalleAdmin(id int) (map[string]int, error) {
	detalle, err := buscarDetalle(id)
	if err != nil {
		return nil, err
	}
	if _, err := buscarCursoActivo(detalle.IdModulo.Id); err != nil {
		return nil, err
	}
	detalle.Activo = false
	return map[string]int{"id": id}, guardar("modulo_detalle", id, detalle)
}
