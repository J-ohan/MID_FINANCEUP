package services

import (
	"fmt"
	"math"
	"net/http"
	"strings"
<<<<<<< HEAD
<<<<<<< HEAD
=======
	"time"
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
	"time"
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// SERVICE DE ALIANZAS (crud_negocio)
// Aqui esta la logica: unir ofertas con su aliado y detalles,
// validar la solicitud y calcular la cuota.
// ============================================================

// datosOferta es como la pagina muestra una oferta.
func datosOferta(producto models.ProductoCrediticio, banco models.Banco, textos map[string][]string) map[string]interface{} {
	return map[string]interface{}{
<<<<<<< HEAD
		"id":             producto.Id,
		"slug":           producto.Slug,
<<<<<<< HEAD
=======
		"id_aliado":      banco.Id,
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
		"aliado":         banco.NombreBanco,
		"tipo":           banco.TipoAliado,
		"logo_texto":     banco.LogoTexto,
		"logo_fondo":     banco.LogoFondo,
<<<<<<< HEAD
=======
		"url_logo":       banco.UrlLogo,
		"url_imagen":     producto.UrlImagen,
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
		"categoria":      producto.NombreProducto,
		"descripcion":    producto.Descripcion,
		"promesa":        producto.Promesa,
		"meta":           producto.Vigencia,
		"familia":        producto.Familia,
		"beneficio":      producto.Beneficio,
		"tasa_desde":     producto.TasaMinima,
<<<<<<< HEAD
		"monto_maximo":   producto.MontoMaximo,
=======
		"monto_minimo":   producto.MontoMinimo,
		"monto_maximo":   producto.MontoMaximo,
		"plazo_minimo":   producto.PlazoMinimo,
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
		"plazo_maximo":   producto.PlazoMaximo,
		"aprobacion":     producto.TiempoAprobacion,
		"calificacion":   producto.Calificacion,
		"usuarios":       producto.Usuarios,
		"compatibilidad": producto.Compatibilidad,
		"destacada":      producto.Destacada,
		"cta_primaria":   producto.CtaPrimaria,
		"cta_secundaria": producto.CtaSecundaria,
		"etiquetas":      textos["etiqueta"],
		"perfiles":       textos["perfil"],
		"requisitos":     textos["requisito"],
	}
}

<<<<<<< HEAD
// Ofertas: productos + su aliado + etiquetas, perfiles y requisitos.
=======
=======
		"id":               producto.Id,
		"slug":             producto.Slug,
		"id_aliado":        banco.Id,
		"aliado":           banco.NombreBanco,
		"tipo":             banco.TipoAliado,
		"logo_texto":       banco.LogoTexto,
		"logo_fondo":       banco.LogoFondo,
		"url_logo":         banco.UrlLogo,
		"url_imagen":       producto.UrlImagen,
		"categoria":        producto.NombreProducto,
		"descripcion":      producto.Descripcion,
		"promesa":          producto.Promesa,
		"meta":             producto.Vigencia,
		"familia":          producto.Familia,
		"beneficio":        producto.Beneficio,
		"tasa_maxima":      producto.TasaMaxima,
		"requisitos_texto": producto.Requisitos,
		"tasa_desde":       producto.TasaMinima,
		"monto_minimo":     producto.MontoMinimo,
		"monto_maximo":     producto.MontoMaximo,
		"plazo_minimo":     producto.PlazoMinimo,
		"plazo_maximo":     producto.PlazoMaximo,
		"aprobacion":       producto.TiempoAprobacion,
		"compatibilidad":   producto.Compatibilidad,
		"destacada":        producto.Destacada,
		"cta_primaria":     producto.CtaPrimaria,
		"cta_secundaria":   producto.CtaSecundaria,
		"etiquetas":        textos["etiqueta"],
		"perfiles":         textos["perfil"],
		"requisitos":       textos["requisito"],
	}
}

>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
// bancosActivosAlianzas guarda por id solo los bancos que no estan retirados.
func bancosActivosAlianzas(bancos []models.Banco) map[int]models.Banco {
	porId := map[int]models.Banco{}
	for _, banco := range bancos {
		if banco.Activo {
			porId[banco.Id] = banco
		}
	}
	return porId
}

// aliadoActivo dice si el banco existe y no esta retirado.
func aliadoActivo(idBanco int) bool {
	var banco models.Banco
	if err := helpers.ConsultarUno(fmt.Sprintf("%s/banco/%d", helpers.UrlCrudNegocio, idBanco), &banco, "El aliado no existe"); err != nil {
		return false
	}
	return banco.Id != 0 && banco.Activo
}

// Ofertas: productos + su aliado + etiquetas, perfiles, requisitos,
// caracteristicas y tarifas (la pagina las muestra en la tarjeta y en el comparativo).
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
func Ofertas() ([]map[string]interface{}, error) {

	// 1. Productos activos, bancos y detalles
	var productos []models.ProductoCrediticio
	var bancos []models.Banco
	var detalles []models.ProductoDetalle

	if err := helpers.ConsultarLista(helpers.UrlCrudNegocio+"/producto_crediticio?query=activo:true&limit=1000", &productos); err != nil {
		return nil, err
	}

	if err := helpers.ConsultarLista(helpers.UrlCrudNegocio+"/banco?limit=1000", &bancos); err != nil {
		return nil, err
	}

	if err := helpers.ConsultarLista(helpers.UrlCrudNegocio+"/producto_detalle?query=activo:true&sortby=Orden&order=asc&limit=10000", &detalles); err != nil {
		return nil, err
	}

<<<<<<< HEAD
<<<<<<< HEAD
	// 2. Guardar bancos por id y detalles por producto y tipo
	bancoPorId := map[int]models.Banco{}
	for _, banco := range bancos {
		bancoPorId[banco.Id] = banco
	}

=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	var tarifas []models.ProductoTarifa

	if err := helpers.ConsultarLista(helpers.UrlCrudNegocio+"/producto_tarifa?query=activo:true&sortby=Orden&order=asc&limit=10000", &tarifas); err != nil {
		return nil, err
	}

	// 2. Guardar bancos activos por id; detalles y tarifas por producto
	bancoPorId := bancosActivosAlianzas(bancos)

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	// textos[idProducto][tipo] = lista de textos
	textos := map[int]map[string][]string{}

	for _, detalle := range detalles {
		idProducto := detalle.IdProducto.Id
		if textos[idProducto] == nil {
			textos[idProducto] = map[string][]string{}
		}
		textos[idProducto][detalle.Tipo] = append(textos[idProducto][detalle.Tipo], detalle.Texto)
	}

<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	tarifasPorProducto := map[int][]map[string]interface{}{}

	for _, tarifa := range tarifas {
		idProducto := tarifa.IdProducto.Id
		tarifasPorProducto[idProducto] = append(tarifasPorProducto[idProducto], map[string]interface{}{"concepto": tarifa.Concepto, "valor": tarifa.Valor})
	}

<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	// 3. Unir todo
	ofertas := []map[string]interface{}{}

	for _, producto := range productos {
<<<<<<< HEAD
<<<<<<< HEAD
		ofertas = append(ofertas, datosOferta(producto, bancoPorId[producto.IdBanco.Id], textos[producto.Id]))
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		// Si el aliado esta retirado, sus productos no se muestran
		banco, activo := bancoPorId[producto.IdBanco.Id]
		if !activo {
			continue
		}

		oferta := datosOferta(producto, banco, textos[producto.Id])
		oferta["caracteristicas"] = textos[producto.Id]["caracteristica"]
		oferta["tarifas"] = tarifasPorProducto[producto.Id]
		ofertas = append(ofertas, oferta)
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	}

	return ofertas, nil
}

// FichaOferta: oferta completa con caracteristicas, documentos, tarifas,
// preguntas y otras ofertas de la misma familia.
func FichaOferta(id int) (map[string]interface{}, error) {

	// 1. El producto y su banco
	var producto models.ProductoCrediticio

	if err := helpers.ConsultarUno(fmt.Sprintf("%s/producto_crediticio/%d", helpers.UrlCrudNegocio, id), &producto, "La oferta no existe"); err != nil {
		return nil, err
	}

	if !producto.Activo {
		return nil, helpers.NuevoError(http.StatusNotFound, "La oferta no existe")
	}

<<<<<<< HEAD
<<<<<<< HEAD
	banco := models.Banco{}
	helpers.ConsultarUno(fmt.Sprintf("%s/banco/%d", helpers.UrlCrudNegocio, producto.IdBanco.Id), &banco, "")
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	// Si el aliado esta retirado, la oferta tampoco se muestra
	var bancos []models.Banco
	helpers.ConsultarLista(helpers.UrlCrudNegocio+"/banco?query=activo:true&limit=1000", &bancos)
	bancoPorId := bancosActivosAlianzas(bancos)

	banco, activo := bancoPorId[producto.IdBanco.Id]
	if !activo {
		return nil, helpers.NuevoError(http.StatusNotFound, "La oferta no existe")
	}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

	// 2. Detalles separados por tipo
	var detalles []models.ProductoDetalle

	if err := helpers.ConsultarLista(fmt.Sprintf("%s/producto_detalle?query=id_producto:%d,activo:true&sortby=Orden&order=asc&limit=1000", helpers.UrlCrudNegocio, id), &detalles); err != nil {
		return nil, err
	}

	textos := map[string][]string{}
	for _, detalle := range detalles {
		textos[detalle.Tipo] = append(textos[detalle.Tipo], detalle.Texto)
	}

	// 3. Tarifas y preguntas
	var tarifas []models.ProductoTarifa
	var preguntas []models.ProductoPregunta

	if err := helpers.ConsultarLista(fmt.Sprintf("%s/producto_tarifa?query=id_producto:%d,activo:true&sortby=Orden&order=asc&limit=1000", helpers.UrlCrudNegocio, id), &tarifas); err != nil {
		return nil, err
	}

	if err := helpers.ConsultarLista(fmt.Sprintf("%s/producto_pregunta?query=id_producto:%d,activo:true&sortby=Orden&order=asc&limit=1000", helpers.UrlCrudNegocio, id), &preguntas); err != nil {
		return nil, err
	}

	listaTarifas := []map[string]interface{}{}
	for _, tarifa := range tarifas {
		listaTarifas = append(listaTarifas, map[string]interface{}{"concepto": tarifa.Concepto, "valor": tarifa.Valor})
	}

	listaPreguntas := []map[string]interface{}{}
	for _, pregunta := range preguntas {
		listaPreguntas = append(listaPreguntas, map[string]interface{}{"pregunta": pregunta.Pregunta, "respuesta": pregunta.Respuesta})
	}

	// 4. Otras ofertas de la misma familia
	var familia []models.ProductoCrediticio
	helpers.ConsultarLista(helpers.UrlCrudNegocio+"/producto_crediticio?query=activo:true,familia:"+producto.Familia+"&limit=1000", &familia)

	relacionadas := []map[string]interface{}{}
	for _, otro := range familia {
<<<<<<< HEAD
<<<<<<< HEAD
		if otro.Id != producto.Id {
=======
		if _, activo := bancoPorId[otro.IdBanco.Id]; otro.Id != producto.Id && activo {
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
		if _, activo := bancoPorId[otro.IdBanco.Id]; otro.Id != producto.Id && activo {
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
			relacionadas = append(relacionadas, map[string]interface{}{"id": otro.Id, "categoria": otro.NombreProducto, "tasa_desde": otro.TasaMinima})
		}
	}

	// 5. Armar la ficha
	ficha := datosOferta(producto, banco, textos)
<<<<<<< HEAD
<<<<<<< HEAD
	ficha["monto_minimo"] = producto.MontoMinimo
	ficha["plazo_minimo"] = producto.PlazoMinimo
=======
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	ficha["caracteristicas"] = textos["caracteristica"]
	ficha["documentos"] = textos["documento"]
	ficha["tarifas"] = listaTarifas
	ficha["preguntas"] = listaPreguntas
	ficha["relacionadas"] = relacionadas

	return ficha, nil
}

// RadicarSolicitud: valida y guarda la solicitud de credito (lead)
// con radicado SOL-xxxxxx y calcula la cuota estimada.
func RadicarSolicitud(datos models.DatosSolicitudCredito) (map[string]interface{}, error) {

	// 1. Validar los datos del solicitante
	if datos.Nombre == "" || datos.Documento == "" || datos.Celular == "" || !strings.Contains(datos.Correo, "@") {
		return nil, helpers.NuevoError(http.StatusBadRequest, "Faltan datos: nombre, documento, correo y celular son obligatorios")
	}

	if datos.Ingresos <= 0 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "Los ingresos mensuales deben ser mayores a 0")
	}

	if !datos.AceptaTerminos {
		return nil, helpers.NuevoError(http.StatusBadRequest, "Debes aceptar los terminos y la autorizacion de datos")
	}

	// 2. Revisar usuario y producto
	if _, err := BuscarUsuario(datos.IdUsuario); err != nil {
		return nil, err
	}

	var producto models.ProductoCrediticio

	if err := helpers.ConsultarUno(fmt.Sprintf("%s/producto_crediticio/%d", helpers.UrlCrudNegocio, datos.IdProducto), &producto, "El producto de credito no existe"); err != nil {
		return nil, err
	}

<<<<<<< HEAD
<<<<<<< HEAD
	if !producto.Activo {
=======
	if !producto.Activo || !aliadoActivo(producto.IdBanco.Id) {
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
	if !producto.Activo || !aliadoActivo(producto.IdBanco.Id) {
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
		return nil, helpers.NuevoError(http.StatusNotFound, "El producto de credito no existe")
	}

	// 3. Revisar que monto y plazo esten en el rango del producto
	if datos.Monto < producto.MontoMinimo || datos.Monto > producto.MontoMaximo {
		return nil, helpers.NuevoError(http.StatusBadRequest, fmt.Sprintf("El monto debe estar entre %.0f y %.0f", producto.MontoMinimo, producto.MontoMaximo))
	}

	sinPlazo := producto.Familia == "ahorro" && producto.PlazoMinimo == 0 && producto.PlazoMaximo == 0
	if !sinPlazo && (datos.PlazoMeses < 1 || datos.PlazoMeses > 145) {
		return nil, helpers.NuevoError(400, "El plazo debe estar entre 1 y 145 meses")
	}
	if datos.PlazoMeses < producto.PlazoMinimo || datos.PlazoMeses > producto.PlazoMaximo {
		return nil, helpers.NuevoError(http.StatusBadRequest, fmt.Sprintf("El plazo debe estar entre %d y %d meses", producto.PlazoMinimo, producto.PlazoMaximo))
	}

	// 4. Buscar un asesor del banco del producto
	var asesores []models.AsesorBancario
	helpers.ConsultarLista(fmt.Sprintf("%s/asesor_bancario?query=id_banco:%d,activo:true", helpers.UrlCrudNegocio, producto.IdBanco.Id), &asesores)

	// 5. Guardar la solicitud con su radicado
	solicitud := models.Lead{
		IdUsuario:            datos.IdUsuario,
		IdProducto:           &models.Ref{Id: producto.Id},
		Radicado:             "SOL-" + helpers.NumeroAleatorio(),
		TipoCredito:          producto.NombreProducto,
		MontoInteres:         datos.Monto,
		PlazoInteres:         datos.PlazoMeses,
		NombreSolicitante:    datos.Nombre,
		DocumentoSolicitante: datos.Documento,
		CorreoSolicitante:    datos.Correo,
		CelularSolicitante:   datos.Celular,
		IngresosMensuales:    datos.Ingresos,
		AceptaTerminos:       true,
		EstadoLead:           "nuevo",
		Activo:               true,
	}

	nombreAsesor := ""
	if len(asesores) > 0 {
		solicitud.IdAsesor = &models.Ref{Id: asesores[0].Id}
		nombreAsesor = asesores[0].Nombre + " " + asesores[0].Apellido
	}

	if err := helpers.Crear(helpers.UrlCrudNegocio+"/lead", solicitud, &solicitud); err != nil {
		return nil, err
	}

	// 6. Dejar registro de la actividad (crud_soporte)
	RegistrarActividad(datos.IdUsuario, "CREAR_SOLICITUD", fmt.Sprintf("Solicitud %s de %s por %.0f", solicitud.Radicado, producto.NombreProducto, datos.Monto), "negocio.lead")

<<<<<<< HEAD
<<<<<<< HEAD
	// 7. Cuota fija: cuota = monto * i / (1 - (1 + i)^-meses), con i = tasa anual / 12 / 100
	cuota := datos.Monto / float64(datos.PlazoMeses)

	i := producto.TasaMinima / 12 / 100
	if i > 0 {
		cuota = datos.Monto * i / (1 - math.Pow(1+i, float64(-datos.PlazoMeses)))
	}

	return map[string]interface{}{
		"id_solicitud":   solicitud.Id,
		"radicado":       solicitud.Radicado,
		"producto":       producto.NombreProducto,
		"monto":          datos.Monto,
		"plazo_meses":    datos.PlazoMeses,
		"cuota_estimada": math.Round(cuota*100) / 100,
		"estado":         "En estudio",
		"asesor":         nombreAsesor,
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	return map[string]interface{}{
		"fecha_generacion": solicitud.FechaGeneracion,
		"id_solicitud":     solicitud.Id,
		"radicado":         solicitud.Radicado,
		"producto":         producto.NombreProducto,
		"monto":            datos.Monto,
		"plazo_meses":      datos.PlazoMeses,
		"cuota_estimada":   cuotaEstimada(datos.Monto, datos.PlazoMeses, producto.TasaMinima),
		"estado":           "En estudio",
		"asesor":           nombreAsesor,
	}, nil
}

func cuotaEstimada(monto float64, meses int, tasaEA *float64) *float64 {
	cuota := 0.0
	if meses == 0 || monto == 0 {
		return &cuota
	}
	if tasaEA == nil {
		return nil
	}
	// Cuota fija: cuota = monto * i / (1 - (1 + i)^-meses)
	// i es la tasa mensual equivalente a la efectiva anual: (1 + EA)^(1/12) - 1
	cuota = monto / float64(meses)
	if *tasaEA > 0 {
		i := math.Pow(1+*tasaEA/100, 1.0/12) - 1
		cuota = monto * i / (1 - math.Pow(1+i, float64(-meses)))
	}
	cuota = math.Round(cuota)
	return &cuota
}

// CambiarEstadoSolicitud: el panel aprueba o rechaza una solicitud de credito
// (permiso alianzas.aprobar). Solo se decide sobre las que siguen en estudio.
func CambiarEstadoSolicitud(idSolicitud int, idRevisor int, datos models.DatosEstadoSolicitud) (map[string]interface{}, error) {

	estado := strings.TrimSpace(datos.Estado)
	if estado != "aprobado" && estado != "rechazado" {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El estado debe ser aprobado o rechazado")
	}

	var solicitud models.Lead
	url := fmt.Sprintf("%s/lead/%d", helpers.UrlCrudNegocio, idSolicitud)

	if err := helpers.ConsultarUno(url, &solicitud, "La solicitud no existe"); err != nil {
		return nil, err
	}
	if !solicitud.Activo {
		return nil, helpers.NuevoError(http.StatusNotFound, "La solicitud no existe")
	}

	// Ya decidida o cancelada: no se cambia
	if solicitud.EstadoLead != "nuevo" && solicitud.EstadoLead != "contactado" && solicitud.EstadoLead != "en_proceso" {
		return nil, helpers.NuevoError(http.StatusConflict, "La solicitud ya fue "+solicitud.EstadoLead)
	}

	solicitud.EstadoLead = estado
	solicitud.FechaContacto = time.Now().UTC()
	if observaciones := strings.TrimSpace(datos.Observaciones); observaciones != "" {
		solicitud.Observaciones = observaciones
	}

	if err := helpers.Actualizar(url, solicitud); err != nil {
		return nil, err
	}

	RegistrarActividad(solicitud.IdUsuario, "ESTADO_SOLICITUD",
		fmt.Sprintf("Solicitud %s %s por el usuario con id %d", solicitud.Radicado, estado, idRevisor), "negocio.lead")

	return map[string]interface{}{
		"id_solicitud": solicitud.Id,
		"radicado":     solicitud.Radicado,
		"estado":       estado,
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
	}, nil
}

// SolicitudesUsuario: solicitudes de credito de un usuario.
func SolicitudesUsuario(idUsuario int) ([]map[string]interface{}, error) {

	var solicitudes []models.Lead

	if err := helpers.ConsultarLista(fmt.Sprintf("%s/lead?query=id_usuario:%d,activo:true&limit=1000", helpers.UrlCrudNegocio, idUsuario), &solicitudes); err != nil {
		return nil, err
	}

	lista := []map[string]interface{}{}

	for _, solicitud := range solicitudes {
		lista = append(lista, map[string]interface{}{
			"id_solicitud":    solicitud.Id,
			"radicado":        solicitud.Radicado,
			"producto":        solicitud.TipoCredito,
			"monto":           solicitud.MontoInteres,
			"plazo_meses":     solicitud.PlazoInteres,
			"estado":          solicitud.EstadoLead,
			"fecha_solicitud": solicitud.FechaGeneracion,
		})
	}

	return lista, nil
}
<<<<<<< HEAD
<<<<<<< HEAD
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

// SolicitudesAdmin: todas las solicitudes de credito para el panel del
// administrador, con el nombre del producto y de su aliado (banco).
func SolicitudesAdmin() ([]map[string]interface{}, error) {

	// 1. Solicitudes, productos y bancos
	var solicitudes []models.Lead
	var productos []models.ProductoCrediticio
	var bancos []models.Banco

	if err := helpers.ConsultarLista(helpers.UrlCrudNegocio+"/lead?query=activo:true&sortby=Id&order=desc&limit=10000", &solicitudes); err != nil {
		return nil, err
	}

	if err := helpers.ConsultarLista(helpers.UrlCrudNegocio+"/producto_crediticio?limit=1000", &productos); err != nil {
		return nil, err
	}

	if err := helpers.ConsultarLista(helpers.UrlCrudNegocio+"/banco?limit=1000", &bancos); err != nil {
		return nil, err
	}

	// 2. Guardar productos y bancos por su id
	productoPorId := map[int]models.ProductoCrediticio{}
	for _, producto := range productos {
		productoPorId[producto.Id] = producto
	}

	bancoPorId := map[int]string{}
	for _, banco := range bancos {
		bancoPorId[banco.Id] = banco.NombreBanco
	}

	// 3. Armar la lista como la usa la pagina
	lista := []map[string]interface{}{}

	for _, solicitud := range solicitudes {

		producto := models.ProductoCrediticio{NombreProducto: solicitud.TipoCredito}
		aliado := ""

		if solicitud.IdProducto != nil {
			if p, existe := productoPorId[solicitud.IdProducto.Id]; existe {
				producto = p
				if p.IdBanco != nil {
					aliado = bancoPorId[p.IdBanco.Id]
				}
			}
		}

		lista = append(lista, map[string]interface{}{
			"id_solicitud": solicitud.Id,
			"radicado":     solicitud.Radicado,
			"nombre":       solicitud.NombreSolicitante,
			"correo":       solicitud.CorreoSolicitante,
			"producto":     producto.NombreProducto,
			"aliado":       aliado,
			"monto":        solicitud.MontoInteres,
			"plazo_meses":  solicitud.PlazoInteres,
			"fecha":        solicitud.FechaGeneracion.Format("2006-01-02"),
			"estado":       solicitud.EstadoLead,
		})
	}

	return lista, nil
}
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
