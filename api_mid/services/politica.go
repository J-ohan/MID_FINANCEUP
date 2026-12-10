// GUÍA: SERVICE: cual version de la politica de datos esta vigente (tabla auth.version_politica).

package services

import (
	"time"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// ============================================================
// POLITICA DE DATOS
// GET /v1/politica/vigente (publica: la usan el registro y la pagina de la politica)
//
// Antes la version ("1.0") estaba escrita fija en el codigo. Ahora se lee de la
// tabla auth.version_politica: para publicar una version nueva se agrega una fila
// y se marca como vigente (ver CRUD_FINANCEUP/sql/17_versiones_politica.sql).
// ============================================================

// politicaRespaldo se usa solo si la tabla no existe todavia o esta vacia
// (por ejemplo, si en ese PC no se ha corrido el sql 17). Asi la pagina sigue
// funcionando con la version que ya estaba publicada.
var politicaRespaldo = models.VersionPolitica{
	Version:       "1.0",
	FechaVigencia: time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC),
	Resumen:       "Primera version de la politica de tratamiento de datos de FinanceUp.",
	Vigente:       true,
	Activo:        true,
}

// PoliticaVigente trae de crud_auth la version de la politica que rige hoy.
func PoliticaVigente() models.VersionPolitica {

	var versiones []models.VersionPolitica
	url := helpers.UrlCrudAuth + "/version_politica?query=vigente:true,activo:true&limit=1"

	if err := helpers.ConsultarLista(url, &versiones); err != nil || len(versiones) == 0 || versiones[0].Version == "" {
		return politicaRespaldo
	}

	return versiones[0]
}

// versionPoliticaVigente es solo el texto de la version vigente ("1.0", "1.1"...).
func versionPoliticaVigente() string {
	return PoliticaVigente().Version
}

// DatosPoliticaVigente: lo que responde GET /v1/politica/vigente.
func DatosPoliticaVigente() map[string]interface{} {

	politica := PoliticaVigente()

	return map[string]interface{}{
		"version":        politica.Version,
		"fecha_vigencia": politica.FechaVigencia.Format("2006-01-02"),
		"resumen":        politica.Resumen,
	}
}
