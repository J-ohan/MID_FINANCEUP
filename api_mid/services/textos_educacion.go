package services

import (
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// TEXTOS EDITABLES DE EDUCACION (tabla texto_pagina)
// Las claves las crea la migracion 13; el panel solo cambia el valor.
// ============================================================

func textosEducacionDelCrud() ([]models.TextoPaginaEducacion, error) {
	lista := []models.TextoPaginaEducacion{}
	err := helpers.ConsultarListaEducacion(helpers.UrlCrudEducacion+"/texto_pagina?sortby=Clave&order=asc&limit=-1", &lista)
	return lista, err
}

// TextosEducacion devuelve un mapa clave -> valor para la pagina publica.
func TextosEducacion() (map[string]string, error) {
	lista, err := textosEducacionDelCrud()
	if err != nil {
		return nil, err
	}
	textos := map[string]string{}
	for _, texto := range lista {
		textos[texto.Clave] = texto.Valor
	}
	return textos, nil
}

func datosTexto(texto models.TextoPaginaEducacion) map[string]interface{} {
	return map[string]interface{}{
		"clave":              texto.Clave,
		"valor":              texto.Valor,
		"descripcion":        texto.Descripcion,
		"fecha_modificacion": texto.FechaModificacion.Format("2006-01-02 15:04"),
	}
}

// TextosEducacionAdmin devuelve la lista con descripcion para el panel.
func TextosEducacionAdmin() ([]map[string]interface{}, error) {
	lista, err := textosEducacionDelCrud()
	if err != nil {
		return nil, err
	}
	filas := []map[string]interface{}{}
	for _, texto := range lista {
		filas = append(filas, datosTexto(texto))
	}
	return filas, nil
}

func buscarTextoEducacion(clave string) (models.TextoPaginaEducacion, error) {
	var lista []models.TextoPaginaEducacion
	if err := helpers.ConsultarListaEducacion(helpers.UrlCrudEducacion+"/texto_pagina?query=clave:"+url.QueryEscape(clave)+"&limit=1", &lista); err != nil {
		return models.TextoPaginaEducacion{}, err
	}
	if len(lista) == 0 {
		return models.TextoPaginaEducacion{}, helpers.NuevoError(http.StatusNotFound, "Ese texto no existe")
	}
	return lista[0], nil
}

// TextoEducacionAdmin trae un texto por su clave.
func TextoEducacionAdmin(clave string) (map[string]interface{}, error) {
	texto, err := buscarTextoEducacion(clave)
	if err != nil {
		return nil, err
	}
	return datosTexto(texto), nil
}

// EditarTextoEducacion cambia solo el valor de un texto que ya existe.
func EditarTextoEducacion(clave string, valor string) (map[string]interface{}, error) {
	valor = strings.TrimSpace(valor)
	if valor == "" || utf8.RuneCountInString(valor) > 2000 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "Escribe un texto de hasta 2000 caracteres")
	}
	texto, err := buscarTextoEducacion(clave)
	if err != nil {
		return nil, err
	}
	texto.Valor = valor
	if err := guardar("texto_pagina", texto.Id, texto); err != nil {
		return nil, err
	}
	return map[string]interface{}{"mensaje": "Texto actualizado", "clave": clave}, nil
}
