package calc

import "testing"

// Valores: oficiales MITECO V6 (2025), ver internal/factors/factors.go.
// gasoil_a -> B7: 2.517; gasoil_c: 2.898; gas_natural (kWhPCS): 0.182; R410A GWP AR6: 2256.

func TestCalcularCombustion(t *testing.T) {
	casos := []struct {
		nombre  string
		a       Actividad
		wantKG  float64
		wantErr bool
	}{
		{"gasoil_c 12000 L", Actividad{Tipo: "gasoil_c", Unidad: "litros", Cantidad: 12000}, 12000 * 2.898, false},
		{"gas_natural 40000 kwh_pcs", Actividad{Tipo: "gas_natural", Unidad: "kwh_pcs", Cantidad: 40000}, 40000 * 0.182, false},
		{"unidad mal para gas_natural", Actividad{Tipo: "gas_natural", Unidad: "litros", Cantidad: 40000}, 0, true},
		{"tipo desconocido", Actividad{Tipo: "keroseno", Unidad: "litros", Cantidad: 10}, 0, true},
		{"cantidad cero", Actividad{Tipo: "gasoil_a", Unidad: "litros", Cantidad: 0}, 0, true},
		{"falta tipo", Actividad{Tipo: "", Unidad: "litros", Cantidad: 10}, 0, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			inv := Inventario{Empresa: "Test SL", Año: 2025, Combustion: []Actividad{c.a}}
			res, err := Calcular(inv)
			if c.wantErr {
				if err == nil {
					t.Fatalf("esperaba error, no hubo")
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if len(res.Lineas) != 1 {
				t.Fatalf("esperaba 1 línea, hubo %d", len(res.Lineas))
			}
			if got := res.Lineas[0].EmisionesKG; got != c.wantKG {
				t.Errorf("emisiones = %v, quiero %v", got, c.wantKG)
			}
			if res.TotalKg != c.wantKG {
				t.Errorf("total = %v, quiero %v", res.TotalKg, c.wantKG)
			}
			// Trazabilidad: cada línea debe llevar factor + fuente
			if res.Lineas[0].Factor == "" || res.Lineas[0].Fuente == "" {
				t.Error("falta trazabilidad de factor/fuente")
			}
		})
	}
}

func TestCalcularFlota(t *testing.T) {
	inv := Inventario{
		Empresa: "Test SL", Año: 2025,
		Flota: []Actividad{{Tipo: "gasoil_a", Unidad: "litros", Cantidad: 3500, Nota: "flota diésel"}},
	}
	res, err := Calcular(inv)
	if err != nil {
		t.Fatal(err)
	}
	if want := 3500 * 2.517; res.Lineas[0].EmisionesKG != want {
		t.Errorf("flota = %v, quiero %v", res.Lineas[0].EmisionesKG, want)
	}
	if res.Lineas[0].Categoria != "Flota propia" {
		t.Errorf("categoría = %q, quiero Flota propia", res.Lineas[0].Categoria)
	}
}

func TestCalcularFrio(t *testing.T) {
	// 50 kg R410a con 10% fugas: 50 * 0.10 * 2256 = 11280 kg
	inv := Inventario{
		Empresa: "Test SL", Año: 2025,
		Frio: []Fuga{{Gas: "r410a", FugasPct: 10, CargaKg: 50}},
	}
	res, err := Calcular(inv)
	if err != nil {
		t.Fatal(err)
	}
	if res.TotalKg != 11280 {
		t.Errorf("frio total = %v, quiero 11280", res.TotalKg)
	}
	if res.Lineas[0].Categoria != "Fugas de refrigerantes" {
		t.Errorf("categoría = %q", res.Lineas[0].Categoria)
	}

	// Gas desconocido
	invBad := Inventario{Empresa: "X", Año: 2025, Frio: []Fuga{{Gas: "r999", FugasPct: 5, CargaKg: 10}}}
	if _, err := Calcular(invBad); err == nil {
		t.Error("esperaba error para gas desconocido")
	}
	// fugas_pct fuera de rango
	invRango := Inventario{Empresa: "X", Año: 2025, Frio: []Fuga{{Gas: "r410a", FugasPct: 150, CargaKg: 10}}}
	if _, err := Calcular(invRango); err == nil {
		t.Error("esperaba error para fugas_pct > 100")
	}
}

func TestCalcularMixto(t *testing.T) {
	inv := Inventario{
		Empresa: "Metalmecánica Demo S.L.", Año: 2025,
		Combustion: []Actividad{
			{Tipo: "gasoil_c", Unidad: "litros", Cantidad: 12000},
			{Tipo: "gas_natural", Unidad: "kwh_pcs", Cantidad: 40000},
		},
		Flota: []Actividad{{Tipo: "gasoil_a", Unidad: "litros", Cantidad: 3500}},
		Frio:  []Fuga{{Gas: "r410a", FugasPct: 10, CargaKg: 50}},
	}
	res, err := Calcular(inv)
	if err != nil {
		t.Fatal(err)
	}
	want := 12000*2.898 + 40000*0.182 + 3500*2.517 + 50*0.10*2256
	if got := res.TotalKg; got != round2(want) {
		t.Errorf("total = %v, quiero %v", got, round2(want))
	}
	if len(res.Lineas) != 4 {
		t.Errorf("líneas = %d, quiero 4", len(res.Lineas))
	}
}

func TestValidacionesGlobales(t *testing.T) {
	if _, err := Calcular(Inventario{Año: 2025, Combustion: []Actividad{{Tipo: "gasoil_a", Unidad: "litros", Cantidad: 1}}}); err == nil {
		t.Error("esperaba error por falta de empresa")
	}
	if _, err := Calcular(Inventario{Empresa: "X", Año: 1999, Combustion: []Actividad{{Tipo: "gasoil_a", Unidad: "litros", Cantidad: 1}}}); err == nil {
		t.Error("esperaba error por año inválido")
	}
	if _, err := Calcular(Inventario{Empresa: "X", Año: 2025}); err == nil {
		t.Error("esperaba error por inventario vacío")
	}
}
