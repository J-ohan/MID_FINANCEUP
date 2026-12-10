package models

import "time"

// ------------------------------------------------------------
// Tablas de crud_negocio (como llegan del CRUD)
// ------------------------------------------------------------

<<<<<<< HEAD
<<<<<<< HEAD
type Banco struct {
	Id          int    `json:"Id"`
	NombreBanco string `json:"NombreBanco"`
	TipoAliado  string `json:"TipoAliado"`
	UrlLogo     string `json:"UrlLogo"`
	LogoTexto   string `json:"LogoTexto"`
	LogoFondo   string `json:"LogoFondo"`
}

type ProductoCrediticio struct {
	Id               int     `json:"Id"`
	IdBanco          *Ref    `json:"IdBanco"`
	Slug             string  `json:"Slug"`
	NombreProducto   string  `json:"NombreProducto"`
	Familia          string  `json:"Familia"`
	Beneficio        string  `json:"Beneficio"`
	Descripcion      string  `json:"Descripcion"`
	Promesa          string  `json:"Promesa"`
	Vigencia         string  `json:"Vigencia"`
	MontoMinimo      float64 `json:"MontoMinimo"`
	MontoMaximo      float64 `json:"MontoMaximo"`
	TasaMinima       float64 `json:"TasaMinima"`
	TasaMaxima       float64 `json:"TasaMaxima"`
	PlazoMinimo      int     `json:"PlazoMinimo"`
	PlazoMaximo      int     `json:"PlazoMaximo"`
	TiempoAprobacion string  `json:"TiempoAprobacion"`
	Calificacion     float64 `json:"Calificacion"`
	Usuarios         int     `json:"Usuarios"`
	Compatibilidad   int     `json:"Compatibilidad"`
	Destacada        bool    `json:"Destacada"`
	CtaPrimaria      string  `json:"CtaPrimaria"`
	CtaSecundaria    string  `json:"CtaSecundaria"`
	Activo           bool    `json:"Activo"`
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// Banco tiene todas las columnas: el PUT del CRUD reemplaza el registro completo.
type Banco struct {
	Id                 int      `json:"Id"`
	NombreBanco        string   `json:"NombreBanco"`
	TipoAliado         string   `json:"TipoAliado"`
	Ciudad             *string  `json:"Ciudad"`
	Contacto           *string  `json:"Contacto"`
	Telefono           *string  `json:"Telefono"`
	Email              *string  `json:"Email"`
	ComisionPorcentaje *float64 `json:"ComisionPorcentaje"`
	UrlLogo            string   `json:"UrlLogo"`
	LogoTexto          string   `json:"LogoTexto"`
	LogoFondo          string   `json:"LogoFondo"`
	Descripcion        string   `json:"Descripcion"`
	SitioWeb           *string  `json:"SitioWeb"`
	Estado             string   `json:"Estado"`
	Activo             bool     `json:"Activo"`
}

type ProductoCrediticio struct {
	Id               int      `json:"Id"`
	IdBanco          *Ref     `json:"IdBanco"`
	Slug             string   `json:"Slug"`
	NombreProducto   string   `json:"NombreProducto"`
	Familia          string   `json:"Familia"`
	Beneficio        *string  `json:"Beneficio"`
	Descripcion      string   `json:"Descripcion"`
	Promesa          string   `json:"Promesa"`
	Vigencia         string   `json:"Vigencia"`
	MontoMinimo      float64  `json:"MontoMinimo"`
	MontoMaximo      float64  `json:"MontoMaximo"`
	TasaMinima       *float64 `json:"TasaMinima"`
	TasaMaxima       *float64 `json:"TasaMaxima"`
	PlazoMinimo      int      `json:"PlazoMinimo"`
	PlazoMaximo      int      `json:"PlazoMaximo"`
	Requisitos       *string  `json:"Requisitos"`
	TiempoAprobacion string   `json:"TiempoAprobacion"`
	Calificacion     float64  `json:"Calificacion"`
	Usuarios         int      `json:"Usuarios"`
	Compatibilidad   int      `json:"Compatibilidad"`
	Destacada        bool     `json:"Destacada"`
	CtaPrimaria      string   `json:"CtaPrimaria"`
	CtaSecundaria    string   `json:"CtaSecundaria"`
	UrlImagen        string   `json:"UrlImagen"`
	Activo           bool     `json:"Activo"`
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
}

type ProductoDetalle struct {
	Id         int    `json:"Id"`
	IdProducto *Ref   `json:"IdProducto"`
	Tipo       string `json:"Tipo"`
	Texto      string `json:"Texto"`
<<<<<<< HEAD
<<<<<<< HEAD
}

type ProductoTarifa struct {
	Concepto string `json:"Concepto"`
	Valor    string `json:"Valor"`
}

type ProductoPregunta struct {
	Pregunta  string `json:"Pregunta"`
	Respuesta string `json:"Respuesta"`
}

type AsesorBancario struct {
	Id       int    `json:"Id"`
	Nombre   string `json:"Nombre"`
	Apellido string `json:"Apellido"`
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	Orden      int    `json:"Orden"`
	Activo     bool   `json:"Activo"`
}

type ProductoTarifa struct {
	Id         int    `json:"Id"`
	IdProducto *Ref   `json:"IdProducto"`
	Concepto   string `json:"Concepto"`
	Valor      string `json:"Valor"`
	Orden      int    `json:"Orden"`
	Activo     bool   `json:"Activo"`
}

type ProductoPregunta struct {
	Id         int    `json:"Id"`
	IdProducto *Ref   `json:"IdProducto"`
	Pregunta   string `json:"Pregunta"`
	Respuesta  string `json:"Respuesta"`
	Orden      int    `json:"Orden"`
	Activo     bool   `json:"Activo"`
}

type AsesorBancario struct {
	Id           int    `json:"Id"`
	IdBanco      *Ref   `json:"IdBanco"`
	Nombre       string `json:"Nombre"`
	Apellido     string `json:"Apellido"`
	Email        string `json:"Email"`
	Telefono     string `json:"Telefono"`
	Especialidad string `json:"Especialidad"`
	Activo       bool   `json:"Activo"`
}

// Textos editables de la pagina de Alianzas (tabla negocio.texto_pagina)
type TextoPaginaAlianzas struct {
	Id                int       `json:"Id"`
	Clave             string    `json:"Clave"`
	Valor             string    `json:"Valor"`
	Descripcion       string    `json:"Descripcion"`
	FechaModificacion time.Time `json:"FechaModificacion"`
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
}

type Lead struct {
	Id                   int       `json:"Id"`
	IdUsuario            int       `json:"IdUsuario"`
	IdProducto           *Ref      `json:"IdProducto"`
	IdAsesor             *Ref      `json:"IdAsesor"`
	Radicado             string    `json:"Radicado"`
	TipoCredito          string    `json:"TipoCredito"`
	MontoInteres         float64   `json:"MontoInteres"`
	PlazoInteres         int       `json:"PlazoInteres"`
	NombreSolicitante    string    `json:"NombreSolicitante"`
	DocumentoSolicitante string    `json:"DocumentoSolicitante"`
	CorreoSolicitante    string    `json:"CorreoSolicitante"`
	CelularSolicitante   string    `json:"CelularSolicitante"`
	IngresosMensuales    float64   `json:"IngresosMensuales"`
	AceptaTerminos       bool      `json:"AceptaTerminos"`
	EstadoLead           string    `json:"EstadoLead"`
	FechaGeneracion      time.Time `json:"FechaGeneracion"`
<<<<<<< HEAD
<<<<<<< HEAD
	Activo               bool      `json:"Activo"`
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	FechaContacto        time.Time `json:"FechaContacto"`
	Observaciones        string    `json:"Observaciones"`
	Activo               bool      `json:"Activo"`
	FechaCreacion        time.Time `json:"FechaCreacion"`
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
}

// ------------------------------------------------------------
// Datos que manda la pagina
// ------------------------------------------------------------

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// DatosEstadoSolicitud: lo que manda el panel al aprobar o rechazar una solicitud.
type DatosEstadoSolicitud struct {
	Estado        string `json:"estado"`        // "aprobado" o "rechazado"
	Observaciones string `json:"observaciones"` // opcional
}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
type DatosSolicitudCredito struct {
	IdUsuario      int     `json:"id_usuario"`
	IdProducto     int     `json:"id_producto"`
	Monto          float64 `json:"monto"`
	PlazoMeses     int     `json:"plazo_meses"`
	Nombre         string  `json:"nombre"`
	Documento      string  `json:"documento"`
	Correo         string  `json:"correo"`
	Celular        string  `json:"celular"`
	Ingresos       float64 `json:"ingresos"`
	AceptaTerminos bool    `json:"acepta_terminos"`
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

// Lo que manda el admin al crear o editar una oferta
type DatosOfertaAdmin struct {
	Requisitos    string   `json:"requisitos"`
	TasaMaxima    *float64 `json:"tasa_maxima"`
	Beneficio     *string  `json:"beneficio"`
	IdAliado      int      `json:"id_aliado"`
	Categoria     string   `json:"categoria"`
	Descripcion   string   `json:"descripcion"`
	Familia       string   `json:"familia"`
	TasaDesde     *float64 `json:"tasa_desde"`
	MontoMinimo   float64  `json:"monto_minimo"`
	MontoMaximo   float64  `json:"monto_maximo"`
	PlazoMinimo   int      `json:"plazo_minimo"`
	PlazoMaximo   int      `json:"plazo_maximo"`
	Aprobacion    string   `json:"aprobacion"`
	Meta          string   `json:"meta"`
	CtaPrimaria   string   `json:"cta_primaria"`
	CtaSecundaria string   `json:"cta_secundaria"`
	Destacada     bool     `json:"destacada"`

	// Ficha comercial y foto (si no llegan se dejan como estaban)
	Promesa        *string `json:"promesa"`
	Compatibilidad *int    `json:"compatibilidad"`
	UrlImagen      *string `json:"url_imagen"`
}

// Lo que manda el admin al crear o editar un aliado (banco)
type DatosAliadoAdmin struct {
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	Siglas      string `json:"siglas"`
	Color       string `json:"color"`
	Descripcion string `json:"descripcion"`
	UrlLogo     string `json:"url_logo"`
	Activo      bool   `json:"activo"`

	// Contacto comercial del aliado
	Ciudad   string   `json:"ciudad"`
	Contacto string   `json:"contacto"`
	Telefono string   `json:"telefono"`
	Email    string   `json:"email"`
	Comision *float64 `json:"comision"`
	SitioWeb string   `json:"sitio_web"`
}

// Lo que manda el admin al crear o editar un asesor de un aliado
type DatosAsesorAdmin struct {
	Nombre       string `json:"nombre"`
	Apellido     string `json:"apellido"`
	Email        string `json:"email"`
	Telefono     string `json:"telefono"`
	Especialidad string `json:"especialidad"`
	Activo       bool   `json:"activo"`
}

// FilaFichaAdmin: una fila de la ficha de una oferta (detalle, tarifa o pregunta).
// Detalle usa tipo y texto; tarifa, concepto y valor; pregunta, pregunta y respuesta.
type FilaFichaAdmin struct {
	Id        int    `json:"id"`
	Tipo      string `json:"tipo,omitempty"`
	Texto     string `json:"texto,omitempty"`
	Concepto  string `json:"concepto,omitempty"`
	Valor     string `json:"valor,omitempty"`
	Pregunta  string `json:"pregunta,omitempty"`
	Respuesta string `json:"respuesta,omitempty"`
	Orden     int    `json:"orden"`
	Activo    bool   `json:"activo"`
}

// Lo que manda el admin al editar un texto de la pagina
type DatosTextoAlianzas struct {
	Valor string `json:"valor"`
}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
