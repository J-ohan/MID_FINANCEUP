package models

import "time"

// ------------------------------------------------------------
// Tablas de crud_auth (como llegan del CRUD)
// ------------------------------------------------------------

type Usuario struct {
	Id                      int       `json:"Id"`
	TipoDocumento           *Ref      `json:"TipoDocumento"`
	Nombre                  string    `json:"Nombre"`
	Apellido                string    `json:"Apellido"`
	Email                   string    `json:"Email"`
	Telefono                string    `json:"Telefono"`
	Cedula                  *string   `json:"Cedula"` // nil = sin cedula (se guarda NULL)
	Ciudad                  string    `json:"Ciudad"`
	Direccion               string    `json:"Direccion"`
	FechaNacimiento         time.Time `json:"FechaNacimiento"`
	AceptaTerminos          bool      `json:"AceptaTerminos"`
	FechaAceptacionTerminos time.Time `json:"FechaAceptacionTerminos"`
<<<<<<< HEAD
<<<<<<< HEAD
=======
	VersionPolitica         string    `json:"VersionPolitica"`
	EmailVerificado         bool      `json:"EmailVerificado"` // false hasta escribir el codigo del registro
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
	VersionPolitica         string    `json:"VersionPolitica"`
	EmailVerificado         bool      `json:"EmailVerificado"` // false hasta escribir el codigo del registro
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	Estado                  string    `json:"Estado"`
	FechaRegistro           time.Time `json:"FechaRegistro"`
	FechaUltimaSesion       time.Time `json:"FechaUltimaSesion"`
	Activo                  bool      `json:"Activo"`
	FechaCreacion           time.Time `json:"FechaCreacion"`
	FechaModificacion       time.Time `json:"FechaModificacion"`
}

// VersionPolitica: tabla auth.version_politica (una fila por version publicada
// de la politica de datos; solo una tiene Vigente = true).
type VersionPolitica struct {
	Id            int       `json:"Id"`
	Version       string    `json:"Version"`
	FechaVigencia time.Time `json:"FechaVigencia"`
	Resumen       string    `json:"Resumen"`
	Vigente       bool      `json:"Vigente"`
	Activo        bool      `json:"Activo"`
}

type Credencial struct {
	Id                 int       `json:"Id"`
	IdUsuario          *Ref      `json:"IdUsuario"`
	ContrasenaHash     string    `json:"ContrasenaHash"`
	Salt               string    `json:"Salt"`
	Algoritmo          string    `json:"Algoritmo"`
	FechaActualizacion time.Time `json:"FechaActualizacion"`
	FechaUltimoCambio  time.Time `json:"FechaUltimoCambio"`
	IntentosFallidos   int       `json:"IntentosFallidos"`
	BloqueadoHasta     time.Time `json:"BloqueadoHasta"`
	RequiereCambio     bool      `json:"RequiereCambio"`
	Activo             bool      `json:"Activo"`
	FechaCreacion      time.Time `json:"FechaCreacion"`
	FechaModificacion  time.Time `json:"FechaModificacion"`
}

type CodigoVerificacion struct {
	Id                int       `json:"Id"`
	IdUsuario         *Ref      `json:"IdUsuario"`
	Proposito         string    `json:"Proposito"`
	Canal             string    `json:"Canal"`
	CodigoHash        string    `json:"CodigoHash"`
	FechaExpiracion   time.Time `json:"FechaExpiracion"`
	FechaUso          time.Time `json:"FechaUso"`
	Intentos          int       `json:"Intentos"`
	Activo            bool      `json:"Activo"`
	FechaCreacion     time.Time `json:"FechaCreacion"`
	FechaModificacion time.Time `json:"FechaModificacion"`
}

// RegistroPendiente: quien se registro y todavia no confirma su correo.
// El usuario se crea en la tabla usuario solo cuando escribe el codigo correcto.
type RegistroPendiente struct {
	Id                int       `json:"Id"`
	Email             string    `json:"Email"`
	Nombre            string    `json:"Nombre"`
	Apellido          string    `json:"Apellido"`
<<<<<<< HEAD
=======
	Telefono          string    `json:"Telefono"`
	Ciudad            string    `json:"Ciudad"`
	Direccion         string    `json:"Direccion"`
>>>>>>> f9ac36d0e99fa81e060ccdf1bef5c72dd704ce02
	FechaNacimiento   time.Time `json:"FechaNacimiento"`
	VersionPolitica   string    `json:"VersionPolitica"`
	ContrasenaHash    string    `json:"ContrasenaHash"` // la clave ya cifrada
	CodigoHash        string    `json:"CodigoHash"`     // el codigo ya cifrado
	FechaExpiracion   time.Time `json:"FechaExpiracion"`
	FechaEnvio        time.Time `json:"FechaEnvio"`
	Intentos          int       `json:"Intentos"`
	FechaCreacion     time.Time `json:"FechaCreacion"`
	FechaModificacion time.Time `json:"FechaModificacion"`
}

type CuentaSocial struct {
	Id             int    `json:"Id"`
	IdUsuario      *Ref   `json:"IdUsuario"`
	Proveedor      string `json:"Proveedor"`
	IdExterno      string `json:"IdExterno"`
	EmailProveedor string `json:"EmailProveedor"`
	Activo         bool   `json:"Activo"`
}

type Rol struct {
<<<<<<< HEAD
<<<<<<< HEAD
	Id        int    `json:"Id"`
	NombreRol string `json:"NombreRol"`
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	Id          int    `json:"Id"`
	NombreRol   string `json:"NombreRol"`
	Descripcion string `json:"Descripcion"`
	Activo      bool   `json:"Activo"`
}

type Permiso struct {
	Id           int    `json:"Id"`
	Modulo       string `json:"Modulo"`
	NombreModulo string `json:"NombreModulo"`
	Accion       string `json:"Accion"`
	Etiqueta     string `json:"Etiqueta"`
	Orden        int    `json:"Orden"`
	Activo       bool   `json:"Activo"`
}

type RolPermiso struct {
	Id        int  `json:"Id"`
	IdRol     *Ref `json:"IdRol"`
	IdPermiso *Ref `json:"IdPermiso"`
	Activo    bool `json:"Activo"`
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
}

type UsuarioRol struct {
	Id        int  `json:"Id"`
	IdUsuario *Ref `json:"IdUsuario"`
	IdRol     *Ref `json:"IdRol"`
	Activo    bool `json:"Activo"`
}

type TipoDocumento struct {
	Id     int    `json:"Id"`
	Codigo string `json:"Codigo"`
}

type AuditoriaLogin struct {
	IdUsuario    *Ref   `json:"IdUsuario"`
	TipoEvento   string `json:"TipoEvento"`
	IpAddress    string `json:"IpAddress"`
	Navegador    string `json:"Navegador"`
	EstadoEvento string `json:"EstadoEvento"`
}

// ------------------------------------------------------------
// Datos que manda la pagina
// ------------------------------------------------------------

type DatosRegistro struct {
	Nombre          string `json:"nombre"`
	Apellido        string `json:"apellido"`
	Email           string `json:"email"`
	Contrasena      string `json:"contrasena"`
	IdTipoDocumento int    `json:"id_tipo_documento"`
	Cedula          string `json:"cedula"`
	Telefono        string `json:"telefono"`
	Ciudad          string `json:"ciudad"`
	Direccion       string `json:"direccion"`
	AceptaTerminos  bool   `json:"acepta_terminos"`
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	VersionPolitica string `json:"version_politica"` // version de la politica de datos que acepto
	FechaNacimiento string `json:"fecha_nacimiento"` // "2006-01-02"; obligatoria en el registro
}

// DatosCodigoRegistro: POST /v1/registro/verificar y /v1/registro/reenviar.
// IdRegistroPendiente no lo manda la pagina: sale del token_verificacion.
type DatosCodigoRegistro struct {
	TokenVerificacion   string `json:"token_verificacion"`
	Codigo              string `json:"codigo"`
	IdRegistroPendiente int    `json:"-"`
}

// DatosUsuarioAdmin: el admin crea (POST /v1/admin/usuarios) o edita
// (PUT /v1/admin/usuarios/:id) una cuenta. Al editar solo cuentan
// nombre, apellido, telefono y cedula.
type DatosUsuarioAdmin struct {
	Nombre     string `json:"nombre"`
	Apellido   string `json:"apellido"`
	Email      string `json:"email"`
	Contrasena string `json:"contrasena"`
	Cedula     string `json:"cedula"`
	Telefono   string `json:"telefono"`
	Rol        string `json:"rol"` // "admin" o "user"
}

// DatosPerfil: PUT /v1/perfil/:id (datos personales de "Mi perfil").
// El correo y la cedula no se cambian desde aqui.
type DatosPerfil struct {
	Nombre          string `json:"nombre"`
	Apellido        string `json:"apellido"`
	Telefono        string `json:"telefono"`
	Ciudad          string `json:"ciudad"`
	Direccion       string `json:"direccion"`
	FechaNacimiento string `json:"fecha_nacimiento"` // "2006-01-02" o vacio
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
}

type DatosLogin struct {
	Email      string `json:"email"`
	Contrasena string `json:"contrasena"`
	Ip         string `json:"-"`
	Navegador  string `json:"-"`
}

// DatosCodigo: POST /v1/login/verificar. El id del usuario no lo manda la
// pagina: sale del token_verificacion que entrega el paso 1 del login.
type DatosCodigo struct {
	TokenVerificacion string `json:"token_verificacion"`
	Codigo            string `json:"codigo"`
	IdUsuario         int    `json:"-"`
}

// DatosLoginSocial: la pagina solo manda el proveedor y el token que le
// dio Google. El correo y el id se sacan del token ya verificado,
// nunca de lo que mande la pagina.
type DatosLoginSocial struct {
	Proveedor string `json:"proveedor"` // por ahora solo "google"
	IdToken   string `json:"id_token"`
	Ip        string `json:"-"`
	Navegador string `json:"-"`
}

type DatosContrasena struct {
	Email            string `json:"email"`
	Codigo           string `json:"codigo"`
	ContrasenaActual string `json:"contrasena_actual"`
	ContrasenaNueva  string `json:"contrasena_nueva"`
	Ip               string `json:"-"`
	Navegador        string `json:"-"`
}

// DatosReenviar: POST /v1/login/reenviar (pedir otro codigo del login).
type DatosReenviar struct {
	TokenVerificacion string `json:"token_verificacion"`
	IdUsuario         int    `json:"-"`
}

// DatosAdminUsuario: lo que manda el administrador.
// PUT /v1/admin/usuarios/:id/rol    -> {"rol": "admin"}
// PUT /v1/admin/usuarios/:id/estado -> {"estado": "suspendido", "motivo": "..."}
type DatosAdminUsuario struct {
	Rol    string `json:"rol"`
	Estado string `json:"estado"`
	Motivo string `json:"motivo"`
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

// DatosPolitica: body de PUT /v1/perfil/:id/politica
type DatosPolitica struct {
	AceptaTerminos  bool   `json:"acepta_terminos"`
	VersionPolitica string `json:"version_politica"`
}

// Evento de auditoria_login como lo devuelve el CRUD (con fecha)
type AuditoriaLoginLeida struct {
	Id           int       `json:"Id"`
	IdUsuario    *Ref      `json:"IdUsuario"`
	TipoEvento   string    `json:"TipoEvento"`
	IpAddress    string    `json:"IpAddress"`
	EstadoEvento string    `json:"EstadoEvento"`
	FechaEvento  time.Time `json:"FechaEvento"`
}

// Lo que manda la pagina al crear o editar un rol
type DatosRol struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
}

// Lo que manda la pagina al guardar los permisos de un rol: ["usuarios.ver", ...]
type DatosPermisosRol struct {
	Permisos []string `json:"permisos"`
}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
