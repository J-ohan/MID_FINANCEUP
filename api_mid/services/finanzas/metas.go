// GUÍA: SERVICE: valida y guarda metas y abonos en crud_finanzas.

package finanzas

import (
<<<<<<< HEAD
<<<<<<< HEAD
	"fmt"
	"math"
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// METAS DE AHORRO (tabla meta)
<<<<<<< HEAD
<<<<<<< HEAD
// GET /v1/metas/usuario/:id
// PUT /v1/metas/:id/abono
//
// Crear, editar o borrar una meta no esta aqui: la pagina lo hace
// directo en crud_finanzas (/v1/meta), como dice la guia.
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// GET    /v1/metas/usuario/:id
// POST   /v1/metas
// PUT    /v1/metas/:id
// DELETE /v1/metas/:id
// PUT    /v1/metas/:id/abono
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// ============================================================

// armarMeta pasa una meta al formato de la pagina y calcula:
//   - porcentaje: cuanto lleva de su objetivo (maximo 100).
//     Ejemplo: lleva 250 de 1000 -> 25 %.
//   - cumplida: si ya ahorro lo que queria.
func armarMeta(meta models.Meta) map[string]interface{} {

	porcentaje := 0.0
	if meta.MontoObjetivo > 0 {
		porcentaje = math.Min(100, math.Round(meta.MontoActual/meta.MontoObjetivo*100))
	}

	return map[string]interface{}{
<<<<<<< HEAD
<<<<<<< HEAD
		"id":         meta.Id,
		"nombre":     meta.Nombre,
		"icono":      meta.Icono,
		"actual":     meta.MontoActual,
		"objetivo":   meta.MontoObjetivo,
		"porcentaje": porcentaje,
		"cumplida":   meta.MontoObjetivo > 0 && meta.MontoActual >= meta.MontoObjetivo,
	}
}

=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		"id":          meta.Id,
		"nombre":      meta.Nombre,
		"icono":       meta.Icono,
		"actual":      meta.MontoActual,
		"objetivo":    meta.MontoObjetivo,
		"porcentaje":  porcentaje,
		"cumplida":    meta.MontoObjetivo > 0 && meta.MontoActual >= meta.MontoObjetivo,
		"fechaLimite": fechaOVacio(meta.FechaLimite),
	}
}

// fechaOVacio pasa una fecha a AAAA-MM-DD, o "" si no tiene.
func fechaOVacio(fecha time.Time) string {
	if fecha.Year() <= 1 {
		return ""
	}
	return fecha.Format("2006-01-02")
}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// MetasUsuario devuelve las metas del usuario con su porcentaje, cuantas
// estan cumplidas y los totales (todo lo ahorrado y todo lo que quiere ahorrar).
func MetasUsuario(idUsuario int) (map[string]interface{}, error) {

	// 0. El usuario debe existir
	if err := usuarioExiste(idUsuario); err != nil {
		return nil, err
	}

	// 1. Pedir al CRUD las metas activas del usuario
	var metas []models.Meta

	if err := helpers.ConsultarLista(fmt.Sprintf("%s/meta?query=id_usuario:%d,activo:true&limit=1000", helpers.UrlCrudFinanzas, idUsuario), &metas); err != nil {
		return nil, err
	}

	// 2. Armar cada meta y sumar los totales
	lista := []map[string]interface{}{}
	totalAhorrado := 0.0
	totalObjetivo := 0.0
	cumplidas := 0

	for _, meta := range metas {

		item := armarMeta(meta)

		if item["cumplida"].(bool) {
			cumplidas++
		}

		totalAhorrado += meta.MontoActual
		totalObjetivo += meta.MontoObjetivo

		lista = append(lista, item)
	}

	return map[string]interface{}{
		"metas":          lista,
		"total_ahorrado": totalAhorrado,
		"total_objetivo": totalObjetivo,
		"cumplidas":      cumplidas,
	}, nil
}

// AbonarMeta suma dinero a lo que lleva ahorrado una meta.
//
// Ojo: el PUT del CRUD reemplaza el registro COMPLETO. Por eso primero
// se trae la meta entera (en un map, para no perder ningun campo), se
// cambia solo MontoActual y se manda todo de vuelta.
// idUsuario es el dueno que debe tener la meta (0 si lo pide un admin).
func AbonarMeta(idMeta int, valor float64, idUsuario int) (map[string]interface{}, error) {

	// 1. El id de la meta y el abono deben ser mayores a 0
	if idMeta <= 0 {
		return nil, errIdMeta
	}

	if valor <= 0 {
		return nil, errValorAbono
	}

<<<<<<< HEAD
<<<<<<< HEAD
	// 2. Traer la meta completa (404 si no existe)
	var meta map[string]interface{}
	direccion := fmt.Sprintf("%s/meta/%d", helpers.UrlCrudFinanzas, idMeta)

	if err := helpers.ConsultarUno(direccion, &meta, mensajeMetaNoExiste); err != nil {
		return nil, err
	}

	// Una meta de otro usuario se trata como si no existiera
	if dueno, _ := meta["IdUsuario"].(float64); idUsuario > 0 && int(dueno) != idUsuario {
		return nil, errMetaBorrada
	}

	// Una meta borrada (Activo = false) no recibe abonos
	if activa, _ := meta["Activo"].(bool); !activa {
		return nil, errMetaBorrada
	}

=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	// 2. Traer la meta completa (404 si no existe, esta borrada o es de otro)
	meta, direccion, err := registroDelUsuario("meta", idMeta, idUsuario, mensajeMetaNoExiste)

	if err != nil {
		return nil, err
	}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	// 3. Sumar el abono a lo que ya llevaba
	actual, _ := meta["MontoActual"].(float64)
	meta["MontoActual"] = actual + valor

	// 4. Guardar la meta completa con el nuevo valor
	if err := helpers.Actualizar(direccion, meta); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"id":       idMeta,
		"actual":   meta["MontoActual"],
		"objetivo": meta["MontoObjetivo"],
	}, nil
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

// validarMeta revisa los datos del formulario "Nueva meta" / "Editar meta"
// (los limites son los de la tabla en la base de datos) y devuelve la
// fecha limite ya leida (vacia si no llego).
func validarMeta(datos models.DatosMeta) (time.Time, error) {

	nombre := strings.TrimSpace(datos.Nombre)

	if nombre == "" || utf8.RuneCountInString(nombre) > 120 {
		return time.Time{}, errNombreMeta
	}

	if datos.Objetivo <= 0 {
		return time.Time{}, errObjetivoMeta
	}

	if datos.Actual < 0 {
		return time.Time{}, errActualMeta
	}

	if utf8.RuneCountInString(datos.Icono) > 50 || utf8.RuneCountInString(datos.Color) > 20 {
		return time.Time{}, errIconoOColor
	}

	// La fecha limite es opcional
	if strings.TrimSpace(datos.FechaLimite) == "" {
		return time.Time{}, nil
	}

	fecha, err := time.Parse("2006-01-02", strings.TrimSpace(datos.FechaLimite))

	if err != nil {
		return time.Time{}, errFechaLimite
	}

	return fecha, nil
}

// CrearMeta guarda una meta nueva a nombre de idUsuario (el del token).
func CrearMeta(idUsuario int, datos models.DatosMeta) (map[string]interface{}, error) {

	// 1. El usuario debe existir y los datos deben estar bien
	if err := usuarioExiste(idUsuario); err != nil {
		return nil, err
	}

	fechaLimite, err := validarMeta(datos)

	if err != nil {
		return nil, err
	}

	// 2. Guardar; el CRUD responde la meta con su Id
	meta := models.Meta{
		IdUsuario:     idUsuario,
		Nombre:        strings.TrimSpace(datos.Nombre),
		Descripcion:   strings.TrimSpace(datos.Descripcion),
		MontoObjetivo: datos.Objetivo,
		MontoActual:   datos.Actual,
		FechaLimite:   fechaLimite,
		Icono:         strings.TrimSpace(datos.Icono),
		Color:         strings.TrimSpace(datos.Color),
		Activo:        true,
	}

	var creada models.Meta

	if err := helpers.Crear(helpers.UrlCrudFinanzas+"/meta", meta, &creada); err != nil {
		return nil, err
	}

	return armarMeta(creada), nil
}

// EditarMeta cambia los datos de una meta.
// idUsuario es el dueno que debe tener (0 si lo pide un admin).
func EditarMeta(idMeta int, idUsuario int, datos models.DatosMeta) (map[string]interface{}, error) {

	// 1. Traer la meta completa (404 si no existe o es de otra persona)
	registro, direccion, err := registroDelUsuario("meta", idMeta, idUsuario, mensajeMetaNoExiste)

	if err != nil {
		return nil, err
	}

	// 2. Revisar los datos nuevos
	fechaLimite, err := validarMeta(datos)

	if err != nil {
		return nil, err
	}

	// 3. Cambiar solo los campos del formulario y guardar todo
	registro["Nombre"] = strings.TrimSpace(datos.Nombre)
	registro["Descripcion"] = strings.TrimSpace(datos.Descripcion)
	registro["MontoObjetivo"] = datos.Objetivo
	registro["MontoActual"] = datos.Actual
	registro["Icono"] = strings.TrimSpace(datos.Icono)
	registro["Color"] = strings.TrimSpace(datos.Color)

	// Si no llega fecha, se deja la que tenia
	if !fechaLimite.IsZero() {
		registro["FechaLimite"] = fechaLimite
	}

	if err := helpers.Actualizar(direccion, registro); err != nil {
		return nil, err
	}

	// 4. Responder la meta como queda, con su porcentaje
	//    (el map se pasa a models.Meta con json para reusar armarMeta)
	var meta models.Meta
	texto, _ := json.Marshal(registro)
	json.Unmarshal(texto, &meta)

	return armarMeta(meta), nil
}

// BorrarMeta deja la meta como borrada (Activo = false).
func BorrarMeta(idMeta int, idUsuario int) (map[string]interface{}, error) {

	if err := borrarRegistro("meta", idMeta, idUsuario, mensajeMetaNoExiste); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Meta eliminada", "id": idMeta}, nil
}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
