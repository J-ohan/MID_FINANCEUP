package services

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// TEXTOS EDITABLES DE LAS PAGINAS DE ALIANZAS (negocio.texto_pagina)
// El publico los lee como mapa clave -> valor; el admin solo cambia el
// valor de las claves que ya existen (no crea ni borra claves).
// ============================================================

// Las claves solo llevan minusculas, numeros y guion bajo
var claveTextoAlianzas = regexp.MustCompile(`^[a-z0-9_]+$`)

// TextosAlianzas devuelve el mapa clave -> valor para las paginas publicas.
func TextosAlianzas() (map[string]string, error) {

	textos, err := listaTextosAlianzas()
	if err != nil {
		return nil, err
	}

	mapa := map[string]string{}
	for _, texto := range textos {
		mapa[texto.Clave] = texto.Valor
	}

	return mapa, nil
}

// TextosAlianzasAdmin devuelve cada texto con su descripcion para el panel.
func TextosAlianzasAdmin() ([]map[string]interface{}, error) {

	textos, err := listaTextosAlianzas()
	if err != nil {
		return nil, err
	}

	lista := []map[string]interface{}{}
	for _, texto := range textos {
		lista = append(lista, datosTextoAlianzas(texto))
	}

	return lista, nil
}

// TextoAlianzasAdmin trae un texto por su clave.
func TextoAlianzasAdmin(clave string) (map[string]interface{}, error) {

	texto, err := buscarTextoAlianzas(clave)
	if err != nil {
		return nil, err
	}

	return datosTextoAlianzas(texto), nil
}

// EditarTextoAlianzas cambia el valor de una clave que ya existe.
func EditarTextoAlianzas(clave string, datos models.DatosTextoAlianzas) (map[string]interface{}, error) {

	datos.Valor = strings.TrimSpace(datos.Valor)
	if datos.Valor == "" || utf8.RuneCountInString(datos.Valor) > 1000 {
		return nil, helpers.NuevoError(http.StatusBadRequest, "El texto es obligatorio y puede tener maximo 1000 letras")
	}

	texto, err := buscarTextoAlianzas(clave)
	if err != nil {
		return nil, err
	}

	texto.Valor = datos.Valor

	// El CRUD reemplaza el registro: se manda el texto completo
	if err := helpers.Actualizar(fmt.Sprintf("%s/texto_pagina/%d", helpers.UrlCrudNegocio, texto.Id), texto); err != nil {
		return nil, err
	}

	return map[string]interface{}{"mensaje": "Texto actualizado", "clave": clave}, nil
}

// datosTextoAlianzas es como el panel muestra un texto.
func datosTextoAlianzas(texto models.TextoPaginaAlianzas) map[string]interface{} {
	return map[string]interface{}{
		"clave":              texto.Clave,
		"valor":              texto.Valor,
		"descripcion":        texto.Descripcion,
		"fecha_modificacion": texto.FechaModificacion.Format("2006-01-02 15:04"),
	}
}

// buscarTextoAlianzas trae el texto de esa clave o responde 404.
func buscarTextoAlianzas(clave string) (models.TextoPaginaAlianzas, error) {

	if !claveTextoAlianzas.MatchString(clave) {
		return models.TextoPaginaAlianzas{}, helpers.NuevoError(http.StatusBadRequest, "La clave no es valida")
	}

	var encontrados []models.TextoPaginaAlianzas
	if err := helpers.ConsultarLista(fmt.Sprintf("%s/texto_pagina?query=clave:%s&limit=1", helpers.UrlCrudNegocio, clave), &encontrados); err != nil {
		return models.TextoPaginaAlianzas{}, err
	}

	if len(encontrados) == 0 || encontrados[0].Id == 0 {
		return models.TextoPaginaAlianzas{}, helpers.NuevoError(http.StatusNotFound, "El texto no existe")
	}

	return encontrados[0], nil
}

// listaTextosAlianzas trae todos los textos ordenados por clave.
func listaTextosAlianzas() ([]models.TextoPaginaAlianzas, error) {
	var textos []models.TextoPaginaAlianzas
	if err := helpers.ConsultarLista(helpers.UrlCrudNegocio+"/texto_pagina?sortby=Clave&order=asc&limit=1000", &textos); err != nil {
		return nil, err
	}
	return textos, nil
}
