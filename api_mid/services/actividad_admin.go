package services

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"time"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// Cuantos eventos se traen de cada tabla (los mas recientes)
const limiteActividad = 300

// Modulo y titulo de cada tipo de registro_actividad
var tiposActividad = map[string][2]string{
	"CREACION_ADMIN":    {"Usuarios", "Cuenta creada por un administrador"},
	"EDICION_ADMIN":     {"Usuarios", "Datos de la cuenta actualizados"},
	"CAMBIO_ROL":        {"Usuarios", "Rol modificado"},
	"CAMBIO_ESTADO":     {"Usuarios", "Estado de la cuenta cambiado"},
	"ACEPTA_POLITICA":   {"Usuarios", "Aceptó la política de datos"},
	"ACTUALIZAR_PERFIL": {"Usuarios", "Actualizó su perfil"},
	"LOGIN":             {"Seguridad", "Inició sesión"},
	"CREAR_PQR":         {"PQR", "PQR radicada"},
	"CREAR_SOLICITUD":   {"Alianzas", "Solicitud de crédito creada"},
	"CREAR_SIMULACION":  {"Finanzas", "Simulación financiera"},
	"CREAR_ROL":         {"Roles", "Creó un rol"},
	"EDITAR_ROL":        {"Roles", "Editó un rol"},
	"PERMISOS_ROL":      {"Roles", "Modificó permisos"},
	"ELIMINAR_ROL":      {"Roles", "Eliminó un rol"},
}

// Titulo de cada tipo de auditoria_login
var tiposLogin = map[string]string{
	"login":             "Inicio de sesión",
	"logout":            "Cierre de sesión",
	"cambio_contrasena": "Cambio de contraseña",
	"acceso_denegado":   "Acceso denegado",
}

// Las acciones del panel guardan "por el administrador con id N" en la descripcion
var idAdministrador = regexp.MustCompile(`administrador con id (\d+)`)

// ActividadAdmin junta registro_actividad (soporte) y auditoria_login (auth)
// en una sola lista, de la mas reciente a la mas vieja.
func ActividadAdmin() ([]map[string]interface{}, error) {

	var usuarios []models.Usuario
	if err := helpers.ConsultarLista(helpers.UrlCrudAuth+"/usuario?limit=10000", &usuarios); err != nil {
		return nil, err
	}
	nombres := map[int]string{}
	correos := map[int]string{}
	for _, u := range usuarios {
		nombres[u.Id] = u.Nombre + " " + u.Apellido
		correos[u.Id] = u.Email
	}

	var actividades []models.ActividadLeida
	url := fmt.Sprintf("%s/registro_actividad?sortby=fecha_actividad&order=desc&limit=%d", helpers.UrlCrudSoporte, limiteActividad)
	if err := helpers.ConsultarLista(url, &actividades); err != nil {
		return nil, err
	}

	var logins []models.AuditoriaLoginLeida
	url = fmt.Sprintf("%s/auditoria_login?sortby=fecha_evento&order=desc&limit=%d", helpers.UrlCrudAuth, limiteActividad)
	if err := helpers.ConsultarLista(url, &logins); err != nil {
		return nil, err
	}

	eventos := []map[string]interface{}{}

	for _, a := range actividades {
		modulo, titulo := "Usuarios", a.TipoActividad
		if tipo, ok := tiposActividad[a.TipoActividad]; ok {
			modulo, titulo = tipo[0], tipo[1]
		}

		idUsuario := 0
		if a.IdUsuario != nil {
			idUsuario = *a.IdUsuario
		}

		// Quien lo hizo: el administrador si la descripcion lo nombra; si no, el mismo usuario
		quien := nombres[idUsuario]
		if partes := idAdministrador.FindStringSubmatch(a.Descripcion); partes != nil {
			idAdmin, _ := strconv.Atoi(partes[1])
			quien = nombres[idAdmin]
		}

		// En los roles el id_usuario es el del admin: no hay un usuario afectado
		afectado := correos[idUsuario]
		if modulo == "Roles" {
			afectado = ""
		}

		eventos = append(eventos, map[string]interface{}{
			"id":        "actividad-" + strconv.Itoa(a.Id),
			"fecha":     a.FechaActividad,
			"modulo":    modulo,
			"titulo":    titulo,
			"detalle":   a.Descripcion,
			"admin":     quien,
			"afectado":  afectado,
			"ip":        "",
			"resultado": "Exitoso",
		})
	}

	for _, l := range logins {
		idUsuario := 0
		if l.IdUsuario != nil {
			idUsuario = l.IdUsuario.Id
		}

		resultado := "Exitoso"
		if l.TipoEvento == "acceso_denegado" {
			resultado = "Denegado"
		} else if l.EstadoEvento != "exitoso" {
			resultado = "Fallido"
		}

		titulo := tiposLogin[l.TipoEvento]
		if titulo == "" {
			titulo = l.TipoEvento
		}

		eventos = append(eventos, map[string]interface{}{
			"id":        "login-" + strconv.Itoa(l.Id),
			"fecha":     l.FechaEvento,
			"modulo":    "Seguridad",
			"titulo":    titulo,
			"admin":     nombres[idUsuario],
			"afectado":  correos[idUsuario],
			"ip":        l.IpAddress,
			"resultado": resultado,
		})
	}

	// Las dos tablas mezcladas: primero lo mas reciente
	sort.Slice(eventos, func(i, j int) bool {
		return eventos[i]["fecha"].(time.Time).After(eventos[j]["fecha"].(time.Time))
	})

	return eventos, nil
}
