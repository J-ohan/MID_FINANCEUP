package services

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"api_mid_financeup/models"
)

// crudAlianzasFalso responde en memoria como el CRUD de negocio y guarda lo que llega por PUT.
type crudAlianzasFalso struct {
	respuestas map[string]string
	enviados   map[string]string
}

func (c *crudAlianzasFalso) RoundTrip(req *http.Request) (*http.Response, error) {
	llave := req.Method + " " + req.URL.Path
	if req.Body != nil {
		cuerpo, _ := io.ReadAll(req.Body)
		c.enviados[llave] = string(cuerpo)
	}
	respuesta, existe := c.respuestas[llave]
	if !existe {
		respuesta = `"Ruta inesperada"`
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(respuesta))}, nil
}

func usarCrudAlianzasFalso(t *testing.T, respuestas map[string]string) *crudAlianzasFalso {
	anterior := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = anterior })
	falso := &crudAlianzasFalso{respuestas: respuestas, enviados: map[string]string{}}
	http.DefaultTransport = falso
	return falso
}

func TestValidarFicha(t *testing.T) {
	ciento := 101
	casos := map[string]models.DatosOfertaAdmin{
		"compatibilidad mayor a 100":   {Compatibilidad: &ciento},
		"promesa de mas de 200 letras": {Promesa: new(string)},
	}
	*casos["promesa de mas de 200 letras"].Promesa = strings.Repeat("a", 201)
	for nombre, datos := range casos {
		if err := validarFicha(&datos); err == nil {
			t.Errorf("%s: se esperaba un error", nombre)
		}
	}

	noventa := 90
	promesa := "  Tu credito en 24 horas  "
	datos := models.DatosOfertaAdmin{Promesa: &promesa, Compatibilidad: &noventa}
	if err := validarFicha(&datos); err != nil || *datos.Promesa != "Tu credito en 24 horas" {
		t.Fatalf("Datos validos rechazados: %v", err)
	}

	producto := models.ProductoCrediticio{Promesa: "Antes", UrlImagen: "/assets/img/alianzas/ahorro.webp"}
	pasarDatos(&producto, datos)
	if producto.Promesa != "Tu credito en 24 horas" || producto.UrlImagen == "" {
		t.Errorf("pasarDatos no copio la ficha o borro la foto: %+v", producto)
	}
}

func TestAliadoRetiradoSaleDeLaVitrina(t *testing.T) {
	usarCrudAlianzasFalso(t, map[string]string{
		"GET /v1/producto_crediticio":   `[{"Id":1,"IdBanco":{"Id":1},"Activo":true},{"Id":2,"IdBanco":{"Id":2},"Activo":true}]`,
		"GET /v1/banco":                 `[{"Id":1,"NombreBanco":"Banco Andino","Activo":true},{"Id":2,"NombreBanco":"Banco Viejo","Activo":false}]`,
		"GET /v1/producto_detalle":      `[]`,
		"GET /v1/producto_tarifa":       `[]`,
		"GET /v1/producto_pregunta":     `[]`,
		"GET /v1/producto_crediticio/2": `{"Id":2,"IdBanco":{"Id":2},"Activo":true}`,
		"GET /v1/banco/2":               `{"Id":2,"Activo":false}`,
	})

	ofertas, err := Ofertas()
	if err != nil || len(ofertas) != 1 || ofertas[0]["id"] != 1 {
		t.Fatalf("La vitrina debe mostrar solo la oferta del aliado activo: %v %v", ofertas, err)
	}
	if _, err := FichaOferta(2); err == nil {
		t.Error("La ficha de un aliado retirado sigue disponible")
	}

	tasa := 0.0
	datos := models.DatosOfertaAdmin{PlazoMinimo: 1, PlazoMaximo: 12, Requisitos: "Documento", TasaMaxima: &tasa, IdAliado: 2, Categoria: "Libre inversion", Familia: "creditos", MontoMaximo: 10}
	if _, err := validarOferta(&datos); err == nil {
		t.Error("Se pudo publicar una oferta en un aliado retirado")
	}
}

func TestFilaDeLaFichaPerteneceALaOferta(t *testing.T) {
	falso := usarCrudAlianzasFalso(t, map[string]string{
		"GET /v1/producto_crediticio/1": `{"Id":1,"IdBanco":{"Id":1},"Activo":true}`,
		"GET /v1/producto_tarifa/9":     `{"Id":9,"IdProducto":{"Id":2},"Concepto":"Cuota","Valor":"0","Activo":true}`,
		"GET /v1/producto_tarifa/10":    `{"Id":10,"IdProducto":{"Id":1},"Concepto":"Cuota de manejo","Valor":"Sin costo","Orden":2,"Activo":true}`,
		"PUT /v1/producto_tarifa/10":    `"OK"`,
	})

	if _, err := RetirarFilaFicha(1, "tarifas", 9); err == nil {
		t.Error("Se pudo retirar la fila de otra oferta")
	}
	if _, err := RetirarFilaFicha(1, "otros", 10); err == nil {
		t.Error("Se acepto un tipo de fila desconocido")
	}
	if _, err := RetirarFilaFicha(1, "tarifas", 10); err != nil {
		t.Fatalf("No se pudo retirar la fila: %v", err)
	}
	enviado := falso.enviados["PUT /v1/producto_tarifa/10"]
	if !strings.Contains(enviado, `"Activo":false`) || !strings.Contains(enviado, `"Concepto":"Cuota de manejo"`) {
		t.Errorf("El PUT debe mandar la fila completa e inactiva: %s", enviado)
	}
}

func TestEditarAliadoConservaSusDatos(t *testing.T) {
	falso := usarCrudAlianzasFalso(t, map[string]string{
		"GET /v1/banco/1": `{"Id":1,"NombreBanco":"Banco Andino","TipoAliado":"banco","Ciudad":"Bogota","Email":"aliados@andino.co","Estado":"inactivo","Activo":false}`,
		"GET /v1/banco":   `[{"Id":1,"NombreBanco":"Banco Andino"},{"Id":2,"NombreBanco":"Fintech Luz"}]`,
		"PUT /v1/banco/1": `"OK"`,
	})

	comision := 0.0
	datos := models.DatosAliadoAdmin{Nombre: "Banco Andino S.A.", Tipo: "Banco", Activo: true,
		Ciudad: "Bogota", Contacto: "Ana", Telefono: "5550100", Email: "aliados@andino.co", SitioWeb: "https://example.com", Comision: &comision}
	repetido := datos
	repetido.Nombre = "fintech luz"
	if _, err := EditarAliado(1, repetido); err == nil {
		t.Error("Se aceptaron dos aliados con el mismo nombre")
	}

	if _, err := EditarAliado(1, datos); err != nil {
		t.Fatalf("No se pudo editar el aliado: %v", err)
	}
	enviado := falso.enviados["PUT /v1/banco/1"]
	for _, parte := range []string{`"Ciudad":"Bogota"`, `"Email":"aliados@andino.co"`, `"LogoTexto":"BA"`, `"Estado":"activo"`, `"Activo":true`} {
		if !strings.Contains(enviado, parte) {
			t.Errorf("El PUT del aliado no trae %s: %s", parte, enviado)
		}
	}
}

func TestValidarFilaFicha(t *testing.T) {
	malas := map[string]models.FilaFichaAdmin{
		"detalles":  {Tipo: "otro", Texto: "Algo"},
		"tarifas":   {Concepto: "Cuota"},
		"preguntas": {Pregunta: "¿Cuanto tarda?"},
	}
	for recurso, fila := range malas {
		if err := validarFilaFicha(recurso, &fila); err == nil {
			t.Errorf("%s: se esperaba un error", recurso)
		}
	}
	fila := models.FilaFichaAdmin{Tipo: " Perfil ", Texto: " Score Alto "}
	if err := validarFilaFicha("detalles", &fila); err != nil || fila.Tipo != "perfil" || fila.Texto != "Score Alto" {
		t.Errorf("Fila valida rechazada: %v %+v", err, fila)
	}
}

func TestPlazosYTasasDeOferta(t *testing.T) {
	usarCrudAlianzasFalso(t, map[string]string{"GET /v1/banco/1": `{"Id":1,"Activo":true}`})
	tasa := 0.0
	for _, caso := range []struct {
		familia  string
		min, max int
		valida   bool
	}{
		{"creditos", 1, 145, true}, {"creditos", 0, 0, false}, {"creditos", 1, 146, false},
		{"ahorro", 0, 0, true}, {"ahorro", 0, 1, false}, {"creditos", 12, 6, false},
	} {
		datos := models.DatosOfertaAdmin{IdAliado: 1, Categoria: "Producto", Familia: caso.familia, Requisitos: "Documento", TasaMaxima: &tasa, PlazoMinimo: caso.min, PlazoMaximo: caso.max}
		_, err := validarOferta(&datos)
		if (err == nil) != caso.valida {
			t.Errorf("%s %d/%d: %v", caso.familia, caso.min, caso.max, err)
		}
	}
}

func TestRetirarAliadoMantieneComisionNula(t *testing.T) {
	crud := usarCrudAlianzasFalso(t, map[string]string{
		"GET /v1/banco/2": `{"Id":2,"Activo":true,"ComisionPorcentaje":null,"Ciudad":null}`,
		"PUT /v1/banco/2": `"OK"`,
	})
	if _, err := RetirarAliado(2); err != nil {
		t.Fatal(err)
	}
	cuerpo := crud.enviados["PUT /v1/banco/2"]
	if !strings.Contains(cuerpo, `"ComisionPorcentaje":null`) || !strings.Contains(cuerpo, `"Ciudad":null`) {
		t.Fatal(cuerpo)
	}
}
