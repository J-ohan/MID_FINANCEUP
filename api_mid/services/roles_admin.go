package services

import (
	"fmt"
	"net/http"
	"strings"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// Roles y permisos del panel (tablas auth.rol, auth.permiso y auth.rol_permiso)
// ============================================================

// Roles que usa el codigo por su nombre (login, registro): no se borran ni se renombran
var rolesDelSistema = map[string]bool{"Administrador": true, "Usuario": true}

const nombreRolMinimo = 3

// todosLosPermisos trae el catalogo de permisos activos, en orden.
func todosLosPermisos() ([]models.Permiso, error) {
	var permisos []models.Permiso
	err := helpers.ConsultarLista(helpers.UrlCrudAuth+"/permiso?query=activo:true&sortby=orden&order=asc&limit=1000", &permisos)
	return permisos, err
}

// clavePermiso arma "modulo.accion", que es como la pagina nombra cada permiso.
func clavePermiso(p models.Permiso) string {
	return p.Modulo + "." + p.Accion
}

// PermisosAdmin devuelve el catalogo agrupado por modulo, como lo dibuja la matriz.
func PermisosAdmin() ([]map[string]interface{}, error) {

	permisos, err := todosLosPermisos()
	if err != nil {
		return nil, err
	}

	modulos := []map[string]interface{}{}
	posicion := map[string]int{}

	for _, p := range permisos {
		i, existe := posicion[p.Modulo]
		if !existe {
			i = len(modulos)
			posicion[p.Modulo] = i
			modulos = append(modulos, map[string]interface{}{
				"id":       p.Modulo,
				"nombre":   p.NombreModulo,
				"acciones": []map[string]string{},
			})
		}
		acciones := modulos[i]["acciones"].([]map[string]string)
		modulos[i]["acciones"] = append(acciones, map[string]string{"id": p.Accion, "etiqueta": p.Etiqueta})
	}

	return modulos, nil
}

// RolesAdmin devuelve los roles activos con sus permisos y cuantos usuarios tiene cada uno.
func RolesAdmin() ([]map[string]interface{}, error) {

	roles, err := todosLosRoles()
	if err != nil {
		return nil, err
	}

	permisos, err := todosLosPermisos()
	if err != nil {
		return nil, err
	}
	clavePorId := map[int]string{}
	for _, p := range permisos {
		clavePorId[p.Id] = clavePermiso(p)
	}

	var asignaciones []models.RolPermiso
	if err := helpers.ConsultarLista(helpers.UrlCrudAuth+"/rol_permiso?query=activo:true&limit=10000", &asignaciones); err != nil {
		return nil, err
	}
	permisosDe := map[int][]string{}
	for _, a := range asignaciones {
		if a.IdRol == nil || a.IdPermiso == nil || clavePorId[a.IdPermiso.Id] == "" {
			continue
		}
		permisosDe[a.IdRol.Id] = append(permisosDe[a.IdRol.Id], clavePorId[a.IdPermiso.Id])
	}

	var usuariosRol []models.UsuarioRol
	if err := helpers.ConsultarLista(helpers.UrlCrudAuth+"/usuario_rol?query=activo:true&limit=10000", &usuariosRol); err != nil {
		return nil, err
	}
	usuariosDe := map[int]int{}
	for _, ur := range usuariosRol {
		if ur.IdRol != nil {
			usuariosDe[ur.IdRol.Id]++
		}
	}

	lista := []map[string]interface{}{}
	for _, rol := range roles {
		if !rol.Activo {
			continue
		}
		permisosRol := permisosDe[rol.Id]
		if permisosRol == nil {
			permisosRol = []string{}
		}
		lista = append(lista, map[string]interface{}{
			"id":          rol.Id,
			"nombre":      rol.NombreRol,
			"descripcion": rol.Descripcion,
			"permisos":    permisosRol,
			"usuarios":    usuariosDe[rol.Id],
			"sistema":     rolesDelSistema[rol.NombreRol],
			// El Administrador siempre tiene todo: asi nadie se queda sin acceso al panel
			"bloqueado": rol.NombreRol == "Administrador",
		})
	}

	return lista, nil
}

// validarRol revisa el nombre y que no lo tenga otro rol activo.
func validarRol(datos *models.DatosRol, idRol int) error {

	datos.Nombre = strings.TrimSpace(datos.Nombre)
	datos.Descripcion = strings.TrimSpace(datos.Descripcion)

	if len([]rune(datos.Nombre)) < nombreRolMinimo {
		return helpers.NuevoError(http.StatusBadRequest, fmt.Sprintf("El nombre del rol debe tener al menos %d caracteres", nombreRolMinimo))
	}

	roles, err := todosLosRoles()
	if err != nil {
		return err
	}
	for _, rol := range roles {
		if rol.Activo && rol.Id != idRol && strings.EqualFold(rol.NombreRol, datos.Nombre) {
			return helpers.NuevoError(http.StatusConflict, "Ya existe un rol con ese nombre")
		}
	}

	return nil
}

// buscarRol trae un rol activo por su id.
func buscarRol(idRol int) (models.Rol, error) {

	var rol models.Rol
	if err := helpers.ConsultarUno(fmt.Sprintf("%s/rol/%d", helpers.UrlCrudAuth, idRol), &rol, "El rol no existe"); err != nil {
		return rol, err
	}
	if rol.Id == 0 || !rol.Activo {
		return rol, helpers.NuevoError(http.StatusNotFound, "El rol no existe")
	}

	return rol, nil
}

// CrearRol guarda un rol nuevo (sin permisos; se le ponen despues).
func CrearRol(idAdmin int, datos models.DatosRol) (map[string]interface{}, error) {

	if err := validarRol(&datos, 0); err != nil {
		return nil, err
	}

	roles, err := todosLosRoles()
	if err != nil {
		return nil, err
	}

	// El nombre es unico en la base: si hubo un rol eliminado con ese nombre, se reactiva
	var creado models.Rol
	for _, rol := range roles {
		if !rol.Activo && strings.EqualFold(rol.NombreRol, datos.Nombre) {
			creado = rol
		}
	}

	if creado.Id != 0 {
		creado.NombreRol = datos.Nombre
		creado.Descripcion = datos.Descripcion
		creado.Activo = true
		if err := helpers.Actualizar(fmt.Sprintf("%s/rol/%d", helpers.UrlCrudAuth, creado.Id), creado); err != nil {
			return nil, err
		}
		// Vuelve sin los permisos que tenia
		if err := quitarPermisos(creado.Id); err != nil {
			return nil, err
		}
	} else {
		nuevo := models.Rol{NombreRol: datos.Nombre, Descripcion: datos.Descripcion, Activo: true}
		if err := helpers.Crear(helpers.UrlCrudAuth+"/rol", nuevo, &creado); err != nil {
			return nil, err
		}
	}

	RegistrarActividad(idAdmin, "CREAR_ROL", fmt.Sprintf("Rol %s creado por el administrador con id %d", datos.Nombre, idAdmin), "auth.rol")

	return map[string]interface{}{"mensaje": "Rol creado", "id": creado.Id}, nil
}

// EditarRol cambia el nombre y la descripcion.
func EditarRol(idAdmin int, idRol int, datos models.DatosRol) (map[string]interface{}, error) {

	rol, err := buscarRol(idRol)
	if err != nil {
		return nil, err
	}

	if err := validarRol(&datos, idRol); err != nil {
		return nil, err
	}

	if rolesDelSistema[rol.NombreRol] && datos.Nombre != rol.NombreRol {
		return nil, helpers.NuevoError(http.StatusBadRequest, "Este rol es del sistema: su nombre no se puede cambiar")
	}

	rol.NombreRol = datos.Nombre
	rol.Descripcion = datos.Descripcion
	if err := helpers.Actualizar(fmt.Sprintf("%s/rol/%d", helpers.UrlCrudAuth, idRol), rol); err != nil {
		return nil, err
	}

	RegistrarActividad(idAdmin, "EDITAR_ROL", fmt.Sprintf("Rol %s editado por el administrador con id %d", rol.NombreRol, idAdmin), "auth.rol")

	return map[string]interface{}{"mensaje": "Rol actualizado", "id": idRol}, nil
}

// GuardarPermisosRol deja al rol con exactamente los permisos que llegan.
// No borra filas: activa o desactiva las de rol_permiso y crea las que falten.
func GuardarPermisosRol(idAdmin int, idRol int, datos models.DatosPermisosRol) (map[string]interface{}, error) {

	rol, err := buscarRol(idRol)
	if err != nil {
		return nil, err
	}
	if rol.NombreRol == "Administrador" {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El rol Administrador siempre tiene todos los permisos")
	}

	permisos, err := todosLosPermisos()
	if err != nil {
		return nil, err
	}
	idPorClave := map[string]int{}
	for _, p := range permisos {
		idPorClave[clavePermiso(p)] = p.Id
	}

	quiere := map[int]bool{}
	for _, clave := range datos.Permisos {
		id, existe := idPorClave[clave]
		if !existe {
			return nil, helpers.NuevoError(http.StatusBadRequest, "El permiso "+clave+" no existe")
		}
		quiere[id] = true
	}

	var actuales []models.RolPermiso
	if err := helpers.ConsultarLista(fmt.Sprintf("%s/rol_permiso?query=id_rol:%d&limit=1000", helpers.UrlCrudAuth, idRol), &actuales); err != nil {
		return nil, err
	}

	yaEsta := map[int]bool{}
	for _, actual := range actuales {
		if actual.IdPermiso == nil {
			continue
		}
		yaEsta[actual.IdPermiso.Id] = true
		if actual.Activo == quiere[actual.IdPermiso.Id] {
			continue
		}
		actual.Activo = quiere[actual.IdPermiso.Id]
		if err := helpers.Actualizar(fmt.Sprintf("%s/rol_permiso/%d", helpers.UrlCrudAuth, actual.Id), actual); err != nil {
			return nil, err
		}
	}

	for id := range quiere {
		if yaEsta[id] {
			continue
		}
		nuevo := models.RolPermiso{IdRol: &models.Ref{Id: idRol}, IdPermiso: &models.Ref{Id: id}, Activo: true}
		if err := helpers.Crear(helpers.UrlCrudAuth+"/rol_permiso", nuevo, nil); err != nil {
			return nil, err
		}
	}

	// Quienes tienen este rol traen los permisos viejos en su token: deben entrar de nuevo
	cerrarSesionesDelRol(idRol)

	RegistrarActividad(idAdmin, "PERMISOS_ROL",
		fmt.Sprintf("Rol %s: %d de %d permisos, por el administrador con id %d", rol.NombreRol, len(quiere), len(permisos), idAdmin), "auth.rol_permiso")

	return map[string]interface{}{
		"mensaje":  "Permisos guardados. Quienes tienen este rol deben iniciar sesion de nuevo.",
		"id":       idRol,
		"permisos": len(quiere),
	}, nil
}

// cerrarSesionesDelRol cierra las sesiones abiertas de los usuarios que tienen ese rol.
func cerrarSesionesDelRol(idRol int) {

	var asignaciones []models.UsuarioRol
	helpers.ConsultarLista(fmt.Sprintf("%s/usuario_rol?query=id_rol:%d,activo:true&limit=10000", helpers.UrlCrudAuth, idRol), &asignaciones)

	for _, asignacion := range asignaciones {
		if asignacion.IdUsuario != nil {
			helpers.CerrarSesionesDeUsuario(asignacion.IdUsuario.Id)
		}
	}
}

// permisosDelUsuario junta los permisos de todos sus roles ("usuarios.ver", ...).
// Van dentro del token, asi el filtro no consulta la base en cada peticion.
func permisosDelUsuario(idUsuario int) ([]string, error) {

	var asignaciones []models.UsuarioRol
	if err := helpers.ConsultarLista(fmt.Sprintf("%s/usuario_rol?query=id_usuario:%d,activo:true&limit=100", helpers.UrlCrudAuth, idUsuario), &asignaciones); err != nil {
		return nil, err
	}

	catalogo, err := todosLosPermisos()
	if err != nil {
		return nil, err
	}
	clavePorId := map[int]string{}
	for _, p := range catalogo {
		clavePorId[p.Id] = clavePermiso(p)
	}

	permisos := []string{}
	yaEsta := map[string]bool{}

	for _, asignacion := range asignaciones {
		if asignacion.IdRol == nil {
			continue
		}

		var delRol []models.RolPermiso
		if err := helpers.ConsultarLista(fmt.Sprintf("%s/rol_permiso?query=id_rol:%d,activo:true&limit=1000", helpers.UrlCrudAuth, asignacion.IdRol.Id), &delRol); err != nil {
			return nil, err
		}

		for _, rp := range delRol {
			if rp.IdPermiso == nil {
				continue
			}
			clave := clavePorId[rp.IdPermiso.Id]
			if clave != "" && !yaEsta[clave] {
				yaEsta[clave] = true
				permisos = append(permisos, clave)
			}
		}
	}

	return permisos, nil
}

// quitarPermisos desactiva todos los permisos de un rol.
func quitarPermisos(idRol int) error {

	var actuales []models.RolPermiso
	if err := helpers.ConsultarLista(fmt.Sprintf("%s/rol_permiso?query=id_rol:%d,activo:true&limit=1000", helpers.UrlCrudAuth, idRol), &actuales); err != nil {
		return err
	}

	for _, actual := range actuales {
		actual.Activo = false
		if err := helpers.Actualizar(fmt.Sprintf("%s/rol_permiso/%d", helpers.UrlCrudAuth, actual.Id), actual); err != nil {
			return err
		}
	}

	return nil
}

// EliminarRol no borra: lo deja inactivo. Solo si no es del sistema y nadie lo tiene.
func EliminarRol(idAdmin int, idRol int) (map[string]interface{}, error) {

	rol, err := buscarRol(idRol)
	if err != nil {
		return nil, err
	}
	if rolesDelSistema[rol.NombreRol] {
		return nil, helpers.NuevoError(http.StatusBadRequest, "Este rol es del sistema y no se puede eliminar")
	}

	var usuariosRol []models.UsuarioRol
	if err := helpers.ConsultarLista(fmt.Sprintf("%s/usuario_rol?query=id_rol:%d,activo:true&limit=1", helpers.UrlCrudAuth, idRol), &usuariosRol); err != nil {
		return nil, err
	}
	if len(usuariosRol) > 0 {
		return nil, helpers.NuevoError(http.StatusConflict, "El rol tiene usuarios asignados. Cambiales el rol antes de eliminarlo.")
	}

	rol.Activo = false
	if err := helpers.Actualizar(fmt.Sprintf("%s/rol/%d", helpers.UrlCrudAuth, idRol), rol); err != nil {
		return nil, err
	}

	RegistrarActividad(idAdmin, "ELIMINAR_ROL", fmt.Sprintf("Rol %s eliminado por el administrador con id %d", rol.NombreRol, idAdmin), "auth.rol")

	return map[string]interface{}{"mensaje": "Rol eliminado", "id": idRol}, nil
}
