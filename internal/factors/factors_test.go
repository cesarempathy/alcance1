package factors

import "testing"

// Los valores de referencia se transcribieron del Excel oficial MITECO
// (fuentes/factoresemision_miteco.xlsx, V6, sha256 en la cabecera del package).
// Verificar contra la fuente original antes de cambiarlos.

func TestFijas2025(t *testing.T) {
	casos := []struct {
		clave  string
		valor  float64
		unidad string
		celda  string
	}{
		{"Gasoleo_C", 2.898, "l", "2. Instalaciones fijas!Y6"},
		{"Gasoleo_B", 2.737, "l", "2. Instalaciones fijas!Y7"},
		{"Gas_natural", 0.182, "kWhPCS", "2. Instalaciones fijas!Y8"},
		{"Fueloleo", 3.031, "l", "2. Instalaciones fijas!Y9"},
		{"LPG", 1.545, "l", "2. Instalaciones fijas!Y10"},
		{"Queroseno", 2.5, "l", "2. Instalaciones fijas!Y11"},
		{"Gas_propano", 2.966, "kg", "2. Instalaciones fijas!Y12"},
		{"Gas_butano", 2.996, "kg", "2. Instalaciones fijas!Y13"},
		// Gasóleo A (Y27) y Gasolina (Y33) tienen "-" en la columna 2025 del Excel
		// (sustituidos por B7/E5 desde 2019): se omiten, regla 2 del spec.
		{"B7", 2.517, "l", "2. Instalaciones fijas!Y28"},
		{"B10", 2.441, "l", "2. Instalaciones fijas!Y29"},
		{"B100", 0.152, "l", "2. Instalaciones fijas!Y32"},
		{"E5", 2.079, "l", "2. Instalaciones fijas!Y34"},
		{"E10", 1.971, "l", "2. Instalaciones fijas!Y35"},
		{"Biomasa_madera", 0.137, "kg", "2. Instalaciones fijas!Y16"},
		{"Hulla_y_antracita", 3.138, "kg", "2. Instalaciones fijas!Y25"},
	}
	for _, c := range casos {
		t.Run(c.clave, func(t *testing.T) {
			f, ok := Fijas[c.clave]
			if !ok {
				t.Fatalf("clave %q no existe en Fijas", c.clave)
			}
			if f.Valor != c.valor {
				t.Errorf("valor = %v, quiero %v", f.Valor, c.valor)
			}
			if f.Unidad != c.unidad {
				t.Errorf("unidad = %q, quiero %q", f.Unidad, c.unidad)
			}
			if f.Fuente != "MITECO V6 (07/05/2026), "+c.celda {
				t.Errorf("fuente = %q, quiero %q", f.Fuente, "MITECO V6 (07/05/2026), "+c.celda)
			}
			if f.Etiqueta == "" {
				t.Error("falta etiqueta oficial")
			}
		})
	}
}

func TestFlotaKm2025(t *testing.T) {
	casos := []struct {
		clave string
		valor float64
		celda string
	}{
		{"Gasoleo_Turismos", 0.159, "3. Vehículos y maquinaria!X172"},
		{"Gasoleo_Furgonetas_y_furgones", 0.243, "3. Vehículos y maquinaria!X173"},
		{"Gasoleo_Camiones", 0.768, "3. Vehículos y maquinaria!X174"},
		{"Gasoleo_Autobuses", 0.981, "3. Vehículos y maquinaria!X175"},
		{"Gasolina_Turismos", 0.183, "3. Vehículos y maquinaria!X176"},
		{"Gasolina_Camiones", 0.678, "3. Vehículos y maquinaria!X178"},
		{"LPG_Turismos", 0.186, "3. Vehículos y maquinaria!X181"},
		{"CNG_Turismos", 0.181, "3. Vehículos y maquinaria!X182"},
	}
	for _, c := range casos {
		t.Run(c.clave, func(t *testing.T) {
			f, ok := FlotaKm[c.clave]
			if !ok {
				t.Fatalf("clave %q no existe en FlotaKm", c.clave)
			}
			if f.Valor != c.valor {
				t.Errorf("valor = %v, quiero %v", f.Valor, c.valor)
			}
			if f.Unidad != "km" {
				t.Errorf("unidad = %q, quiero km", f.Unidad)
			}
			if f.Fuente != "MITECO V6 (07/05/2026), "+c.celda {
				t.Errorf("fuente = %q", f.Fuente)
			}
		})
	}
}

func TestGWPAR6(t *testing.T) {
	casos := []struct {
		gas  string
		want float64
	}{
		{"r134a", 1530}, // R-134a (AR6; en AR5 era 1430 — debe usarse AR6)
		{"R-134a", 1530},
		{"HFC-134a", 1530},
		{"R-410A", 2256},
		{"r-404a", 4728},
		{"R407C", 1908},
		{"r32", 771},   // HFC-32
		{"SF6", 24300}, // Hexafluoruro de azufre
		{"r507a", 4775},
		{"r422d", 2917},
		{"R434A", 3654},
	}
	for _, c := range casos {
		t.Run(c.gas, func(t *testing.T) {
			g, ok := GWP(c.gas)
			if !ok {
				t.Fatalf("gas %q no resuelto", c.gas)
			}
			if g != c.want {
				t.Errorf("GWP = %v, quiero %v", g, c.want)
			}
		})
	}
	if _, ok := GWP("r999"); ok {
		t.Error("r999 no debería existir")
	}
}

func TestCombustibleAPI(t *testing.T) {
	casos := []struct {
		tipo   string
		valor  float64
		unidad string
	}{
		{"gasoil_a", 2.517, "l"},
		{"gasoil_c", 2.898, "l"},
		{"gasolina_95", 2.079, "l"},
		{"gasolina_98", 1.971, "l"},
		{"gas_natural", 0.182, "kWhPCS"},
	}
	for _, c := range casos {
		t.Run(c.tipo, func(t *testing.T) {
			f, err := Combustible(c.tipo)
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if f.Valor != c.valor {
				t.Errorf("valor = %v, quiero %v", f.Valor, c.valor)
			}
			if f.Unidad != c.unidad {
				t.Errorf("unidad = %q, quiero %q", f.Unidad, c.unidad)
			}
			if f.Fuente == "" || f.Etiqueta == "" {
				t.Error("falta trazabilidad (fuente/etiqueta)")
			}
		})
	}
	if _, err := Combustible("keroseno"); err == nil {
		t.Error("keroseno debería dar error")
	}
}

func TestGasNaturalPCI(t *testing.T) {
	if GasNatural.FactorPCS != 0.182 {
		t.Errorf("FactorPCS = %v, quiero 0.182", GasNatural.FactorPCS)
	}
	if want := 0.182 * 0.901; GasNatural.FactorPCI != want {
		t.Errorf("FactorPCI = %v, quiero %v", GasNatural.FactorPCI, want)
	}
}

func TestMixElectrico2025(t *testing.T) {
	// Discrepancia 0,19 vs 0,258 resuelta a favor de 0,258 (celda H4 del Excel).
	if MixElectrico2025.MixSinGdO != 0.258 {
		t.Errorf("MixSinGdO = %v, quiero 0.258", MixElectrico2025.MixSinGdO)
	}
	if MixElectrico2025.GdORenovables != 0 {
		t.Errorf("GdORenovables = %v, quiero 0", MixElectrico2025.GdORenovables)
	}
	if MixElectrico2025.GdOCogAltaEficiencia != 0.302 {
		t.Errorf("GdOCogAltaEficiencia = %v, quiero 0.302", MixElectrico2025.GdOCogAltaEficiencia)
	}
}

func TestEdicionCitable(t *testing.T) {
	// El PDF debe poder citar la edición: debe incluir año de edición y periodo.
	if Edicion == "" || !contains(Edicion, "2026") || !contains(Edicion, "2007-2025") {
		t.Errorf("Edicion no apta para citar en informe: %q", Edicion)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
