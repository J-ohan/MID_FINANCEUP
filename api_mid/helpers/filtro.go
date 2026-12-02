<<<<<<< HEAD
=======
// GUÍA: HELPER: revisa el token y los permisos ANTES de cada ruta.

>>>>>>> c1322499afa0b9b00e9b7ed59ed7ee3a2b6acea9
package helpers

import (
	"encoding/json"
	"net/http"
<<<<<<< HEAD
	"regexp"
=======
	"path"
	"regexp"
	"slices"
>>>>>>> c1322499afa0b9b00e9b7ed59ed7ee3a2b6acea9
	"strconv"
	"strings"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
)

// ============================================================
// FILTRO DE AUTENTICACION
<<<<<<< HEAD
// Corre ANTES de cada ruta (se activa en main.go). Hace 3 cosas:
=======
// Corre ANTES de cada ruta (se activa en main.go). Hace 4 cosas:
>>>>>>> c1322499afa0b9b00e9b7ed59ed7ee3a2b6acea9
//   1. Deja pasar sin token las rutas publicas (login, registro...).
//   2. En las demas exige "Authorization: Bearer <token>" (si no, 401).
//   3. Revisa que el usuario solo pida SUS datos: si el id de la URL,
//      el ?usuario= o el "id_usuario" del body no es el suyo, responde 403.
//      El rol "admin" puede ver los datos de todos.
<<<<<<< HEAD
=======
//   4. En /v1/admin/* deja entrar al Administrador y, a los demas, solo
//      si su rol tiene el permiso de esa ruta (permisosDelPanel).
>>>>>>> c1322499afa0b9b00e9b7ed59ed7ee3a2b6acea9
// ============================================================

// Rutas que no necesitan token ("METODO /ruta").
var rutasPublicas = map[string]bool{
	"GET /v1/estado":                true,
	"POST /v1/registro":             true,
<<<<<<< HEAD
=======
	"POST /v1/registro/verificar":   true,
	"POST /v1/registro/reenviar":    true,
>>>>>>> c1322499afa0b9b00e9b7ed59ed7ee3a2b6acea9
	"POST /v1/login":                true,
	"POST /v1/login/verificar":      true,
	"POST /v1/login/reenviar":       true,
	"POST /v1/login/social":         true,
	"POST /v1/recuperar-contrasena": true,
	"PUT /v1/recuperar-contrasena":  true,
<<<<<<< HEAD
=======
	"GET /v1/preguntas-frecuentes":  true,
	"GET /v1/textos/educacion":      true,
	"GET /v1/textos/alianzas":       true,
>>>>>>> c1322499afa0b9b00e9b7ed59ed7ee3a2b6acea9
}

// Catalogos publicos (solo lectura). Con ?usuario= si piden token.
var catalogoPublico = regexp.MustCompile(`^/v1/(cursos|ofertas)(/\d+)?$`)

// Rutas donde el :id es el id de un USUARIO.
var rutasConIdUsuario = []*regexp.Regexp{
	regexp.MustCompile(`^/v1/(perfil|dashboard|resumen-financiero|progreso-educativo)/(\d+)(/|$)`),
	regexp.MustCompile(`^/v1/(movimientos|metas|inversiones|solicitud-credito|pqr)/usuario/(\d+)(/|$)`),
}

<<<<<<< HEAD
// FiltroAutenticacion revisa el token y los permisos antes de cada ruta.
func FiltroAutenticacion(ctx *context.Context) {
	metodo := strings.ToUpper(ctx.Input.Method())
	ruta := "/" + strings.Trim(strings.TrimSpace(ctx.Input.URL()), "/")
=======
// rutaDelPanel une un metodo y una ruta de /v1/admin con el permiso que pide.
type rutaDelPanel struct {
	metodo  string
	ruta    *regexp.Regexp
	permiso string
}

// Permiso que pide cada ruta del panel (los mismos de la tabla auth.permiso).
// Las que no estan aqui son solo del Administrador: roles y permisos,
// y cambiar el rol de un usuario (si no, alguien podria darse mas permisos).
var permisosDelPanel = []rutaDelPanel{
	{"GET", regexp.MustCompile(`^/v1/admin/usuarios$`), "usuarios.ver"},
	{"POST", regexp.MustCompile(`^/v1/admin/usuarios$`), "usuarios.crear"},
	{"PUT", regexp.MustCompile(`^/v1/admin/usuarios/\d+$`), "usuarios.editar"},
	{"PUT", regexp.MustCompile(`^/v1/admin/usuarios/\d+/estado$`), "usuarios.bloquear"},
	{"GET", regexp.MustCompile(`^/v1/admin/(finanzas|libro-mayor)$`), "finanzas.ver"},
	{"DELETE", regexp.MustCompile(`^/v1/admin/(lecciones|detalles-curso)/\d+$`), "cursos.editar"},
	{"PUT", regexp.MustCompile(`^/v1/admin/(lecciones|detalles-curso)/\d+$`), "cursos.editar"},
	{"POST", regexp.MustCompile(`^/v1/admin/cursos/\d+/(lecciones|detalles)$`), "cursos.editar"},
	{"GET", regexp.MustCompile(`^/v1/admin/cursos/\d+/(lecciones|detalles)$`), "cursos.ver"},
	{"GET", regexp.MustCompile(`^/v1/admin/instructores$`), "cursos.ver"},
	{"POST", regexp.MustCompile(`^/v1/admin/cursos$`), "cursos.crear"},
	{"PUT", regexp.MustCompile(`^/v1/admin/cursos/\d+$`), "cursos.editar"},
	{"DELETE", regexp.MustCompile(`^/v1/admin/cursos/\d+$`), "cursos.eliminar"},
	{"GET", regexp.MustCompile(`^/v1/admin/escuelas$`), "cursos.ver"},
	{"POST", regexp.MustCompile(`^/v1/admin/(escuelas|instructores)$`), "cursos.crear"},
	{"PUT", regexp.MustCompile(`^/v1/admin/(escuelas|instructores)/\d+$`), "cursos.editar"},
	{"DELETE", regexp.MustCompile(`^/v1/admin/(escuelas|instructores)/\d+$`), "cursos.eliminar"},
	{"GET", regexp.MustCompile(`^/v1/admin/lecciones/\d+/preguntas$`), "cursos.ver"},
	{"POST", regexp.MustCompile(`^/v1/admin/lecciones/\d+/preguntas$`), "cursos.editar"},
	{"PUT", regexp.MustCompile(`^/v1/admin/preguntas/\d+$`), "cursos.editar"},
	{"DELETE", regexp.MustCompile(`^/v1/admin/preguntas/\d+$`), "cursos.editar"},
	{"GET", regexp.MustCompile(`^/v1/admin/textos/educacion(/[a-z0-9._-]+)?$`), "cursos.ver"},
	{"PUT", regexp.MustCompile(`^/v1/admin/textos/educacion/[a-z0-9._-]+$`), "cursos.editar"},
	{"GET", regexp.MustCompile(`^/v1/admin/pqr$`), "pqr.ver"},
	{"POST", regexp.MustCompile(`^/v1/admin/pqr/\d+/respuesta$`), "pqr.responder"},
	{"DELETE", regexp.MustCompile(`^/v1/admin/pqr/\d+$`), "pqr.cerrar"},
	{"GET", regexp.MustCompile(`^/v1/admin/(aliados|solicitudes-credito)$`), "alianzas.ver"},
	{"PUT", regexp.MustCompile(`^/v1/admin/solicitudes-credito/\d+$`), "alianzas.aprobar"},
	{"POST", regexp.MustCompile(`^/v1/admin/ofertas$`), "alianzas.crear"},
	{"PUT", regexp.MustCompile(`^/v1/admin/ofertas/\d+$`), "alianzas.editar"},
	{"DELETE", regexp.MustCompile(`^/v1/admin/ofertas/\d+$`), "alianzas.editar"},
	{"POST", regexp.MustCompile(`^/v1/admin/aliados$`), "alianzas.crear"},
	{"PUT", regexp.MustCompile(`^/v1/admin/aliados/\d+$`), "alianzas.editar"},
	{"DELETE", regexp.MustCompile(`^/v1/admin/aliados/\d+$`), "alianzas.editar"},
	{"GET", regexp.MustCompile(`^/v1/admin/aliados/\d+/asesores$`), "alianzas.ver"},
	{"POST", regexp.MustCompile(`^/v1/admin/aliados/\d+/asesores$`), "alianzas.editar"},
	{"PUT", regexp.MustCompile(`^/v1/admin/aliados/\d+/asesores/\d+$`), "alianzas.editar"},
	{"DELETE", regexp.MustCompile(`^/v1/admin/aliados/\d+/asesores/\d+$`), "alianzas.editar"},
	{"GET", regexp.MustCompile(`^/v1/admin/ofertas/\d+/(detalles|tarifas|preguntas)$`), "alianzas.ver"},
	{"POST", regexp.MustCompile(`^/v1/admin/ofertas/\d+/(detalles|tarifas|preguntas)$`), "alianzas.editar"},
	{"PUT", regexp.MustCompile(`^/v1/admin/ofertas/\d+/(detalles|tarifas|preguntas)/\d+$`), "alianzas.editar"},
	{"DELETE", regexp.MustCompile(`^/v1/admin/ofertas/\d+/(detalles|tarifas|preguntas)/\d+$`), "alianzas.editar"},
	{"GET", regexp.MustCompile(`^/v1/admin/textos/alianzas(/[a-z0-9_]+)?$`), "alianzas.ver"},
	{"PUT", regexp.MustCompile(`^/v1/admin/textos/alianzas/[a-z0-9_]+$`), "alianzas.editar"},
	{"GET", regexp.MustCompile(`^/v1/admin/actividad$`), "reportes.ver"},
}

// PermisoDeLaRuta dice que permiso pide una ruta del panel ("" si es solo del Administrador).
func PermisoDeLaRuta(metodo string, ruta string) string {
	for _, r := range permisosDelPanel {
		if r.metodo == metodo && r.ruta.MatchString(ruta) {
			return r.permiso
		}
	}
	return ""
}

// Tiene dice si el token trae ese permiso. Un permiso vacio nunca se tiene.
func (d DatosToken) Tiene(permiso string) bool {
	return permiso != "" && slices.Contains(d.Permisos, permiso)
}

// FiltroAutenticacion revisa el token y los permisos antes de cada ruta.
func FiltroAutenticacion(ctx *context.Context) {
	metodo := strings.ToUpper(ctx.Input.Method())
	// Se limpia la ruta ("//v1/./admin/" -> "/v1/admin") y se pasa a minusculas
	// para que nadie se salte las revisiones escribiendo la URL de otra forma.
	ruta := strings.ToLower(path.Clean("/" + strings.TrimSpace(ctx.Input.URL())))
>>>>>>> c1322499afa0b9b00e9b7ed59ed7ee3a2b6acea9

	// OPTIONS y rutas públicas no necesitan token.
	if metodo == http.MethodOptions || rutasPublicas[metodo+" "+ruta] {
		return
	}

	// Los catalogos de cursos y ofertas se ven sin iniciar sesion
	if metodo == http.MethodGet && catalogoPublico.MatchString(ruta) && ctx.Input.Query("usuario") == "" {
		return
	}

	datos, err := LeerToken(strings.TrimPrefix(ctx.Input.Header("Authorization"), "Bearer "))
	if err != nil {
		responderFiltro(ctx, err)
		return
	}

<<<<<<< HEAD
	// El token temporal del login no sirve para entrar a las demas rutas
	if datos.Rol == RolVerificacion {
=======
	// Los tokens temporales (login y registro) no sirven para entrar a las demas rutas
	if datos.Rol == RolVerificacion || datos.Rol == RolRegistroPendiente {
>>>>>>> c1322499afa0b9b00e9b7ed59ed7ee3a2b6acea9
		responderFiltro(ctx, NuevoError(http.StatusUnauthorized, "La sesion no es valida. Inicia sesion de nuevo."))
		return
	}

	// Para que los controladores sepan quien es
	ctx.Input.SetData("token", datos)

<<<<<<< HEAD
	if strings.HasPrefix(ruta, "/v1/admin/") && datos.Rol != "admin" {
		responderFiltro(ctx, NuevoError(http.StatusForbidden, "Solo un administrador puede ver esta informacion"))
=======
	// Rutas del panel: el Administrador entra a todas; los demas solo si su rol tiene el permiso
	if strings.HasPrefix(ruta, "/v1/admin/") {
		if datos.Rol != "admin" && !datos.Tiene(PermisoDeLaRuta(metodo, ruta)) {
			responderFiltro(ctx, NuevoError(http.StatusForbidden, "Tu rol no tiene permiso para esta accion"))
		}
>>>>>>> c1322499afa0b9b00e9b7ed59ed7ee3a2b6acea9
		return
	}

	if datos.Rol == "admin" {
		return
	}

	for _, id := range idsPedidos(ctx, ruta) {
		if id != datos.IdUsuario {
			responderFiltro(ctx, NuevoError(http.StatusForbidden, "No puedes ver ni cambiar datos de otro usuario"))
			return
		}
	}
}

// idsPedidos busca de quien son los datos: en la URL, en ?usuario= y en el "id_usuario" del body.
func idsPedidos(ctx *context.Context, ruta string) []int {

	ids := []int{}

	for _, patron := range rutasConIdUsuario {
		if partes := patron.FindStringSubmatch(ruta); partes != nil {
			id, _ := strconv.Atoi(partes[2])
			ids = append(ids, id)
		}
	}

	if texto := ctx.Input.Query("usuario"); texto != "" {
		id, _ := strconv.Atoi(texto)
		ids = append(ids, id)
	}

	var body map[string]interface{}
	if json.Unmarshal(ctx.Input.RequestBody, &body) == nil {
		// Go lee "ID_USUARIO" igual que "id_usuario", asi que se revisan todas las variantes
		for llave, valor := range body {
			if !strings.EqualFold(llave, "id_usuario") {
				continue
			}
			numero, esNumero := valor.(float64)
			if !esNumero || numero != float64(int(numero)) {
				ids = append(ids, -1)
				continue
			}
			ids = append(ids, int(numero))
		}
	}

	return ids
}

// responderFiltro corta la peticion y responde {"error": "..."} con su codigo.
func responderFiltro(ctx *context.Context, err error) {

	codigo := http.StatusUnauthorized
	if errorApi, ok := err.(*ErrorApi); ok {
		codigo = errorApi.Codigo
	}

	ctx.Output.SetStatus(codigo)
	ctx.Output.JSON(map[string]interface{}{"error": err.Error()}, false, false)
}

// IdUsuarioDeLaSesion devuelve el id del usuario del token (0 en rutas publicas).
func IdUsuarioDeLaSesion(c *beego.Controller) int {
	datos, _ := TokenDeLaSesion(c)
	return datos.IdUsuario
}

// TokenDeLaSesion devuelve los datos del token de la peticion.
func TokenDeLaSesion(c *beego.Controller) (DatosToken, bool) {
	datos, ok := c.Ctx.Input.GetData("token").(DatosToken)
	return datos, ok
}

// EsAdmin dice si quien hace la peticion es administrador.
func EsAdmin(c *beego.Controller) bool {
	datos, ok := TokenDeLaSesion(c)
	return ok && datos.Rol == "admin"
}

// DuenoQuePide devuelve el id del usuario de la sesion para revisar que
// los datos sean suyos, o 0 si es admin (puede ver los de todos).
func DuenoQuePide(c *beego.Controller) int {

	if EsAdmin(c) {
		return 0
	}

	return IdUsuarioDeLaSesion(c)
}
