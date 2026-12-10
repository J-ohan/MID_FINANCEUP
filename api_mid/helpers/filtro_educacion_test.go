package helpers

import "testing"

// Las rutas nuevas de Educacion reutilizan los permisos de cursos.
func TestPermisosDeEducacion(t *testing.T) {
	casos := map[string]string{
		"GET /v1/admin/escuelas":                                  "cursos.ver",
		"POST /v1/admin/escuelas":                                 "cursos.crear",
		"PUT /v1/admin/escuelas/3":                                "cursos.editar",
		"DELETE /v1/admin/escuelas/3":                             "cursos.eliminar",
		"POST /v1/admin/instructores":                             "cursos.crear",
		"PUT /v1/admin/instructores/3":                            "cursos.editar",
		"DELETE /v1/admin/instructores/3":                         "cursos.eliminar",
		"GET /v1/admin/lecciones/5/preguntas":                     "cursos.ver",
		"POST /v1/admin/lecciones/5/preguntas":                    "cursos.editar",
		"PUT /v1/admin/preguntas/8":                               "cursos.editar",
		"DELETE /v1/admin/preguntas/8":                            "cursos.eliminar",
		"DELETE /v1/admin/lecciones/5":                            "cursos.eliminar",
		"DELETE /v1/admin/detalles-curso/5":                       "cursos.eliminar",
		"GET /v1/admin/textos/educacion":                          "cursos.ver",
		"GET /v1/admin/textos/educacion/educacion.banda.titulo":   "cursos.ver",
		"PUT /v1/admin/textos/educacion/educacion.banda.titulo":   "cursos.editar",
		"POST /v1/admin/textos/educacion/educacion.banda.titulo":  "",
		"DELETE /v1/admin/textos/educacion/educacion.banda.texto": "",
	}
	for peticion, esperado := range casos {
		var metodo, ruta string
		for i := range peticion {
			if peticion[i] == ' ' {
				metodo, ruta = peticion[:i], peticion[i+1:]
				break
			}
		}
		if got := PermisoDeLaRuta(metodo, ruta); got != esperado {
			t.Errorf("%s pide %q, esperado %q", peticion, got, esperado)
		}
	}
	if !rutasPublicas["GET /v1/textos/educacion"] {
		t.Error("Los textos de Educacion deben verse sin sesion")
	}
}
