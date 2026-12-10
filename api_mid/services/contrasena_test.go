// GUÍA: PRUEBAS de "la clave nueva no puede ser igual a la anterior" (auth.go).
// Usan el CRUD de auth falso de registro_test.go: no necesitan la base de datos.

package services

import (
	"testing"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// crudConClave arma el CRUD falso con el usuario 5 y su clave guardada (cifrada).
func crudConClave(t *testing.T, clave string) *crudAuthFalso {
	crud := prepararCrud(t, false) // codigos por correo apagados: el cambio es en un solo paso
	hash, _ := helpers.Cifrar(clave)
	crud.credenciales = append(crud.credenciales, models.Credencial{
		Id:             1,
		IdUsuario:      &models.Ref{Id: 5},
		ContrasenaHash: hash,
		Activo:         true,
	})
	return crud
}

func TestCambiarContrasenaRechazaLaMismaClave(t *testing.T) {
	crud := crudConClave(t, "ClaveActual123")

	_, err := CambiarContrasena(5, models.DatosContrasena{
		ContrasenaActual: "ClaveActual123",
		ContrasenaNueva:  "ClaveActual123", // la misma
	})

	if err != errMismaContrasena {
		t.Fatalf("se esperaba errMismaContrasena y llego: %v", err)
	}
	if crud.contarLlamadas("PUT /credencial/1") != 0 {
		t.Fatal("no debia guardar la clave")
	}
}

func TestCambiarContrasenaAceptaUnaClaveDistinta(t *testing.T) {
	crud := crudConClave(t, "ClaveActual123")

	_, err := CambiarContrasena(5, models.DatosContrasena{
		ContrasenaActual: "ClaveActual123",
		ContrasenaNueva:  "ClaveNueva456",
	})

	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if crud.contarLlamadas("PUT /credencial/1") != 1 {
		t.Fatal("debia guardar la clave nueva una vez")
	}
}

func TestNoEsLaMismaContrasenaSinClaveGuardada(t *testing.T) {
	prepararCrud(t, false) // el usuario 5 no tiene credencial (entro con Google)

	if err := noEsLaMismaContrasena(5, "CualquierClave1"); err != nil {
		t.Fatalf("sin clave guardada no hay con que comparar, y llego: %v", err)
	}
}
