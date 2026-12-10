package helpers

import (
	"strings"
	"testing"
)

// Las rutas nuevas de Alianzas reutilizan los permisos de alianzas.
func TestPermisosDeAlianzas(t *testing.T) {
	casos := map[string]string{
		"GET /v1/admin/aliados":                     "alianzas.ver",
		"POST /v1/admin/aliados":                    "alianzas.crear",
		"PUT /v1/admin/aliados/3":                   "alianzas.editar",
		"DELETE /v1/admin/aliados/3":                "alianzas.editar",
		"GET /v1/admin/aliados/3/asesores":          "alianzas.ver",
		"POST /v1/admin/aliados/3/asesores":         "alianzas.editar",
		"PUT /v1/admin/aliados/3/asesores/7":        "alianzas.editar",
		"DELETE /v1/admin/aliados/3/asesores/7":     "alianzas.editar",
		"GET /v1/admin/ofertas/4/detalles":          "alianzas.ver",
		"POST /v1/admin/ofertas/4/tarifas":          "alianzas.editar",
		"PUT /v1/admin/ofertas/4/preguntas/9":       "alianzas.editar",
		"DELETE /v1/admin/ofertas/4/detalles/9":     "alianzas.editar",
		"GET /v1/admin/ofertas/4/otros":             "",
		"GET /v1/admin/ofertas/retirados":           "alianzas.ver",
		"PUT /v1/admin/ofertas/4/reactivar":         "alianzas.editar",
		"GET /v1/admin/cursos/retirados":            "cursos.ver",
		"PUT /v1/admin/cursos/4/reactivar":          "cursos.editar",
		"GET /v1/admin/textos/alianzas":             "alianzas.ver",
		"GET /v1/admin/textos/alianzas/banda_texto": "alianzas.ver",
		"PUT /v1/admin/textos/alianzas/banda_texto": "alianzas.editar",
		"POST /v1/admin/textos/alianzas/nueva":      "",
		"DELETE /v1/admin/textos/alianzas/banda":    "",
	}
	for peticion, esperado := range casos {
		metodo, ruta, _ := strings.Cut(peticion, " ")
		if got := PermisoDeLaRuta(metodo, ruta); got != esperado {
			t.Errorf("%s pide %q, esperado %q", peticion, got, esperado)
		}
	}
	if !rutasPublicas["GET /v1/textos/alianzas"] {
		t.Error("Los textos de Alianzas deben verse sin sesion")
	}
}
