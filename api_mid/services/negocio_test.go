package services

import "testing"

func TestCuotaEstimada(t *testing.T) {
	tasa, cero := 12.0, 0.0
	for _, caso := range []struct {
		nombre string
		meses  int
		tasa   *float64
		cuota  float64
	}{
		{"efectiva anual", 9, &tasa, 232898},
		{"sin intereses", 9, &cero, 222222},
		{"sin plazo", 0, nil, 0},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			cuota := cuotaEstimada(2000000, caso.meses, caso.tasa)
			if cuota == nil || *cuota != caso.cuota {
				t.Errorf("Se esperaba una cuota de %.0f pesos", caso.cuota)
			}
		})
	}
	if cuotaEstimada(2000000, 9, nil) != nil {
		t.Error("Una tasa desconocida debe dejar la cuota sin estimar")
	}
}
