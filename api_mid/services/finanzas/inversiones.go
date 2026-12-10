// GUÍA: SERVICE: valida y guarda inversiones y su historial en crud_finanzas.

package finanzas

import (
	"fmt"
	"log"
	"math"
	"sort"
<<<<<<< HEAD
<<<<<<< HEAD
=======
	"strings"
	"time"
	"unicode/utf8"
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
	"strings"
	"time"
	"unicode/utf8"
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// INVERSIONES (tablas inversion, nivel_riesgo e historial_inversion)
<<<<<<< HEAD
<<<<<<< HEAD
// GET /v1/inversiones/usuario/:id
//
// Crear, editar o borrar una inversion no esta aqui: la pagina lo
// hace directo en crud_finanzas (/v1/inversion), como dice la guia.
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// GET    /v1/inversiones/usuario/:id
// POST   /v1/inversiones
// PUT    /v1/inversiones/:id
// DELETE /v1/inversiones/:id
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// ============================================================

// riesgosPorId trae los niveles de riesgo (Bajo, Medio, Alto) y los
// guarda por su Id, para ponerle el nombre del riesgo a cada inversion.
func riesgosPorId() (map[int]string, error) {

	var niveles []models.NivelRiesgo

	if err := helpers.ConsultarLista(helpers.UrlCrudFinanzas+"/nivel_riesgo?limit=100", &niveles); err != nil {
		return nil, err
	}

	mapa := map[int]string{}
	for _, nivel := range niveles {
		mapa[nivel.Id] = nivel.Nombre
	}

	return mapa, nil
}

// armarInversion pasa una inversion al formato de la pagina,
// con el nombre de su nivel de riesgo.
func armarInversion(inversion models.Inversion, riesgoPorId map[int]string) map[string]interface{} {

	return map[string]interface{}{
		"id":          inversion.Id,
		"nombre":      inversion.Nombre,
		"monto":       inversion.Monto,
		"rendimiento": inversion.Rendimiento,
		"riesgo":      nombreRiesgo(inversion, riesgoPorId),
		"duracion":    inversion.Duracion,
	}
}

// nombreRiesgo devuelve "Bajo", "Medio", "Alto" o "" si no tiene.
func nombreRiesgo(inversion models.Inversion, riesgoPorId map[int]string) string {
	if inversion.IdNivelRiesgo == nil {
		return ""
	}
	return riesgoPorId[inversion.IdNivelRiesgo.Id]
}

// datosInversiones: todo lo que se carga de los CRUD para las inversiones
// de un usuario. Lo usan la pantalla (InversionesUsuario) y el Excel
// (ExportarInversiones), asi las dos muestran exactamente lo mismo.
type datosInversiones struct {
	inversiones []models.Inversion
	riesgoPorId map[int]string
	// historiales: por cada inversion, su valor en cada fecha ("2026-12-09" -> 1050000)
	historiales []map[string]float64
	avisos      []string
}

// cargarInversiones revisa el usuario y trae sus inversiones, los niveles
// de riesgo y el historial. Si el historial de alguna inversion no se puede
// traer, no se detiene: se agrega un aviso y la grafica sale con lo que hay.
func cargarInversiones(idUsuario int) (datosInversiones, error) {

	datos := datosInversiones{historiales: []map[string]float64{}, avisos: []string{}}

	// 0. El usuario debe existir
	if err := usuarioExiste(idUsuario); err != nil {
		return datos, err
	}

	// 1. Inversiones activas del usuario y niveles de riesgo
	if err := helpers.ConsultarLista(fmt.Sprintf("%s/inversion?query=id_usuario:%d,activo:true&limit=1000", helpers.UrlCrudFinanzas, idUsuario), &datos.inversiones); err != nil {
		return datos, err
	}

	riesgoPorId, err := riesgosPorId()

	if err != nil {
		return datos, err
	}

	datos.riesgoPorId = riesgoPorId

	// 2. El historial de cada inversion (para la grafica)
	for _, inversion := range datos.inversiones {

		var historial []models.HistorialInversion

		if err := helpers.ConsultarLista(fmt.Sprintf("%s/historial_inversion?query=id_inversion:%d,activo:true&limit=1000", helpers.UrlCrudFinanzas, inversion.Id), &historial); err != nil {
			if len(datos.avisos) == 0 {
				datos.avisos = append(datos.avisos, avisoGraficaInversiones)
			}
			continue
		}

		// Se guarda el historial de ESTA inversion por separado (ver grafica)
		valores := map[string]float64{}
		for _, punto := range historial {
			valores[punto.Fecha.Format("2006-01-02")] = punto.Valor
		}
		datos.historiales = append(datos.historiales, valores)
	}

	return datos, nil
}

// grafica devuelve el valor de TODO el portafolio en cada fecha que tenga
// algun punto, de la fecha mas vieja a la mas nueva.
//
// Ejemplo: el CDT vale 1.000.000 el dia 1 y las acciones 500.000 el dia 5.
// El dia 5 el portafolio vale 1.500.000 (el CDT sigue valiendo lo mismo),
// no solo 500.000. Por eso cada inversion aporta su ULTIMO valor conocido.
func (datos datosInversiones) grafica() []map[string]interface{} {

	// 1. Juntar todas las fechas que tienen algun punto, sin repetir
	unicas := map[string]bool{}
	for _, valores := range datos.historiales {
		for fecha := range valores {
			unicas[fecha] = true
		}
	}

	fechas := []string{}
	for fecha := range unicas {
		fechas = append(fechas, fecha)
	}
	sort.Strings(fechas) // "2026-11-30" < "2026-12-01": el texto AAAA-MM-DD se ordena como fecha

	// 2. En cada fecha, sumar el ultimo valor conocido de cada inversion
	puntos := []map[string]interface{}{}
	for _, fecha := range fechas {
		total := 0.0
		for _, valores := range datos.historiales {
			total += ultimoValorHasta(valores, fecha)
		}
		puntos = append(puntos, map[string]interface{}{"fecha": fecha, "valor": total})
	}

	return puntos
}

// ultimoValorHasta devuelve el valor mas reciente de una inversion en esa
// fecha o antes. Si la inversion todavia no tenia puntos, devuelve 0.
func ultimoValorHasta(valores map[string]float64, fecha string) float64 {
	ultimaFecha := ""
	valor := 0.0
	for f, v := range valores {
		if f <= fecha && f > ultimaFecha {
			ultimaFecha = f
			valor = v
		}
	}
	return valor
}

// guardarPuntoHistorial anota cuanto vale una inversion HOY en historial_inversion
// (de ahi sale la grafica "Como ha crecido"). La tabla permite un solo punto por
// inversion y por dia: si ya hay uno de hoy se cambia su valor; si no, se crea.
// Si falla, la inversion ya quedo guardada: solo se anota en la consola del MID.
func guardarPuntoHistorial(idInversion int, valor float64) {

	hoy := time.Now().Format("2006-01-02")

	// 1. Buscar si la inversion ya tiene un punto de hoy
	var puntos []map[string]interface{}
	url := fmt.Sprintf("%s/historial_inversion?query=id_inversion:%d&limit=1000", helpers.UrlCrudFinanzas, idInversion)

	if err := helpers.ConsultarLista(url, &puntos); err != nil {
		log.Println("No se pudo leer el historial de la inversion", idInversion, err)
		return
	}

	for _, punto := range puntos {
		fecha, _ := punto["Fecha"].(string)
		id, _ := punto["Id"].(float64)

		if strings.HasPrefix(fecha, hoy) && id > 0 {
			// 2a. Ya hay punto de hoy: se cambia solo el valor (el registro completo
			//     se manda de vuelta para no borrar sus otros datos)
			punto["Valor"] = valor
			punto["Activo"] = true

			if err := helpers.Actualizar(fmt.Sprintf("%s/historial_inversion/%d", helpers.UrlCrudFinanzas, int(id)), punto); err != nil {
				log.Println("No se pudo actualizar el historial de la inversion", idInversion, err)
			}
			return
		}
	}

	// 2b. No hay punto de hoy: se crea
	fecha, _ := time.Parse("2006-01-02", hoy)

	nuevo := models.HistorialInversion{
		IdInversion: &models.Ref{Id: idInversion},
		Fecha:       fecha,
		Valor:       valor,
		Activo:      true,
	}

	if err := helpers.Crear(helpers.UrlCrudFinanzas+"/historial_inversion", nuevo, nil); err != nil {
		log.Println("No se pudo guardar el historial de la inversion", idInversion, err)
	}
}

// totales suma lo invertido (balance) y lo ganado (rendimiento).
func (datos datosInversiones) totales() (balance float64, rendimiento float64) {
	for _, inversion := range datos.inversiones {
		balance += inversion.Monto
		rendimiento += inversion.Rendimiento
	}
	return balance, rendimiento
}

// porcentajeDecimal: que % es "parte" de "total", con un decimal (0 si total es 0).
// Ejemplo: gano 50 sobre 1000 invertidos -> 5.0 %.
func porcentajeDecimal(parte float64, total float64) float64 {
	if total == 0 {
		return 0
	}
	return math.Round(parte/total*1000) / 10
}

// InversionesUsuario devuelve las inversiones del usuario con su riesgo,
// el balance (todo lo invertido), el rendimiento total, que porcentaje
// representa ese rendimiento y los puntos de la grafica de crecimiento.
func InversionesUsuario(idUsuario int) (map[string]interface{}, error) {

	datos, err := cargarInversiones(idUsuario)

	if err != nil {
		return nil, err
	}

	lista := []map[string]interface{}{}
	for _, inversion := range datos.inversiones {
		lista = append(lista, armarInversion(inversion, datos.riesgoPorId))
	}

	balance, rendimiento := datos.totales()

	resultado := map[string]interface{}{
		"inversiones":            lista,
		"balance":                balance,
		"rendimiento_total":      rendimiento,
		"rendimiento_porcentaje": porcentajeDecimal(rendimiento, balance),
		"grafica":                datos.grafica(),
	}

	// Solo si algo no se pudo cargar
	if len(datos.avisos) > 0 {
		resultado["avisos"] = datos.avisos
	}

	return resultado, nil
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

// validarInversion revisa los datos del formulario "Nueva inversion" /
// "Editar inversion" (los limites son los de la tabla) y devuelve el Id
// y el nombre del nivel de riesgo que eligio ("bajo" -> 1, "Bajo").
func validarInversion(datos models.DatosInversion) (int, string, error) {

	nombre := strings.TrimSpace(datos.Nombre)

	if nombre == "" || utf8.RuneCountInString(nombre) > 120 {
		return 0, "", errNombreInversion
	}

	if datos.Monto <= 0 {
		return 0, "", errMontoInversion
	}

	if utf8.RuneCountInString(datos.Duracion) > 30 {
		return 0, "", errDuracionLarga
	}

	// El riesgo llega por nombre y la tabla guarda su Id
	riesgoPorId, err := riesgosPorId()

	if err != nil {
		return 0, "", err
	}

	for id, nombreRiesgo := range riesgoPorId {
		if strings.EqualFold(nombreRiesgo, strings.TrimSpace(datos.Riesgo)) {
			return id, nombreRiesgo, nil
		}
	}

	return 0, "", errRiesgo
}

// CrearInversion guarda una inversion nueva a nombre de idUsuario (el del token).
func CrearInversion(idUsuario int, datos models.DatosInversion) (map[string]interface{}, error) {

	// 1. El usuario debe existir y los datos deben estar bien
	if err := usuarioExiste(idUsuario); err != nil {
		return nil, err
	}

	idRiesgo, riesgo, err := validarInversion(datos)

	if err != nil {
		return nil, err
	}

	// 2. Guardar; empieza hoy. El CRUD responde la inversion con su Id
	inversion := models.Inversion{
		IdUsuario:     idUsuario,
		IdNivelRiesgo: &models.Ref{Id: idRiesgo},
		Nombre:        strings.TrimSpace(datos.Nombre),
		Monto:         datos.Monto,
		Rendimiento:   datos.Rendimiento,
		Duracion:      strings.TrimSpace(datos.Duracion),
		FechaInicio:   time.Now(),
		Activo:        true,
	}

	var creada models.Inversion

	if err := helpers.Crear(helpers.UrlCrudFinanzas+"/inversion", inversion, &creada); err != nil {
		return nil, err
	}

	// 3. Primer punto de la grafica: hoy vale lo que se puso mas lo que rinde
	guardarPuntoHistorial(creada.Id, datos.Monto+datos.Rendimiento)

	return armarInversion(creada, map[int]string{idRiesgo: riesgo}), nil
}

// EditarInversion cambia los datos de una inversion.
// idUsuario es el dueno que debe tener (0 si lo pide un admin).
func EditarInversion(idInversion int, idUsuario int, datos models.DatosInversion) (map[string]interface{}, error) {

	// 1. Traer la inversion completa (404 si no existe o es de otro)
	registro, direccion, err := registroDelUsuario("inversion", idInversion, idUsuario, mensajeInversionNoExiste)

	if err != nil {
		return nil, err
	}

	// 2. Revisar los datos nuevos
	idRiesgo, riesgo, err := validarInversion(datos)

	if err != nil {
		return nil, err
	}

	// 3. Cambiar solo los campos del formulario y guardar todo
	registro["Nombre"] = strings.TrimSpace(datos.Nombre)
	registro["Monto"] = datos.Monto
	registro["Rendimiento"] = datos.Rendimiento
	registro["Duracion"] = strings.TrimSpace(datos.Duracion)
	registro["IdNivelRiesgo"] = models.Ref{Id: idRiesgo}

	if err := helpers.Actualizar(direccion, registro); err != nil {
		return nil, err
	}

	// 4. Nuevo punto de la grafica con lo que vale hoy (si ya habia uno de hoy, se cambia)
	guardarPuntoHistorial(idInversion, datos.Monto+datos.Rendimiento)

	return map[string]interface{}{
		"id":          idInversion,
		"nombre":      registro["Nombre"],
		"monto":       datos.Monto,
		"rendimiento": datos.Rendimiento,
		"riesgo":      riesgo,
		"duracion":    registro["Duracion"],
	}, nil
}

// BorrarInversion deja la inversion como borrada (Activo = false).
func BorrarInversion(idInversion int, idUsuario int) (map[string]interface{}, error) {

	if err := borrarRegistro("inversion", idInversion, idUsuario, mensajeInversionNoExiste); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Inversion eliminada", "id": idInversion}, nil
}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
