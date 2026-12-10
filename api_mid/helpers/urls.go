// GUÍA: HELPER: direcciones de los 5 CRUD (salen del .env).

package helpers

<<<<<<< HEAD
<<<<<<< HEAD
import "os"
=======
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
import (
	"os"
	"strings"
)
<<<<<<< HEAD
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee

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
<<<<<<< HEAD
=======

	// Direccion de la pagina (Angular): la usan los botones de los correos
	UrlCliente = "http://localhost:4200"
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======

	// Direccion de la pagina (Angular): la usan los botones de los correos
	UrlCliente = "http://localhost:4200"
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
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
<<<<<<< HEAD
=======
	if valor := os.Getenv("URL_CLIENTE"); valor != "" {
		UrlCliente = strings.TrimRight(valor, "/")
	}
>>>>>>> a9d43fbd5bb8caf5377ac96fafac8b389981f81e
=======
	if valor := os.Getenv("URL_CLIENTE"); valor != "" {
		UrlCliente = strings.TrimRight(valor, "/")
	}
>>>>>>> 0375a66330345650a2de437353f5b1ee03f0e1ee
}
