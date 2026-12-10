package models

import "time"

// ------------------------------------------------------------
// Tablas de crud_educacion (como llegan del CRUD)
// ------------------------------------------------------------

type Escuela struct {
	Id          int    `json:"Id"`
	Slug        string `json:"Slug"`
	Nombre      string `json:"Nombre"`
	Descripcion string `json:"Descripcion"`
	Orden       int    `json:"Orden"`
<<<<<<< HEAD
<<<<<<< HEAD
}

type Instructor struct {
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	Activo      bool   `json:"Activo"`
}

type Instructor struct {
	Activo    bool
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	Id        int    `json:"Id"`
	Nombre    string `json:"Nombre"`
	Cargo     string `json:"Cargo"`
	Iniciales string `json:"Iniciales"`
}

type ModuloEducativo struct {
	Id                int       `json:"Id"`
	IdEscuela         *Ref      `json:"IdEscuela"`
	IdInstructor      *Ref      `json:"IdInstructor"`
	Slug              string    `json:"Slug"`
	Titulo            string    `json:"Titulo"`
	Descripcion       string    `json:"Descripcion"`
	Nivel             string    `json:"Nivel"`
	Categoria         string    `json:"Categoria"`
	Formato           string    `json:"Formato"`
	Duracion          string    `json:"Duracion"`
	ResumenLecciones  string    `json:"ResumenLecciones"`
	OtorgaCertificado bool      `json:"OtorgaCertificado"`
	NotaMinima        int       `json:"NotaMinima"`
	Estudiantes       int       `json:"Estudiantes"`
	Calificacion      float64   `json:"Calificacion"`
	UrlThumbnail      string    `json:"UrlThumbnail"`
<<<<<<< HEAD
<<<<<<< HEAD
	FechaModificacion time.Time `json:"FechaModificacion"`
}

type ModuloDetalle struct {
	Id    int    `json:"Id"`
	Tipo  string `json:"Tipo"`
	Texto string `json:"Texto"`
}

type Leccion struct {
=======
	Contenido         string    `json:"Contenido"`
=======
	Contenido         *string   `json:"Contenido"`
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	Activo            bool      `json:"Activo"`
	FechaModificacion time.Time `json:"FechaModificacion"`
}

// DatosCursoAdmin es lo que manda el admin al crear o editar un curso.
type DatosCursoAdmin struct {
	Contenido         string  `json:"contenido"`
	IdInstructor      *int    `json:"id_instructor"`
	UrlThumbnail      *string `json:"url_thumbnail"`
	OtorgaCertificado *bool   `json:"otorga_certificado"`
	IdEscuela         int     `json:"id_escuela"`
	Titulo            string  `json:"titulo"`
	Descripcion       string  `json:"descripcion"`
	Categoria         string  `json:"categoria"`
	Nivel             string  `json:"nivel"`
	Formato           string  `json:"formato"`
	Duracion          string  `json:"duracion"`
	NotaMinima        *int    `json:"nota_minima"`
}

type ModuloDetalle struct {
	Orden    int
	Activo   bool
	IdModulo *Ref
	Id       int    `json:"Id"`
	Tipo     string `json:"Tipo"`
	Texto    string `json:"Texto"`
}

type Leccion struct {
	Activo          bool
	Slug            string
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	Id              int    `json:"Id"`
	IdModulo        *Ref   `json:"IdModulo"`
	IdContenido     *Ref   `json:"IdContenido"`
	Titulo          string `json:"Titulo"`
	Tipo            string `json:"Tipo"`
	Descripcion     string `json:"Descripcion"`
	DuracionMinutos int    `json:"DuracionMinutos"`
	UrlVideo        string `json:"UrlVideo"`
	NumeroLeccion   int    `json:"NumeroLeccion"`
}

type Contenido struct {
	Id          int    `json:"Id"`
	Titulo      string `json:"Titulo"`
	Descripcion string `json:"Descripcion"`
	UrlVideo    string `json:"UrlVideo"`
}

type ProgresoEducativo struct {
	Id                   int       `json:"Id"`
	IdUsuario            int       `json:"IdUsuario"`
	IdModulo             *Ref      `json:"IdModulo"`
	PorcentajeCompletado int       `json:"PorcentajeCompletado"`
	FechaCompletado      time.Time `json:"FechaCompletado"`
	Calificacion         int       `json:"Calificacion"`
	Activo               bool      `json:"Activo"`
}

type ProgresoLeccion struct {
	Id              int       `json:"Id"`
	IdUsuario       int       `json:"IdUsuario"`
	IdLeccion       *Ref      `json:"IdLeccion"`
	Completado      bool      `json:"Completado"`
	FechaCompletado time.Time `json:"FechaCompletado"`
	Activo          bool      `json:"Activo"`
}

type Certificado struct {
	Id                 int       `json:"Id"`
	IdUsuario          int       `json:"IdUsuario"`
	IdModulo           *Ref      `json:"IdModulo"`
	CodigoVerificacion string    `json:"CodigoVerificacion"`
	FechaEmision       time.Time `json:"FechaEmision"`
	Activo             bool      `json:"Activo"`
}

// ------------------------------------------------------------
// Datos que manda la pagina
// ------------------------------------------------------------

type DatosUsuarioCurso struct {
	IdUsuario int `json:"id_usuario"`
	IdModulo  int `json:"id_modulo"`
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

type LeccionAdmin struct {
	Id          int    `json:"id"`
	IdContenido int    `json:"id_contenido"`
	Titulo      string `json:"titulo"`
	Tipo        string `json:"tipo"`
	Resumen     string `json:"resumen"`
	Cuerpo      string `json:"cuerpo"`
	UrlVideo    string `json:"url_video"`
	Minutos     int    `json:"minutos"`
	Orden       int    `json:"orden"`
	Activo      bool   `json:"activo"`
}
type DetalleAdmin struct {
	Id     int    `json:"id"`
	Tipo   string `json:"tipo"`
	Texto  string `json:"texto"`
	Orden  int    `json:"orden"`
	Activo bool   `json:"activo"`
}

// ------------------------------------------------------------
// Maestros del panel: escuelas e instructores
// ------------------------------------------------------------

// EscuelaAdmin es lo que manda y recibe el panel para una escuela.
type EscuelaAdmin struct {
	Id            int    `json:"id"`
	Nombre        string `json:"nombre"`
	Descripcion   string `json:"descripcion"`
	Slug          string `json:"slug"`
	Orden         int    `json:"orden"`
	Activo        bool   `json:"activo"`
	CursosActivos int    `json:"cursos_activos"`
}

// InstructorAdmin es lo que manda y recibe el panel para un instructor.
type InstructorAdmin struct {
	Id        int    `json:"id"`
	Nombre    string `json:"nombre"`
	Cargo     string `json:"cargo"`
	Iniciales string `json:"iniciales"`
	Activo    bool   `json:"activo"`
}

// ------------------------------------------------------------
// Cuestionarios de las clases tipo quiz
// ------------------------------------------------------------

type QuizPregunta struct {
	Id        int    `json:"Id"`
	IdLeccion *Ref   `json:"IdLeccion"`
	Enunciado string `json:"Enunciado"`
	// Explicacion se muestra al calificar; el cliente no la recibe antes de enviar.
	Explicacion string `json:"Explicacion"`
	Orden       int    `json:"Orden"`
	Activo      bool   `json:"Activo"`
}

type QuizOpcion struct {
	Id         int    `json:"Id"`
	IdPregunta *Ref   `json:"IdPregunta"`
	Texto      string `json:"Texto"`
	EsCorrecta bool   `json:"EsCorrecta"`
	Orden      int    `json:"Orden"`
	Activo     bool   `json:"Activo"`
}

// OpcionAdmin y PreguntaAdmin son como el panel edita una pregunta con sus opciones.
type OpcionAdmin struct {
	Id         int    `json:"id"`
	Texto      string `json:"texto"`
	EsCorrecta bool   `json:"es_correcta"`
	Orden      int    `json:"orden"`
	Activo     bool   `json:"activo"`
}

type PreguntaAdmin struct {
	Id          int           `json:"id"`
	Enunciado   string        `json:"enunciado"`
	Explicacion string        `json:"explicacion"`
	Orden       int           `json:"orden"`
	Activo      bool          `json:"activo"`
	Opciones    []OpcionAdmin `json:"opciones"`
}

// RespuestasQuiz es lo que manda la clase al responder el cuestionario.
type RespuestasQuiz struct {
	IdUsuario  int `json:"id_usuario"`
	Respuestas []struct {
		IdPregunta int `json:"id_pregunta"`
		IdOpcion   int `json:"id_opcion"`
	} `json:"respuestas"`
}

// ------------------------------------------------------------
// Textos editables de la pagina de Educacion
// ------------------------------------------------------------

type TextoPaginaEducacion struct {
	Id                int       `json:"Id"`
	Clave             string    `json:"Clave"`
	Valor             string    `json:"Valor"`
	Descripcion       string    `json:"Descripcion"`
	FechaModificacion time.Time `json:"FechaModificacion"`
}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
