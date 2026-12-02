package services

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// FICHA COMERCIAL DE UNA OFERTA (solo admin: el filtro ya lo revisa)
// Filas de la ficha:
//   detalles  -> producto_detalle (caracteristica, requisito, documento, perfil, etiqueta)
//   tarifas   -> producto_tarifa (concepto y valor)
//   preguntas -> producto_pregunta (pregunta y respuesta)
// Retirar no borra: deja la fila con activo = false.
// ============================================================

// Tabla del CRUD de cada tipo de fila
var tablasFicha = map[string]string{
	"detalles":  "producto_detalle",
	"tarifas":   "producto_tarifa",
	"preguntas": "producto_pregunta",
}

// Tipos que acepta la tabla negocio.producto_detalle
var tiposDetalleAlianzas = map[string]bool{"caracteristica": true, "requisito": true, "documento": true, "perfil": true, "etiqueta": true}

// FilasFicha lista las filas activas de la oferta, en orden.
func FilasFicha(idOferta int, recurso string) ([]models.FilaFichaAdmin, error) {

	tabla, err := tablaFicha(recurso)
	if err != nil {
		return nil, err
	}

	if _, err := buscarProducto(idOferta); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/%s?query=id_producto:%d,activo:true&sortby=Orden&order=asc&limit=1000", helpers.UrlCrudNegocio, tabla, idOferta)
	filas := []models.FilaFichaAdmin{}

	switch recurso {
	case "detalles":
		var detalles []models.ProductoDetalle
		if err := helpers.ConsultarLista(url, &detalles); err != nil {
			return nil, err
		}
		for _, d := range detalles {
			filas = append(filas, models.FilaFichaAdmin{Id: d.Id, Tipo: d.Tipo, Texto: d.Texto, Orden: d.Orden, Activo: d.Activo})
		}
	case "tarifas":
		var tarifas []models.ProductoTarifa
		if err := helpers.ConsultarLista(url, &tarifas); err != nil {
			return nil, err
		}
		for _, t := range tarifas {
			filas = append(filas, models.FilaFichaAdmin{Id: t.Id, Concepto: t.Concepto, Valor: t.Valor, Orden: t.Orden, Activo: t.Activo})
		}
	default:
		var preguntas []models.ProductoPregunta
		if err := helpers.ConsultarLista(url, &preguntas); err != nil {
			return nil, err
		}
		for _, p := range preguntas {
			filas = append(filas, models.FilaFichaAdmin{Id: p.Id, Pregunta: p.Pregunta, Respuesta: p.Respuesta, Orden: p.Orden, Activo: p.Activo})
		}
	}

	return filas, nil
}

// GuardarFilaFicha crea (idFila = 0) o edita una fila de la oferta.
// Si no llega el orden, la fila nueva queda de ultima.
func GuardarFilaFicha(idOferta int, recurso string, idFila int, datos models.FilaFichaAdmin) (map[string]interface{}, error) {

	tabla, err := tablaFicha(recurso)
	if err != nil {
		return nil, err
	}

	if _, err := buscarProducto(idOferta); err != nil {
		return nil, err
	}

	if err := validarFilaFicha(recurso, &datos); err != nil {
		return nil, err
	}

	if datos.Orden <= 0 {
		actuales, _ := FilasFicha(idOferta, recurso)
		datos.Orden = len(actuales) + 1
	}

	// Fila nueva o la fila guardada (revisando que sea de esta oferta)
	var registro interface{}
	producto := &models.Ref{Id: idOferta}

	switch recurso {
	case "detalles":
		fila := models.ProductoDetalle{IdProducto: producto, Activo: true}
		if idFila > 0 {
			if err := buscarFilaFicha(tabla, idFila, &fila); err != nil {
				return nil, err
			}
			if err := revisarDuenoAlianzas(fila.IdProducto, fila.Activo, idOferta); err != nil {
				return nil, err
			}
		}
		fila.Tipo, fila.Texto, fila.Orden = datos.Tipo, datos.Texto, datos.Orden
		registro = fila
	case "tarifas":
		fila := models.ProductoTarifa{IdProducto: producto, Activo: true}
		if idFila > 0 {
			if err := buscarFilaFicha(tabla, idFila, &fila); err != nil {
				return nil, err
			}
			if err := revisarDuenoAlianzas(fila.IdProducto, fila.Activo, idOferta); err != nil {
				return nil, err
			}
		}
		fila.Concepto, fila.Valor, fila.Orden = datos.Concepto, datos.Valor, datos.Orden
		registro = fila
	default:
		fila := models.ProductoPregunta{IdProducto: producto, Activo: true}
		if idFila > 0 {
			if err := buscarFilaFicha(tabla, idFila, &fila); err != nil {
				return nil, err
			}
			if err := revisarDuenoAlianzas(fila.IdProducto, fila.Activo, idOferta); err != nil {
				return nil, err
			}
		}
		fila.Pregunta, fila.Respuesta, fila.Orden = datos.Pregunta, datos.Respuesta, datos.Orden
		registro = fila
	}

	if idFila == 0 {
		var creado map[string]interface{}
		if err := helpers.Crear(fmt.Sprintf("%s/%s", helpers.UrlCrudNegocio, tabla), registro, &creado); err != nil {
			return nil, err
		}
		return map[string]interface{}{"mensaje": "Fila creada", "id": creado["Id"]}, nil
	}

	// El CRUD reemplaza el registro: se manda la fila completa
	if err := helpers.Actualizar(fmt.Sprintf("%s/%s/%d", helpers.UrlCrudNegocio, tabla, idFila), registro); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Fila actualizada", "id": idFila}, nil
}

// RetirarFilaFicha deja la fila con activo = false (sale de la ficha publica).
func RetirarFilaFicha(idOferta int, recurso string, idFila int) (map[string]interface{}, error) {

	tabla, err := tablaFicha(recurso)
	if err != nil {
		return nil, err
	}

	if _, err := buscarProducto(idOferta); err != nil {
		return nil, err
	}

	var registro interface{}

	switch recurso {
	case "detalles":
		var fila models.ProductoDetalle
		if err := buscarFilaFicha(tabla, idFila, &fila); err != nil {
			return nil, err
		}
		if err := revisarDuenoAlianzas(fila.IdProducto, fila.Activo, idOferta); err != nil {
			return nil, err
		}
		fila.Activo = false
		registro = fila
	case "tarifas":
		var fila models.ProductoTarifa
		if err := buscarFilaFicha(tabla, idFila, &fila); err != nil {
			return nil, err
		}
		if err := revisarDuenoAlianzas(fila.IdProducto, fila.Activo, idOferta); err != nil {
			return nil, err
		}
		fila.Activo = false
		registro = fila
	default:
		var fila models.ProductoPregunta
		if err := buscarFilaFicha(tabla, idFila, &fila); err != nil {
			return nil, err
		}
		if err := revisarDuenoAlianzas(fila.IdProducto, fila.Activo, idOferta); err != nil {
			return nil, err
		}
		fila.Activo = false
		registro = fila
	}

	if err := helpers.Actualizar(fmt.Sprintf("%s/%s/%d", helpers.UrlCrudNegocio, tabla, idFila), registro); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Fila retirada", "id": idFila}, nil
}

// tablaFicha traduce detalles/tarifas/preguntas a la tabla del CRUD.
func tablaFicha(recurso string) (string, error) {
	tabla, existe := tablasFicha[recurso]
	if !existe {
		return "", helpers.NuevoError(http.StatusNotFound, "La ficha solo tiene detalles, tarifas y preguntas")
	}
	return tabla, nil
}

// buscarFilaFicha trae una fila del CRUD o responde 404.
func buscarFilaFicha(tabla string, idFila int, destino interface{}) error {
	return helpers.ConsultarUno(fmt.Sprintf("%s/%s/%d", helpers.UrlCrudNegocio, tabla, idFila), destino, "La fila no existe")
}

// revisarDueno: la fila debe ser de la oferta y no estar retirada.
func revisarDuenoAlianzas(producto *models.Ref, activo bool, idOferta int) error {
	if producto == nil || producto.Id != idOferta || !activo {
		return helpers.NuevoError(http.StatusNotFound, "La fila no existe en esta oferta")
	}
	return nil
}

// validarFilaFicha limpia los textos y revisa lo obligatorio de cada tipo de fila.
func validarFilaFicha(recurso string, datos *models.FilaFichaAdmin) error {

	if datos.Orden < 0 {
		return helpers.NuevoError(http.StatusBadRequest, "El orden no puede ser negativo")
	}

	switch recurso {
	case "detalles":
		datos.Tipo = strings.ToLower(strings.TrimSpace(datos.Tipo))
		datos.Texto = strings.TrimSpace(datos.Texto)
		if !tiposDetalleAlianzas[datos.Tipo] {
			return helpers.NuevoError(http.StatusBadRequest, "El tipo debe ser caracteristica, requisito, documento, perfil o etiqueta")
		}
		if datos.Texto == "" || utf8.RuneCountInString(datos.Texto) > 255 {
			return helpers.NuevoError(http.StatusBadRequest, "El texto es obligatorio y puede tener maximo 255 letras")
		}
	case "tarifas":
		datos.Concepto = strings.TrimSpace(datos.Concepto)
		datos.Valor = strings.TrimSpace(datos.Valor)
		if datos.Concepto == "" || datos.Valor == "" {
			return helpers.NuevoError(http.StatusBadRequest, "El concepto y el valor de la tarifa son obligatorios")
		}
		if utf8.RuneCountInString(datos.Concepto) > 150 || utf8.RuneCountInString(datos.Valor) > 150 {
			return helpers.NuevoError(http.StatusBadRequest, "El concepto y el valor pueden tener maximo 150 letras")
		}
	default:
		datos.Pregunta = strings.TrimSpace(datos.Pregunta)
		datos.Respuesta = strings.TrimSpace(datos.Respuesta)
		if datos.Pregunta == "" || datos.Respuesta == "" {
			return helpers.NuevoError(http.StatusBadRequest, "La pregunta y la respuesta son obligatorias")
		}
		if utf8.RuneCountInString(datos.Pregunta) > 255 {
			return helpers.NuevoError(http.StatusBadRequest, "La pregunta puede tener maximo 255 letras")
		}
	}

	return nil
}
