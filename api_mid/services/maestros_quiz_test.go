package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"api_mid_financeup/helpers"
	"api_mid_financeup/models"
)

// crudEducacionFalso responde segun la peticion y guarda las escrituras (POST y PUT) que recibe.
type crudEducacionFalso struct {
	responder  func(metodo, ruta, consulta string) string
	escrituras []string
}

func (c *crudEducacionFalso) RoundTrip(req *http.Request) (*http.Response, error) {
	estado := 200
	if req.Method == http.MethodPost || req.Method == http.MethodPut {
		cuerpo, _ := io.ReadAll(req.Body)
		c.escrituras = append(c.escrituras, req.Method+" "+req.URL.Path+" "+string(cuerpo))
		if req.Method == http.MethodPost {
			estado = 201
		}
	}
	respuesta := c.responder(req.Method, req.URL.Path, req.URL.RawQuery)
	if respuesta == "" {
		respuesta = `"Ruta inesperada"`
	}
	return &http.Response{StatusCode: estado, Body: io.NopCloser(strings.NewReader(respuesta))}, nil
}

func usarCrudEducacionFalso(t *testing.T, responder func(metodo, ruta, consulta string) string) *crudEducacionFalso {
	anterior := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = anterior })
	falso := &crudEducacionFalso{responder: responder}
	http.DefaultTransport = falso
	return falso
}

func codigoErrorEducacion(err error) int {
	var errorApi *helpers.ErrorApi
	if errors.As(err, &errorApi) {
		return errorApi.Codigo
	}
	return 0
}

// Curso 1 activo con la clase 5 tipo quiz y tres preguntas; la correcta de cada una es la opcion (pregunta*10 + 1).
func crudEducacionConQuiz(sinPreguntas bool) func(metodo, ruta, consulta string) string {
	return func(metodo, ruta, consulta string) string {
		switch {
		case ruta == "/v1/modulo_educativo/1":
			return `{"Id":1,"Activo":true}`
		case ruta == "/v1/leccion/5":
			return `{"Id":5,"Tipo":"quiz","Activo":true,"IdModulo":{"Id":1}}`
		case ruta == "/v1/quiz_pregunta" && metodo == "GET":
			if sinPreguntas {
				return "null"
			}
			return `[{"Id":1,"Enunciado":"A"},{"Id":2,"Enunciado":"B"},{"Id":3,"Enunciado":"C"}]`
		case ruta == "/v1/quiz_opcion" && metodo == "GET":
			for _, p := range []string{"1", "2", "3"} {
				if strings.Contains(consulta, "id_pregunta:"+p+",") || strings.HasSuffix(consulta, "id_pregunta:"+p) {
					return `[{"Id":` + p + `1,"Texto":"si","EsCorrecta":true},{"Id":` + p + `2,"Texto":"no","EsCorrecta":false}]`
				}
			}
			return "null"
		case ruta == "/v1/progreso_leccion" && metodo == "GET":
			return "null"
		case ruta == "/v1/progreso_leccion":
			return `{"Id":9}`
		case ruta == "/v1/leccion" && metodo == "GET":
			return `[{"Id":5}]`
		case ruta == "/v1/progreso_educativo" && metodo == "GET":
			return `[{"Id":4}]`
		case ruta == "/v1/progreso_educativo/4":
			return `"OK"`
		}
		return ""
	}
}

func TestQuizNoMuestraLaRespuesta(t *testing.T) {
	usarCrudEducacionFalso(t, crudEducacionConQuiz(false))
	quiz, err := Quiz(5)
	if err != nil {
		t.Fatal(err)
	}
	texto, _ := json.Marshal(quiz)
	if strings.Contains(strings.ToLower(string(texto)), "correcta") {
		t.Fatalf("El cuestionario revela la respuesta: %s", texto)
	}
	if len(quiz["preguntas"].([]map[string]interface{})) != 3 {
		t.Fatalf("Se esperaban 3 preguntas: %s", texto)
	}
}

func TestResponderQuiz(t *testing.T) {
	respuestas := func(opciones ...int) models.RespuestasQuiz {
		datos := models.RespuestasQuiz{IdUsuario: 7}
		for i, opcion := range opciones {
			datos.Respuestas = append(datos.Respuestas, struct {
				IdPregunta int `json:"id_pregunta"`
				IdOpcion   int `json:"id_opcion"`
			}{i + 1, opcion})
		}
		return datos
	}

	t.Run("reprueba con 2 de 3", func(t *testing.T) {
		crud := usarCrudEducacionFalso(t, crudEducacionConQuiz(false))
		resultado, err := ResponderQuiz(5, respuestas(11, 21, 32))
		if err != nil {
			t.Fatal(err)
		}
		if resultado["aprobado"] != false || resultado["aciertos"] != 2 || resultado["total"] != 3 {
			t.Fatalf("Resultado inesperado: %v", resultado)
		}
		if len(crud.escrituras) != 0 {
			t.Fatalf("No debe marcar la clase: %v", crud.escrituras)
		}
		detalle, _ := resultado["detalle"].([]map[string]interface{})
		if len(detalle) != 3 {
			t.Fatalf("Detalle de %d preguntas, esperado 3", len(detalle))
		}
		fallos := 0
		for _, fila := range detalle {
			if _, hay := fila["explicacion"]; !hay {
				t.Fatalf("Fila sin explicacion: %v", fila)
			}
			if fila["acerto"] == false {
				fallos++
				if fila["id_opcion_correcta"] == 0 || fila["id_opcion_correcta"] == fila["id_opcion_elegida"] {
					t.Fatalf("Fila sin la correcta: %v", fila)
				}
			}
		}
		if fallos != 1 {
			t.Fatalf("Fallos %d, esperado 1", fallos)
		}
	})

	t.Run("opcion de otra pregunta no cuenta", func(t *testing.T) {
		usarCrudEducacionFalso(t, crudEducacionConQuiz(false))
		resultado, _ := ResponderQuiz(5, respuestas(11, 31, 21))
		if resultado["aciertos"] != 1 {
			t.Fatalf("Aciertos %v, esperado 1", resultado["aciertos"])
		}
	})

	t.Run("aprueba y marca la clase", func(t *testing.T) {
		crud := usarCrudEducacionFalso(t, crudEducacionConQuiz(false))
		resultado, err := ResponderQuiz(5, respuestas(11, 21, 31))
		if err != nil {
			t.Fatal(err)
		}
		if resultado["aprobado"] != true || resultado["avance"] == nil {
			t.Fatalf("Resultado inesperado: %v", resultado)
		}
		if len(crud.escrituras) == 0 || !strings.HasPrefix(crud.escrituras[0], "POST /v1/progreso_leccion") {
			t.Fatalf("No se marco la clase: %v", crud.escrituras)
		}
	})

	t.Run("sin preguntas", func(t *testing.T) {
		usarCrudEducacionFalso(t, crudEducacionConQuiz(true))
		if _, err := ResponderQuiz(5, respuestas(11)); codigoErrorEducacion(err) != 400 {
			t.Fatalf("Se esperaba 400: %v", err)
		}
	})
}

func TestCompletarNoSaltaElQuiz(t *testing.T) {
	usarCrudEducacionFalso(t, crudEducacionConQuiz(false))
	if _, err := CompletarLeccion(5, 7); codigoErrorEducacion(err) != 400 {
		t.Fatalf("Un quiz con preguntas se completo sin responder: %v", err)
	}
	crud := usarCrudEducacionFalso(t, crudEducacionConQuiz(true))
	if _, err := CompletarLeccion(5, 7); err != nil {
		t.Fatalf("Un quiz sin preguntas debe poder completarse: %v", err)
	}
	if len(crud.escrituras) == 0 {
		t.Fatal("No se guardo el avance")
	}
}

func TestValidarPregunta(t *testing.T) {
	opcion := func(correcta, activa bool) models.OpcionAdmin {
		return models.OpcionAdmin{Texto: "x", EsCorrecta: correcta, Activo: activa}
	}
	casos := []struct {
		nombre   string
		opciones []models.OpcionAdmin
		valida   bool
	}{
		{"una correcta", []models.OpcionAdmin{opcion(true, true), opcion(false, true)}, true},
		{"dos correctas", []models.OpcionAdmin{opcion(true, true), opcion(true, true)}, false},
		{"ninguna correcta", []models.OpcionAdmin{opcion(false, true), opcion(false, true)}, false},
		{"una sola activa", []models.OpcionAdmin{opcion(true, true), opcion(false, false)}, false},
		{"correcta retirada no cuenta", []models.OpcionAdmin{opcion(true, true), opcion(false, true), opcion(true, false)}, true},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			datos := models.PreguntaAdmin{Enunciado: "¿Pregunta?", Orden: 1, Opciones: caso.opciones}
			if err := validarPregunta(&datos); (err == nil) != caso.valida {
				t.Fatalf("valida=%v, error=%v", caso.valida, err)
			}
		})
	}
}

func TestValidarExplicacion(t *testing.T) {
	opciones := []models.OpcionAdmin{
		{Texto: "a", EsCorrecta: true, Activo: true},
		{Texto: "b", Activo: true},
	}
	datos := models.PreguntaAdmin{Enunciado: "¿Pregunta?", Orden: 1, Opciones: opciones, Explicacion: "  porque sí  "}
	if err := validarPregunta(&datos); err != nil || datos.Explicacion != "porque sí" {
		t.Fatalf("Explicación corta: %q, %v", datos.Explicacion, err)
	}
	datos.Explicacion = strings.Repeat("x", 601)
	if err := validarPregunta(&datos); err == nil {
		t.Fatal("Explicación de 601 caracteres debe fallar")
	}
}

func crudEducacionConEscuela(cursosActivos string) func(metodo, ruta, consulta string) string {
	return func(metodo, ruta, consulta string) string {
		switch {
		case ruta == "/v1/escuela/2" && metodo == "GET":
			return `{"Id":2,"Slug":"inversion","Nombre":"Inversión","Orden":2,"Activo":true}`
		case ruta == "/v1/escuela/2":
			return `"OK"`
		case ruta == "/v1/modulo_educativo":
			return cursosActivos
		}
		return ""
	}
}

func TestRetirarEscuela(t *testing.T) {
	crud := usarCrudEducacionFalso(t, crudEducacionConEscuela(`[{"Id":9,"Activo":true}]`))
	_, err := RetirarEscuelaAdmin(2)
	if codigoErrorEducacion(err) != 409 || !strings.Contains(err.Error(), "1 curso activo") {
		t.Fatalf("Se esperaba 409 con mensaje claro: %v", err)
	}
	datos := models.EscuelaAdmin{Nombre: "Inversión", Orden: 2, Activo: false}
	if _, err := GuardarEscuelaAdmin(2, datos); codigoErrorEducacion(err) != 409 {
		t.Fatalf("Editar a retirada con cursos activos: %v", err)
	}
	if len(crud.escrituras) != 0 {
		t.Fatalf("No debia guardar: %v", crud.escrituras)
	}

	crud = usarCrudEducacionFalso(t, crudEducacionConEscuela("null"))
	if _, err := RetirarEscuelaAdmin(2); err != nil {
		t.Fatal(err)
	}
	if len(crud.escrituras) != 1 || !strings.Contains(crud.escrituras[0], `"Activo":false`) || !strings.Contains(crud.escrituras[0], `"Slug":"inversion"`) {
		t.Fatalf("Debia mandar la escuela completa inactiva: %v", crud.escrituras)
	}
}

func TestSlugDeEscuela(t *testing.T) {
	usarCrudEducacionFalso(t, crudEducacionConEscuela("null"))
	datos := models.EscuelaAdmin{Nombre: "Inversión", Slug: "Con Espacios", Orden: 2, Activo: true}
	if _, err := GuardarEscuelaAdmin(2, datos); codigoErrorEducacion(err) != 400 {
		t.Fatalf("Slug invalido aceptado: %v", err)
	}
	datos.Slug = ""
	if resultado, err := GuardarEscuelaAdmin(2, datos); err != nil || resultado["slug"] != "inversion" {
		t.Fatalf("Sin slug se conserva el actual: %v %v", resultado, err)
	}
}

func TestInicialesEducacion(t *testing.T) {
	for nombre, esperado := range map[string]string{"maría elena ruiz": "ME", "Óscar": "Ó", "": ""} {
		if got := inicialesEducacion(nombre); got != esperado {
			t.Errorf("inicialesEducacion(%q) = %q, esperado %q", nombre, got, esperado)
		}
	}
}

func TestEditarTexto(t *testing.T) {
	crud := usarCrudEducacionFalso(t, func(metodo, ruta, consulta string) string {
		switch {
		case ruta == "/v1/texto_pagina" && strings.Contains(consulta, "educacion.banda.titulo"):
			return `[{"Id":3,"Clave":"educacion.banda.titulo","Valor":"Aprende a"}]`
		case ruta == "/v1/texto_pagina":
			return "null"
		case ruta == "/v1/texto_pagina/3":
			return `"OK"`
		}
		return ""
	})
	if _, err := EditarTextoEducacion("no.existe", "Hola"); codigoErrorEducacion(err) != 404 {
		t.Fatalf("Clave inexistente: %v", err)
	}
	if _, err := EditarTextoEducacion("educacion.banda.titulo", "   "); codigoErrorEducacion(err) != 400 {
		t.Fatalf("Texto vacio: %v", err)
	}
	if _, err := EditarTextoEducacion("educacion.banda.titulo", " Aprende hoy a "); err != nil {
		t.Fatal(err)
	}
	if len(crud.escrituras) != 1 || !strings.Contains(crud.escrituras[0], `"Valor":"Aprende hoy a"`) || !strings.Contains(crud.escrituras[0], `"Clave":"educacion.banda.titulo"`) {
		t.Fatalf("Solo debia cambiar el valor: %v", crud.escrituras)
	}
}

// crudEducacionConNota es el quiz de 4 preguntas con la nota minima del curso indicada.
func crudEducacionConNota(nota int) func(metodo, ruta, consulta string) string {
	return func(metodo, ruta, consulta string) string {
		switch {
		case ruta == "/v1/modulo_educativo/1":
			return fmt.Sprintf(`{"Id":1,"Activo":true,"NotaMinima":%d}`, nota)
		case ruta == "/v1/quiz_pregunta" && metodo == "GET":
			return `[{"Id":1},{"Id":2},{"Id":3},{"Id":4}]`
		case ruta == "/v1/quiz_opcion" && metodo == "GET" && strings.Contains(consulta, "id_pregunta:4"):
			return `[{"Id":41,"Texto":"si","EsCorrecta":true},{"Id":42,"Texto":"no","EsCorrecta":false}]`
		}
		return crudEducacionConQuiz(false)(metodo, ruta, consulta)
	}
}

func respuestasQuiz(opciones ...int) models.RespuestasQuiz {
	datos := models.RespuestasQuiz{IdUsuario: 7}
	for i, opcion := range opciones {
		datos.Respuestas = append(datos.Respuestas, struct {
			IdPregunta int `json:"id_pregunta"`
			IdOpcion   int `json:"id_opcion"`
		}{i + 1, opcion})
	}
	return datos
}

func TestNotaMinimaPorCurso(t *testing.T) {
	// 3 de 4 correctas = 75 %
	casos := []struct {
		nota     int
		aprobado bool
	}{{70, true}, {75, true}, {80, false}}
	for _, caso := range casos {
		usarCrudEducacionFalso(t, crudEducacionConNota(caso.nota))
		resultado, err := ResponderQuiz(5, respuestasQuiz(11, 21, 31, 42))
		if err != nil {
			t.Fatal(err)
		}
		if resultado["aprobado"] != caso.aprobado || resultado["porcentaje"] != 75 {
			t.Fatalf("nota %d: resultado inesperado %v", caso.nota, resultado)
		}
	}
	usarCrudEducacionFalso(t, crudEducacionConNota(80))
	quiz, err := Quiz(5)
	if err != nil || quiz["porcentaje_aprobacion"] != 80 {
		t.Fatalf("El cuestionario debe mostrar la nota del curso: %v %v", quiz, err)
	}
}

func TestNotaMinimaLimites(t *testing.T) {
	usarCrudEducacionFalso(t, crudEducacionConNota(100))
	resultado, _ := ResponderQuiz(5, respuestasQuiz(11, 21, 31, 42))
	if resultado["aprobado"] != false {
		t.Fatalf("Con 100 hay que acertar todo: %v", resultado)
	}
	resultado, _ = ResponderQuiz(5, respuestasQuiz(11, 21, 31, 41))
	if resultado["aprobado"] != true {
		t.Fatalf("Con 100 y todo correcto se aprueba: %v", resultado)
	}
	usarCrudEducacionFalso(t, crudEducacionConNota(1))
	resultado, _ = ResponderQuiz(5, respuestasQuiz(11, 22, 32, 42))
	if resultado["aprobado"] != true {
		t.Fatalf("Con 1 basta un acierto: %v", resultado)
	}
}

func TestNotaMinimaPorDefecto(t *testing.T) {
	usarCrudEducacionFalso(t, crudEducacionConNota(0))
	if n := notaMinimaDe(5); n != PorcentajeAprobacion {
		t.Fatalf("Sin nota se usa %d, salio %d", PorcentajeAprobacion, n)
	}
	usarCrudEducacionFalso(t, func(string, string, string) string { return "" })
	if n := notaMinimaDe(5); n != PorcentajeAprobacion {
		t.Fatalf("Si falla la consulta se usa %d, salio %d", PorcentajeAprobacion, n)
	}
}

func TestGuardarLeccionVideoLectura(t *testing.T) {
	casos := []struct {
		nombre string
		datos  models.LeccionAdmin
		falla  bool
	}{
		{"completa", models.LeccionAdmin{Titulo: "Clase", Tipo: "video_lectura", Orden: 1, UrlVideo: "https://x.co/v.mp4", Cuerpo: "# Hola"}, false},
		{"sin video", models.LeccionAdmin{Titulo: "Clase", Tipo: "video_lectura", Orden: 1, Cuerpo: "# Hola"}, true},
		{"sin cuerpo", models.LeccionAdmin{Titulo: "Clase", Tipo: "video_lectura", Orden: 1, UrlVideo: "https://x.co/v.mp4", Cuerpo: "  "}, true},
	}
	for _, caso := range casos {
		crud := usarCrudEducacionFalso(t, crudEducacionConQuiz(false))
		_, err := GuardarLeccionAdmin(1, 0, caso.datos)
		if caso.falla && (codigoErrorEducacion(err) != 400 || len(crud.escrituras) != 0) {
			t.Fatalf("%s: se esperaba rechazo 400, salio %v", caso.nombre, err)
		}
		if !caso.falla && (err != nil || len(crud.escrituras) != 1) {
			t.Fatalf("%s: se esperaba guardar, salio %v", caso.nombre, err)
		}
	}
}

func TestValidarNotaMinimaDelCurso(t *testing.T) {
	for _, nota := range []int{0, 101, -5} {
		n := nota
		if err := validarNotaMinima(&n); codigoErrorEducacion(err) != 400 {
			t.Fatalf("La nota %d debe rechazarse: %v", nota, err)
		}
	}
	for _, nota := range []int{1, 70, 100} {
		n := nota
		if err := validarNotaMinima(&n); err != nil {
			t.Fatalf("La nota %d es valida: %v", nota, err)
		}
	}
	if err := validarNotaMinima(nil); err != nil {
		t.Fatal("Sin nota se acepta (queda la actual o 70)")
	}
	curso := models.ModuloEducativo{}
	pasarDatosCurso(&curso, models.DatosCursoAdmin{})
	if curso.NotaMinima != 70 {
		t.Fatalf("Un curso nuevo queda en 70: %d", curso.NotaMinima)
	}
	n := 85
	pasarDatosCurso(&curso, models.DatosCursoAdmin{NotaMinima: &n})
	if curso.NotaMinima != 85 {
		t.Fatalf("Se esperaba 85: %d", curso.NotaMinima)
	}
	pasarDatosCurso(&curso, models.DatosCursoAdmin{})
	if curso.NotaMinima != 85 {
		t.Fatalf("Sin nota se conserva la actual: %d", curso.NotaMinima)
	}
}
