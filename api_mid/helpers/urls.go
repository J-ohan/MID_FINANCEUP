<<<<<<< HEAD
package helpers

import "os"
=======
// GUÍA: HELPER: direcciones de los 5 CRUD (salen del .env).

package helpers

import (
	"os"
	"strings"
)
>>>>>>> c1322499afa0b9b00e9b7ed59ed7ee3a2b6acea9

// ============================================================
// Direcciones de los 5 CRUD
// Tienen un valor por defecto (localhost) y se pueden cambiar
// en el archivo .env sin tocar el codigo.
// ============================================================

var (
	UrlCrudAuth      = "http://localhost:8081/v1"
	UrlCrudFinanzas  = "http://localhost:8082/v1"
	UrlCrudEducacion = "http://localhost:8083/v1"
	UrlCrudNegocio   = "http://localhost:8084/v1"
	UrlCrudSoporte   = "http://localhost:8085/v1"
<<<<<<< HEAD
=======

	// Direccion de la pagina (Angular): la usan los botones de los correos
	UrlCliente = "http://localhost:4200"
>>>>>>> c1322499afa0b9b00e9b7ed59ed7ee3a2b6acea9
)

// CargarUrls lee las direcciones del .env (si existen).
// Se llama una sola vez desde main.go al arrancar.
func CargarUrls() {
	if valor := os.Getenv("URL_CRUD_AUTH"); valor != "" {
		UrlCrudAuth = valor
	}
	if valor := os.Getenv("URL_CRUD_FINANZAS"); valor != "" {
		UrlCrudFinanzas = valor
	}
	if valor := os.Getenv("URL_CRUD_EDUCACION"); valor != "" {
		UrlCrudEducacion = valor
	}
	if valor := os.Getenv("URL_CRUD_NEGOCIO"); valor != "" {
		UrlCrudNegocio = valor
	}
	if valor := os.Getenv("URL_CRUD_SOPORTE"); valor != "" {
		UrlCrudSoporte = valor
	}
<<<<<<< HEAD
=======
	if valor := os.Getenv("URL_CLIENTE"); valor != "" {
		UrlCliente = strings.TrimRight(valor, "/")
	}
>>>>>>> c1322499afa0b9b00e9b7ed59ed7ee3a2b6acea9
}
