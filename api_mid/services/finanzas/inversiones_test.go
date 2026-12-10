// GUÍA: PRUEBAS de la grafica de inversiones (inversiones.go). No llaman a ningun CRUD.

package finanzas

import "testing"

// Si cada inversion tiene puntos en dias distintos, la grafica debe sumar
// el ULTIMO valor conocido de cada una, no solo los puntos de ese dia.
func TestGraficaSumaElUltimoValorDeCadaInversion(t *testing.T) {
	datos := datosInversiones{
		historiales: []map[string]float64{
			{"2026-12-01": 1000000, "2026-12-10": 1100000}, // CDT
			{"2026-12-05": 500000},                         // acciones
		},
	}

	puntos := datos.grafica()

	esperado := []struct {
		fecha string
		valor float64
	}{
		{"2026-12-01", 1000000}, // solo el CDT
		{"2026-12-05", 1500000}, // CDT (1.000.000) + acciones (500.000)
		{"2026-12-10", 1600000}, // CDT ya vale 1.100.000 + acciones 500.000
	}

	if len(puntos) != len(esperado) {
		t.Fatalf("se esperaban %d puntos y llegaron %d", len(esperado), len(puntos))
	}
	for i, punto := range puntos {
		if punto["fecha"] != esperado[i].fecha || punto["valor"] != esperado[i].valor {
			t.Errorf("punto %d: llego %v %v, se esperaba %s %.0f", i, punto["fecha"], punto["valor"], esperado[i].fecha, esperado[i].valor)
		}
	}
}

func TestGraficaVaciaSinHistorial(t *testing.T) {
	if puntos := (datosInversiones{}).grafica(); len(puntos) != 0 {
		t.Fatalf("sin historial la grafica debe estar vacia, llegaron %d puntos", len(puntos))
	}
}
