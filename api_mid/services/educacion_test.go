package services

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"api_mid_financeup/models"
)

func TestAvanceConTemarioEditable(t *testing.T) {
	vistas := map[int]bool{2: true, 7: true}
	for _, caso := range []struct {
		nombre     string
		activas    []models.Leccion
		porcentaje int
	}{
		{"sin clases", nil, 0},
		{"clase retirada", []models.Leccion{{Id: 2}}, 100},
		{"clase nueva", []models.Leccion{{Id: 2}, {Id: 8}}, 50},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			_, porcentaje := avanceActivo(caso.activas, vistas)
			if porcentaje != caso.porcentaje {
				t.Fatalf("porcentaje %d, esperado %d", porcentaje, caso.porcentaje)
			}
		})
	}
}

// Responde en memoria para probar el MID sin llamar a los CRUD reales.
type respuestasEducacion map[string]string

func (r respuestasEducacion) RoundTrip(req *http.Request) (*http.Response, error) {
	cuerpo, existe := r[req.Method+" "+req.URL.Path]
	if !existe {
		cuerpo = `"Ruta inesperada"`
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(cuerpo))}, nil
}

func TestCursoRetiradoConCertificado(t *testing.T) {
	anterior := http.DefaultTransport
	defer func() { http.DefaultTransport = anterior }()
	respuestas := respuestasEducacion{
		"GET /v1/usuario/1":          `{"Id":1,"Nombre":"Ana"}`,
		"GET /v1/modulo_educativo/2": `{"Id":2,"Activo":false}`,
		"GET /v1/certificado":        `[{"CodigoVerificacion":"FUP-2-1"}]`,
		"GET /v1/leccion/3":          `{"Id":3,"Activo":true,"IdModulo":{"Id":2}}`,
	}
	http.DefaultTransport = respuestas
	datos := models.DatosUsuarioCurso{IdUsuario: 1, IdModulo: 2}
	certificado, err := EmitirCertificado(datos)
	if err != nil || certificado["codigo"] != "FUP-2-1" {
		t.Fatalf("Diploma previo: %v, %v", certificado, err)
	}
	respuestas["GET /v1/certificado"] = "null"
	if _, err := EmitirCertificado(datos); err == nil {
		t.Error("Se pudo emitir un diploma nuevo")
	}
	if _, err := DetalleCurso(2, 1); err == nil {
		t.Error("La ficha retirada sigue disponible")
	}
	if _, err := Clase(3); err == nil {
		t.Error("La clase del curso retirado sigue disponible")
	}
	if _, err := CompletarLeccion(3, 1); err == nil {
		t.Error("Se pudo completar una clase retirada")
	}
	if _, err := ReiniciarCurso(2, 1); err == nil {
		t.Error("Se pudo reiniciar un curso retirado")
	}
}

func TestErroresAlGuardarElAvance(t *testing.T) {
	anterior := http.DefaultTransport
	defer func() { http.DefaultTransport = anterior }()
	respuestas := respuestasEducacion{
		"GET /v1/modulo_educativo/1":   `{"Id":1,"Activo":true}`,
		"GET /v1/leccion/2":            `{"Id":2,"Activo":true,"IdModulo":{"Id":1}}`,
		"GET /v1/leccion":              `[{"Id":2}]`,
		"GET /v1/progreso_leccion":     `[{"Id":3,"IdLeccion":{"Id":2},"Completado":true}]`,
		"PUT /v1/progreso_leccion/3":   `"OK"`,
		"GET /v1/progreso_educativo":   `[{"Id":4}]`,
		"PUT /v1/progreso_educativo/4": `"Error al guardar"`,
	}
	http.DefaultTransport = respuestas
	if _, err := CompletarLeccion(2, 1); err == nil {
		t.Error("Se confirmó la clase pese al fallo del agregado")
	}
	respuestas["PUT /v1/progreso_leccion/3"] = `"Error al guardar"`
	if _, err := ReiniciarCurso(1, 1); err == nil {
		t.Error("Se confirmó el reinicio pese al fallo de la marca")
	}
}
