// Package factors — factores de emisión oficiales MITECO para alcance 1.
//
// Fuente (única y oficial, según spec-alcance1.md): "Factores de emisión"
// publicado por el Ministerio para la Transición Ecológica (MITECO),
// V6, publicada en la web 07/05/2026, Edición 2026, periodo 2007-2025.
//
//	URL: https://www.miteco.gob.es/content/dam/miteco/es/cambio-climatico/temas/mitigacion-politicas-y-medidas/factoresemision_tcm30-542746.xlsx
//	sha256: de203e2038b90c4652f1a1d82b844719e6dc47e719d4aa07cce765cd6ba73af8
//
// Descargado el 2026-08-31 en /Users/cesarg/hermes/ecopunk/fuentes/
// (junto con la calculadora oficial y su PDF de instrucciones).
//
// Regla de verificación: cada valor transcribe 1:1 la columna 2025 (o la tabla
// sin año) del Excel oficial; la celda de origen va en el campo Fuente.
// Si el Excel no cubre una categoría, NO está aquí (no se inventa).
//
// Discrepancia del factor eléctrico RESUELTA: el factor location-based de la
// red española para 2025 es 0,258 kg CO2e/kWh (Mix sin GdO, pestaña
// "5. Factores de mix eléctricos", celda H4 — coincide con el dato CNMC
// citado por gencat.cat). El 0,19 kg/kWh visto en fuentes secundarias NO
// figura en la publicación oficial y se descarta. El alcance 2 no se
// calcula en la v1 del tool (spec-alcance1.md, regla 3); el valor se
// documenta aquí (MixElectrico2025) para que la versión futura no lo
// reinvente.
package factors

import (
	"fmt"
	"strings"
)

const (
	// Edicion identifica la edición de factores, para citarla en el PDF.
	Edicion = "MITECO, edición 2026 (V6, publicada 07/05/2026), periodo 2007-2025"
	// FuenteURL es el Excel oficial de MITECO con los factores de emisión.
	FuenteURL = "https://www.miteco.gob.es/content/dam/miteco/es/cambio-climatico/temas/mitigacion-politicas-y-medidas/factoresemision_tcm30-542746.xlsx"
	// FuenteURLCalculadora es la calculadora oficial alcance 1+2 (misma edición).
	FuenteURLCalculadora = "https://www.miteco.gob.es/content/dam/miteco/es/cambio-climatico/temas/mitigacion-politicas-y-medidas/calculadora_hc_tcm30-485617.xlsx"
)

// Factor es un factor de emisión con su trazabilidad completa.
type Factor struct {
	// Valor en kg CO2e por unidad (ver Unidad).
	Valor float64
	// Unidad: "l", "kg", "kWhPCS" o "km".
	Unidad string
	// Etiqueta oficial tal y como aparece en el Excel MITECO.
	Etiqueta string
	// Fuente: cita completa "edición, hoja!celda" de donde se transcribió.
	Fuente string
}

// Fijas — combustión estacionaria (instalaciones fijas). Factores 2025, kg CO2e/ud.
// Pestaña "2. Instalaciones fijas", columna Y (2025).
// Nota del Excel (E38): el gas natural se expresa en kgCO2/kWhPCS; paso PCS->PCI x0,901.
// Nota del Excel (E39): la biomasa se considera neutra en CO2 (biogénica); solo cuentan
// sus emisiones de CH4/N2O. Factores CO2 de la biomasa (si no se considerara neutra):
// biogás 1,369; madera 1,617; pellets 2,025; astillas 1,680; serrines 2,123; cáscara de
// fruto seco 2,022; hueso de aceituna 2,022; carbón vegetal 3,516 kgCO2/kg.
var Fijas = map[string]Factor{
	"Gasoleo_C":                {Valor: 2.898, Unidad: "l", Etiqueta: "Gasóleo C (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y6"},
	"Gasoleo_B":                {Valor: 2.737, Unidad: "l", Etiqueta: "Gasóleo B (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y7"},
	"Gas_natural":              {Valor: 0.182, Unidad: "kWhPCS", Etiqueta: "Gas natural (kWhPCS)*", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y8"},
	"Fueloleo":                 {Valor: 3.031, Unidad: "l", Etiqueta: "Fuelóleo (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y9"},
	"LPG":                      {Valor: 1.545, Unidad: "l", Etiqueta: "LPG (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y10"},
	"Queroseno":                {Valor: 2.5, Unidad: "l", Etiqueta: "Queroseno (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y11"},
	"Gas_propano":              {Valor: 2.966, Unidad: "kg", Etiqueta: "Gas propano (kg)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y12"},
	"Gas_butano":               {Valor: 2.996, Unidad: "kg", Etiqueta: "Gas butano (kg)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y13"},
	"Gas_manufacturado":        {Valor: 0.881, Unidad: "kg", Etiqueta: "Gas manufacturado (kg)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y14"},
	"Biogas":                   {Valor: 0.002, Unidad: "kg", Etiqueta: "Biogás (kg)**", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y15"},
	"Biomasa_madera":           {Valor: 0.137, Unidad: "kg", Etiqueta: "Biomasa madera (kg)**", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y16"},
	"Biomasa_pellets":          {Valor: 0.171, Unidad: "kg", Etiqueta: "Biomasa pellets (kg)**", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y17"},
	"Biomasa_astillas":         {Valor: 0.143, Unidad: "kg", Etiqueta: "Biomasa astillas (kg)**", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y18"},
	"Biomasa_serrines_virutas": {Valor: 0.15, Unidad: "kg", Etiqueta: "Biomasa serrines virutas (kg)**", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y19"},
	"Biomasa_cascara_f_secos":  {Valor: 0.147, Unidad: "kg", Etiqueta: "Biomasa cáscara f. secos (kg)**", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y20"},
	"Biomasa_hueso_aceituna":   {Valor: 0.153, Unidad: "kg", Etiqueta: "Biomasa hueso aceituna (kg)**", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y21"},
	"Carbon_vegetal":           {Valor: 0.184, Unidad: "kg", Etiqueta: "Carbón vegetal (kg)**", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y22"},
	"Coque_de_petroleo":        {Valor: 3.184, Unidad: "kg", Etiqueta: "Coque de petróleo (kg)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y23"},
	"Coque_de_carbon":          {Valor: 3.036, Unidad: "kg", Etiqueta: "Coque de carbón (kg)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y24"},
	"Hulla_y_antracita":        {Valor: 3.138, Unidad: "kg", Etiqueta: "Hulla y antracita (kg)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y25"},
	"Hullas_subituminosas":     {Valor: 1.34, Unidad: "kg", Etiqueta: "Hullas subituminosas (kg)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y26"},
	"B7":                       {Valor: 2.517, Unidad: "l", Etiqueta: "B7 (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y28"},
	"B10":                      {Valor: 2.441, Unidad: "l", Etiqueta: "B10 (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y29"},
	"B20":                      {Valor: 2.187, Unidad: "l", Etiqueta: "B20 (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y30"},
	"B30":                      {Valor: 1.932, Unidad: "l", Etiqueta: "B30 (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y31"},
	"B100":                     {Valor: 0.152, Unidad: "l", Etiqueta: "B100 (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y32"},
	"E5":                       {Valor: 2.079, Unidad: "l", Etiqueta: "E5 (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y34"},
	"E10":                      {Valor: 1.971, Unidad: "l", Etiqueta: "E10 (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y35"},
	"E85":                      {Valor: 0.34, Unidad: "l", Etiqueta: "E85 (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y36"},
	"E100":                     {Valor: 0.014, Unidad: "l", Etiqueta: "E100 (l)", Fuente: "MITECO V6 (07/05/2026), 2. Instalaciones fijas!Y37"},
}

// FlotaCombustible — Flota (carretera), opción A.1: combustible consumido. Factores 2025, kg CO2e/ud, por tipo de vehículo.
// Pestaña "3. Vehículos y maquinaria", opción A.1, columna X (2025).
// Nota del Excel (D69): estos factores ya incluyen las emisiones de lubricantes.
var FlotaCombustible = map[string]Factor{
	"E5_Turismos":                  {Valor: 2.249, Unidad: "l", Etiqueta: "E5 (l) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X15"},
	"E5_Furgonetas_y_furgones":     {Valor: 2.246, Unidad: "l", Etiqueta: "E5 (l) | Furgonetas y furgones (N1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X16"},
	"E5_Camiones":                  {Valor: 2.254, Unidad: "l", Etiqueta: "E5 (l) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X17"},
	"E5_Ciclomotores":              {Valor: 2.308, Unidad: "l", Etiqueta: "E5 (l) | Ciclomotores (L1e, L2e)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X18"},
	"E5_Motocicletas":              {Valor: 2.336, Unidad: "l", Etiqueta: "E5 (l) | Motocicletas (L3e, L4e, L5e, L6e, L7e)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X19"},
	"E10_Turismos":                 {Valor: 2.131, Unidad: "l", Etiqueta: "E10 (l) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X20"},
	"E10_Furgonetas_y_furgones":    {Valor: 2.128, Unidad: "l", Etiqueta: "E10 (l) | Furgonetas y furgones (N1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X21"},
	"E10_Camiones":                 {Valor: 2.136, Unidad: "l", Etiqueta: "E10 (l) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X22"},
	"E10_Ciclomotores":             {Valor: 2.191, Unidad: "l", Etiqueta: "E10 (l) | Ciclomotores (L1e, L2e)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X23"},
	"E10_Motocicletas":             {Valor: 2.219, Unidad: "l", Etiqueta: "E10 (l) | Motocicletas (L3e, L4e, L5e, L6e, L7e)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X24"},
	"E85_Turismos":                 {Valor: 0.371, Unidad: "l", Etiqueta: "E85 (l) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X25"},
	"E85_Furgonetas_y_furgones":    {Valor: 0.368, Unidad: "l", Etiqueta: "E85 (l) | Furgonetas y furgones (N1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X26"},
	"E85_Camiones":                 {Valor: 0.376, Unidad: "l", Etiqueta: "E85 (l) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X27"},
	"E85_Ciclomotores":             {Valor: 0.43, Unidad: "l", Etiqueta: "E85 (l) | Ciclomotores (L1e, L2e)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X28"},
	"E85_Motocicletas":             {Valor: 0.458, Unidad: "l", Etiqueta: "E85 (l) | Motocicletas (L3e, L4e, L5e, L6e, L7e)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X29"},
	"E100_Turismos":                {Valor: 0.019, Unidad: "l", Etiqueta: "E100 (l) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X30"},
	"E100_Furgonetas_y_furgones":   {Valor: 0.016, Unidad: "l", Etiqueta: "E100 (l) | Furgonetas y furgones (N1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X31"},
	"E100_Camiones":                {Valor: 0.024, Unidad: "l", Etiqueta: "E100 (l) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X32"},
	"E100_Ciclomotores":            {Valor: 0.078, Unidad: "l", Etiqueta: "E100 (l) | Ciclomotores (L1e, L2e)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X33"},
	"E100_Motocicletas":            {Valor: 0.106, Unidad: "l", Etiqueta: "E100 (l) | Motocicletas (L3e, L4e, L5e, L6e, L7e)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X34"},
	"B7_Turismos":                  {Valor: 2.516, Unidad: "l", Etiqueta: "B7 (l) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X39"},
	"B7_Furgonetas_y_furgones":     {Valor: 2.505, Unidad: "l", Etiqueta: "B7 (l) | Furgonetas y furgones (N1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X40"},
	"B7_Camiones":                  {Valor: 2.521, Unidad: "l", Etiqueta: "B7 (l) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X41"},
	"B7_Autobuses":                 {Valor: 2.506, Unidad: "l", Etiqueta: "B7 (l) | Autobuses (M2, M3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X42"},
	"B10_Turismos":                 {Valor: 2.441, Unidad: "l", Etiqueta: "B10 (l) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X43"},
	"B10_Furgonetas_y_furgones":    {Valor: 2.429, Unidad: "l", Etiqueta: "B10 (l) | Furgonetas y furgones (N1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X44"},
	"B10_Camiones":                 {Valor: 2.446, Unidad: "l", Etiqueta: "B10 (l) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X45"},
	"B10_Autobuses":                {Valor: 2.431, Unidad: "l", Etiqueta: "B10 (l) | Autobuses (M2, M3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X46"},
	"B20_Turismos":                 {Valor: 2.189, Unidad: "l", Etiqueta: "B20 (l) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X47"},
	"B20_Furgonetas_y_furgones":    {Valor: 2.177, Unidad: "l", Etiqueta: "B20 (l) | Furgonetas y furgones (N1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X48"},
	"B20_Camiones":                 {Valor: 2.194, Unidad: "l", Etiqueta: "B20 (l) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X49"},
	"B20_Autobuses":                {Valor: 2.179, Unidad: "l", Etiqueta: "B20 (l) | Autobuses (M2, M3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X50"},
	"B30_Turismos":                 {Valor: 1.937, Unidad: "l", Etiqueta: "B30 (l) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X51"},
	"B30_Furgonetas_y_furgones":    {Valor: 1.925, Unidad: "l", Etiqueta: "B30 (l) | Furgonetas y furgones (N1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X52"},
	"B30_Camiones":                 {Valor: 1.941, Unidad: "l", Etiqueta: "B30 (l) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X53"},
	"B30_Autobuses":                {Valor: 1.926, Unidad: "l", Etiqueta: "B30 (l) | Autobuses (M2, M3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X54"},
	"B100_Turismos":                {Valor: 0.172, Unidad: "l", Etiqueta: "B100 (l) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X55"},
	"B100_Furgonetas_y_furgones":   {Valor: 0.16, Unidad: "l", Etiqueta: "B100 (l) | Furgonetas y furgones (N1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X56"},
	"B100_Camiones":                {Valor: 0.177, Unidad: "l", Etiqueta: "B100 (l) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X57"},
	"B100_Autobuses":               {Valor: 0.162, Unidad: "l", Etiqueta: "B100 (l) | Autobuses (M2, M3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X58"},
	"LPG_Turismos":                 {Valor: 1.661, Unidad: "l", Etiqueta: "LPG (l) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X59"},
	"CNG_Turismos":                 {Valor: 2.757, Unidad: "kg", Etiqueta: "CNG (kg) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X60"},
	"CNG_Camiones":                 {Valor: 2.719, Unidad: "kg", Etiqueta: "CNG (kg) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X61"},
	"CNG_Autobuses":                {Valor: 2.787, Unidad: "kg", Etiqueta: "CNG (kg) | Autobuses (M2, M3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X62"},
	"LNG_Camiones":                 {Valor: 2.719, Unidad: "kg", Etiqueta: "LNG (kg) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X63"},
	"AdBlue_Turismos":              {Valor: 0.26, Unidad: "l", Etiqueta: "AdBlue (l) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X64"},
	"AdBlue_Furgonetas_y_furgones": {Valor: 0.26, Unidad: "l", Etiqueta: "AdBlue (l) | Furgonetas y furgones (N1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X65"},
	"AdBlue_Camiones":              {Valor: 0.26, Unidad: "l", Etiqueta: "AdBlue (l) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X66"},
	"AdBlue_Autobuses":             {Valor: 0.26, Unidad: "l", Etiqueta: "AdBlue (l) | Autobuses (M2, M3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X67"},
}

// FlotaKm — Flota (carretera), opción A.2: distancia recorrida. Factores 2025, kg CO2e/km, por tipo de vehículo.
// Pestaña "3. Vehículos y maquinaria", opción A.2, columna X (2025).
// Nota del Excel (D169): los factores por km NO incluyen lubricantes.
// Nota (D186/D187): para camiones de CNG/LNG solo se proporciona CO2.
var FlotaKm = map[string]Factor{
	"Gasoleo_Turismos":               {Valor: 0.159, Unidad: "km", Etiqueta: "Gasóleo (km) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X172"},
	"Gasoleo_Furgonetas_y_furgones":  {Valor: 0.243, Unidad: "km", Etiqueta: "Gasóleo (km) | Furgonetas y furgones (N1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X173"},
	"Gasoleo_Camiones":               {Valor: 0.768, Unidad: "km", Etiqueta: "Gasóleo (km) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X174"},
	"Gasoleo_Autobuses":              {Valor: 0.981, Unidad: "km", Etiqueta: "Gasóleo (km) | Autobuses (M2, M3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X175"},
	"Gasolina_Turismos":              {Valor: 0.183, Unidad: "km", Etiqueta: "Gasolina (km) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X176"},
	"Gasolina_Furgonetas_y_furgones": {Valor: 0.238, Unidad: "km", Etiqueta: "Gasolina (km) | Furgonetas y furgones (N1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X177"},
	"Gasolina_Camiones":              {Valor: 0.678, Unidad: "km", Etiqueta: "Gasolina (km) | Camiones (N2, N3)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X178"},
	"Gasolina_Ciclomotores":          {Valor: 0.058, Unidad: "km", Etiqueta: "Gasolina (km) | Ciclomotores (L1e, L2e)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X179"},
	"Gasolina_Motocicletas":          {Valor: 0.099, Unidad: "km", Etiqueta: "Gasolina (km) | Motocicletas (L3e, L4e, L5e, L6e, L7e)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X180"},
	"LPG_Turismos":                   {Valor: 0.186, Unidad: "km", Etiqueta: "LPG (km) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X181"},
	"CNG_Turismos":                   {Valor: 0.181, Unidad: "km", Etiqueta: "CNG (km) | Turismos (M1)", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X182"},
	"CNG_Camiones":                   {Valor: 0.745, Unidad: "km", Etiqueta: "CNG (km) | Camiones (N2, N3)*", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X183"},
	"CNG_Autobuses":                  {Valor: 1.124, Unidad: "km", Etiqueta: "CNG (km) | Autobuses (M2, M3)**", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X184"},
	"LNG_Camiones":                   {Valor: 0.753, Unidad: "km", Etiqueta: "LNG (km) | Camiones (N2, N3)*", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X185"},
}

// OtroTransporte — Transporte ferroviario, marítimo y aéreo (emisiones directas). Factores 2025, kg CO2e/ud.
// Pestaña "3. Vehículos y maquinaria", sección B, columna X (2025).
var OtroTransporte = map[string]Factor{
	"Gasoleo_Ferrocarril":     {Valor: 2.725, Unidad: "l", Etiqueta: "Gasóleo (l) | Ferrocarril", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X227"},
	"Gasoleo_Maritimo":        {Valor: 2.742, Unidad: "l", Etiqueta: "Gasóleo (l) | Marítimo", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X228"},
	"Fueloleo_Maritimo":       {Valor: 3.093, Unidad: "l", Etiqueta: "Fuelóleo (l) | Marítimo", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X229"},
	"Queroseno_Aereo":         {Valor: 2.54, Unidad: "l", Etiqueta: "Queroseno (l) | Aéreo", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X230"},
	"Gasolina_aviacion_Aereo": {Valor: 2.299, Unidad: "l", Etiqueta: "Gasolina aviación (l) | Aéreo", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X231"},
}

// Maquinaria — Funcionamiento de maquinaria. Factores 2025, kg CO2e/ud.
// Pestaña "3. Vehículos y maquinaria", sección C, columna X (2025).
// Lubricantes (l): factor para uso no energético (ODU 0,20), nota D355 del Excel.
// AdBlue (l): CO2 de la reacción de reducción en el catalizador, nota D356 del Excel.
var Maquinaria = map[string]Factor{
	"Gasoleo_B_Agricola":                             {Valor: 2.719, Unidad: "l", Etiqueta: "Gasóleo B (l) | Agrícola", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X264"},
	"Gasoleo_B_Forestal":                             {Valor: 2.719, Unidad: "l", Etiqueta: "Gasóleo B (l) | Forestal", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X265"},
	"Gasoleo_B_Comercial_institucional_e_industrial": {Valor: 2.718, Unidad: "l", Etiqueta: "Gasóleo B (l) | Comercial, institucional e industrial", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X266"},
	"B7_Agricola":                                    {Valor: 2.501, Unidad: "l", Etiqueta: "B7 (l) | Agrícola", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X270"},
	"B7_Forestal":                                    {Valor: 2.501, Unidad: "l", Etiqueta: "B7 (l) | Forestal", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X271"},
	"B7_Comercial_institucional_e_industrial":        {Valor: 2.501, Unidad: "l", Etiqueta: "B7 (l) | Comercial, institucional e industrial", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X272"},
	"B10_Agricola":                                   {Valor: 2.426, Unidad: "l", Etiqueta: "B10 (l) | Agrícola", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X273"},
	"B10_Forestal":                                   {Valor: 2.426, Unidad: "l", Etiqueta: "B10 (l) | Forestal", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X274"},
	"B10_Comercial_institucional_e_industrial":       {Valor: 2.426, Unidad: "l", Etiqueta: "B10 (l) | Comercial, institucional e industrial", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X275"},
	"B20_Agricola":                                   {Valor: 2.175, Unidad: "l", Etiqueta: "B20 (l) | Agrícola", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X276"},
	"B20_Forestal":                                   {Valor: 2.175, Unidad: "l", Etiqueta: "B20 (l) | Forestal", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X277"},
	"B20_Comercial_institucional_e_industrial":       {Valor: 2.175, Unidad: "l", Etiqueta: "B20 (l) | Comercial, institucional e industrial", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X278"},
	"B30_Agricola":                                   {Valor: 1.924, Unidad: "l", Etiqueta: "B30 (l) | Agrícola", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X279"},
	"B30_Forestal":                                   {Valor: 1.924, Unidad: "l", Etiqueta: "B30 (l) | Forestal", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X280"},
	"B30_Comercial_institucional_e_industrial":       {Valor: 1.924, Unidad: "l", Etiqueta: "B30 (l) | Comercial, institucional e industrial", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X281"},
	"B100_Agricola":                                  {Valor: 0.168, Unidad: "l", Etiqueta: "B100 (l) | Agrícola", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X282"},
	"B100_Forestal":                                  {Valor: 0.168, Unidad: "l", Etiqueta: "B100 (l) | Forestal", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X283"},
	"B100_Comercial_institucional_e_industrial":      {Valor: 0.168, Unidad: "l", Etiqueta: "B100 (l) | Comercial, institucional e industrial", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X284"},
	"E5_Forestal":                                    {Valor: 2.444, Unidad: "l", Etiqueta: "E5 (l) | Forestal", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X287"},
	"E5_Comercial_institucional_e_industrial":        {Valor: 2.622, Unidad: "l", Etiqueta: "E5 (l) | Comercial, institucional e industrial", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X288"},
	"E10_Forestal":                                   {Valor: 2.325, Unidad: "l", Etiqueta: "E10 (l) | Forestal", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X289"},
	"E10_Comercial_institucional_e_industrial":       {Valor: 2.503, Unidad: "l", Etiqueta: "E10 (l) | Comercial, institucional e industrial", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X290"},
	"E85_Forestal":                                   {Valor: 0.538, Unidad: "l", Etiqueta: "E85 (l) | Forestal", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X291"},
	"E85_Comercial_institucional_e_industrial":       {Valor: 0.716, Unidad: "l", Etiqueta: "E85 (l) | Comercial, institucional e industrial", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X292"},
	"E100_Forestal":                                  {Valor: 0.181, Unidad: "l", Etiqueta: "E100 (l) | Forestal", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X293"},
	"E100_Comercial_institucional_e_industrial":      {Valor: 0.359, Unidad: "l", Etiqueta: "E100 (l) | Comercial, institucional e industrial", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X294"},
	"Lubricantes":                                    {Valor: 0.51, Unidad: "l", Etiqueta: "Lubricantes (l)*", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X295"},
	"AdBlue":                                         {Valor: 0.26, Unidad: "l", Etiqueta: "AdBlue (l)**", Fuente: "MITECO V6 (07/05/2026), 3. Vehículos y maquinaria!X296"},
}

// RefrigerantesGWP — PCA/GWP (100 años) según IPCC AR6, transcritos de la pestaña
// "4. Emisiones fugitivas", columna I (sin año: aplica a todo el periodo).
// Fuente citada por el Excel: Material Suplementario del Capítulo 7 del IPCC AR6
// (https://www.ipcc.ch/report/ar6/wg1/downloads/report/IPCC_AR6_WGI_Chapter07_SM.pdf).
// Usar SIEMPRE AR6 (no AR5): p. ej. R-134a = 1530 (AR6) frente a 1430 (AR5).
var RefrigerantesGWP = map[string]float64{
	"HFC_23":       14600.0, // HFC-23 (4. Emisiones fugitivas!I6)
	"HFC_32":       771.0,   // HFC-32 (4. Emisiones fugitivas!I7)
	"HFC_41":       135.0,   // HFC-41 (4. Emisiones fugitivas!I8)
	"HFC_125":      3740.0,  // HFC-125 (4. Emisiones fugitivas!I9)
	"HFC_134":      1260.0,  // HFC-134 (4. Emisiones fugitivas!I10)
	"HFC_134a":     1530.0,  // HFC-134a (4. Emisiones fugitivas!I11)
	"HFC_143":      364.0,   // HFC-143 (4. Emisiones fugitivas!I12)
	"HFC_143a":     5810.0,  // HFC-143a (4. Emisiones fugitivas!I13)
	"HFC_152":      21.5,    // HFC-152 (4. Emisiones fugitivas!I14)
	"HFC_152a":     164.0,   // HFC-152a (4. Emisiones fugitivas!I15)
	"HFC_161":      4.84,    // HFC-161 (4. Emisiones fugitivas!I16)
	"HFC_227ea":    3600.0,  // HFC-227ea (4. Emisiones fugitivas!I17)
	"HFC_236cb":    1350.0,  // HFC-236cb (4. Emisiones fugitivas!I18)
	"HFC_236ea":    1500.0,  // HFC-236ea (4. Emisiones fugitivas!I19)
	"HFC_236fa":    8690.0,  // HFC-236fa (4. Emisiones fugitivas!I20)
	"HFC_245ca":    787.0,   // HFC-245ca (4. Emisiones fugitivas!I21)
	"HFC_245fa":    962.0,   // HFC-245fa (4. Emisiones fugitivas!I22)
	"HFC_365mfc":   914.0,   // HFC-365mfc (4. Emisiones fugitivas!I23)
	"HFC_43_10mee": 1600.0,  // HFC-43-10mee (4. Emisiones fugitivas!I24)
	"HCFC_22":      1960.0,  // HCFC-22 (4. Emisiones fugitivas!I25)
	"R_404A":       4728.0,  // R-404A (4. Emisiones fugitivas!I26)
	"R_407A":       2262.0,  // R-407A (4. Emisiones fugitivas!I27)
	"R_407B":       3001.0,  // R-407B (4. Emisiones fugitivas!I28)
	"R_407C":       1908.0,  // R-407C (4. Emisiones fugitivas!I29)
	"R_407F":       1965.0,  // R-407F (4. Emisiones fugitivas!I30)
	"R_410A":       2256.0,  // R-410A (4. Emisiones fugitivas!I31)
	"R_410B":       2404.0,  // R-410B (4. Emisiones fugitivas!I32)
	"R_413A":       2183.0,  // R-413A (4. Emisiones fugitivas!I33)
	"R_417A":       2508.0,  // R-417A (4. Emisiones fugitivas!I34)
	"R_417B":       3235.0,  // R-417B (4. Emisiones fugitivas!I35)
	"R_422A":       3359.0,  // R-422A (4. Emisiones fugitivas!I36)
	"R_422D":       2917.0,  // R-422D (4. Emisiones fugitivas!I37)
	"R_424A":       2608.0,  // R-424A (4. Emisiones fugitivas!I38)
	"R_426A":       1614.0,  // R-426A (4. Emisiones fugitivas!I39)
	"R_427A":       2397.0,  // R-427A (4. Emisiones fugitivas!I40)
	"R_428A":       4061.0,  // R-428A (4. Emisiones fugitivas!I41)
	"R_434A":       3654.0,  // R-434A (4. Emisiones fugitivas!I42)
	"R_437A":       1930.0,  // R-437A (4. Emisiones fugitivas!I43)
	"R_438A":       2425.0,  // R-438A (4. Emisiones fugitivas!I44)
	"R_442A":       2042.0,  // R-442A (4. Emisiones fugitivas!I45)
	"R_449A":       1504.0,  // R-449A (4. Emisiones fugitivas!I46)
	"R_452A":       2292.0,  // R-452A (4. Emisiones fugitivas!I47)
	"R_453A":       1905.0,  // R-453A (4. Emisiones fugitivas!I48)
	"R_507A":       4775.0,  // R-507A (4. Emisiones fugitivas!I49)
}

// OtrosGasesGWP — PCA/GWP AR6 de otros gases fugitivos (pestaña "4. Emisiones fugitivas", sección B).
var OtrosGasesGWP = map[string]float64{
	"Dioxido_de_Carbono":       1.0,     // Dióxido de Carbono (4. Emisiones fugitivas!I57)
	"Metano":                   27.9,    // Metano (4. Emisiones fugitivas!I58)
	"Oxido_nitroso":            273.0,   // Óxido nitroso (4. Emisiones fugitivas!I59)
	"Hexafluoruro_de_azufre":   24300.0, // Hexafluoruro de azufre (4. Emisiones fugitivas!I60)
	"Trifluoruro_de_nitrogeno": 17400.0, // Trifluoruro de nitrógeno (4. Emisiones fugitivas!I61)
	"Isoflurano":               539.0,   // Isoflurano (4. Emisiones fugitivas!I62)
	"Desflurano":               2590.0,  // Desflurano (4. Emisiones fugitivas!I63)
	"Sevoflurano":              195.0,   // Sevoflurano (4. Emisiones fugitivas!I64)
	"Hexafluoroetano":          12400.0, // Hexafluoroetano (4. Emisiones fugitivas!I65)
	"Octofluorpropano":         9290.0,  // Octofluorpropano (4. Emisiones fugitivas!I66)
}

// PCAAR6 — PCA (100 años) de los gases de combustión, IPCC AR6
// (pestaña "1. PCA", celdas I4-I6). Para descomponer CO2/CH4/N2O en CO2e.
var PCAAR6 = map[string]float64{
	"CO2": 1,    // 1. PCA!I4 (AR6)
	"CH4": 27.9, // 1. PCA!I5 (AR6)
	"N2O": 273,  // 1. PCA!I6 (AR6)
}

// MixElectrico2025 — factores de mix eléctrico 2025 (pestaña "5. Factores de mix eléctricos").
// kg CO2e/kWh. Documentados para la FUTURA versión de alcance 2: la v1 del tool no
// calcula electricidad (spec-alcance1.md, regla 3).
//
// RESUELVE la discrepancia 0,19 vs 0,258: el valor oficial MITECO/CNMC para 2025 es
// 0,258 (Mix sin GdO, celda H4). El 0,19 de fuentes secundarias no figura en el
// Excel oficial y se descarta.
var MixElectrico2025 = struct {
	MixSinGdO            float64 // H4: 0,258 kg CO2e/kWh — factor location-based por defecto
	GdORenovables        float64 // H6: 0 — con Garantía de Origen renovable
	GdOCogAltaEficiencia float64 // H8: 0,302 — GdO de cogeneración de alta eficiencia
}{
	MixSinGdO:            0.258, // 5. Factores de mix eléctricos!H4
	GdORenovables:        0,     // 5. Factores de mix eléctricos!H6
	GdOCogAltaEficiencia: 0.302, // 5. Factores de mix eléctricos!H8
}

// GasNatural — constantes de conversión para gas natural
// (notas E38/E47, hoja "2. Instalaciones fijas").
var GasNatural = struct {
	// FactorPCS: factor 2025 en kg CO2e/kWhPCS. El consumo debe introducirse en kWhPCS.
	FactorPCS float64
	// FactorPCI: FactorPCS * 0,901 (conversión PCS->PCI, Documento de Inventario Nacional).
	FactorPCI float64
	// m3 -> kWhPCS: el Excel no da factor único; el PDF de instrucciones indica usar el
	// factor kWh/m3 de la factura del suministro (apartado instalaciones fijas).
}{
	FactorPCS: 0.182,         // 2. Instalaciones fijas!Y8 (2025)
	FactorPCI: 0.182 * 0.901, // = 0.164 (2025)
}

// Combustible resuelve un tipo de combustible del JSON de entrada (alcance 1,
// combustión estacionaria y flota) a su factor oficial 2025.
//
// Tipos válidos y decisiones de mapeo (31/08/2026):
//
//	gasoil_a      -> B7 (l): el "Gasóleo A" dejó de venderse en España en 2019 y en el
//	                   Excel pasa a llamarse B7. Valor 2025: 2.517 kg CO2e/l.
//	gasoil_c      -> Gasóleo C (l). Valor 2025: 2.898 kg CO2e/l.
//	gasolina_95   -> E5 (l): la gasolina 95 española desde 2019 es E5. Valor 2025: 2.079.
//	gasolina_98   -> E10 (l): la gasolina premium 98 se asocia a E10. Valor 2025: 1.971.
//	gas_natural   -> Gas natural (kWhPCS). Valor 2025: 0.182 kg CO2e/kWhPCS.
//
// AVISO (valores oficiales vs fuentes secundarias): los valores de
// calculartuhuellacarbono.com (gasoil 2,55; gasoil C 2,79) NO son los del
// Excel oficial MITECO (B7 2.517; Gasóleo C 2.898). Gana el oficial.
func Combustible(tipo string) (Factor, error) {
	switch tipo {
	case "gasoil_a":
		return Fijas["B7"], nil
	case "gasoil_c":
		return Fijas["Gasoleo_C"], nil
	case "gasolina_95":
		return Fijas["E5"], nil
	case "gasolina_98":
		return Fijas["E10"], nil
	case "gas_natural":
		f := Fijas["Gas_natural"]
		f.Unidad = "kWhPCS"
		return f, nil
	default:
		return Factor{}, fmt.Errorf("tipo de combustible desconocido %q (válido: gasoil_a, gasoil_c, gasolina_95, gasolina_98, gas_natural)", tipo)
	}
}

// gwpClaves — índice de GWP100 AR6 con claves normalizadas en minúscula.
// Normalización (GWP): quitar guiones y espacios y pasar a minúscula.
var gwpClaves = map[string]float64{
	"hfc23":                  14600.0, // HFC-23 (4. Emisiones fugitivas!I6)
	"hfc32":                  771.0,   // HFC-32 (4. Emisiones fugitivas!I7)
	"r32":                    771.0,   // alias R-32
	"hfc41":                  135.0,   // HFC-41 (4. Emisiones fugitivas!I8)
	"hfc125":                 3740.0,  // HFC-125 (4. Emisiones fugitivas!I9)
	"hfc134":                 1260.0,  // HFC-134 (4. Emisiones fugitivas!I10)
	"hfc134a":                1530.0,  // HFC-134a (4. Emisiones fugitivas!I11)
	"r134a":                  1530.0,  // alias R-134a
	"hfc143":                 364.0,   // HFC-143 (4. Emisiones fugitivas!I12)
	"hfc143a":                5810.0,  // HFC-143a (4. Emisiones fugitivas!I13)
	"hfc152":                 21.5,    // HFC-152 (4. Emisiones fugitivas!I14)
	"hfc152a":                164.0,   // HFC-152a (4. Emisiones fugitivas!I15)
	"hfc161":                 4.84,    // HFC-161 (4. Emisiones fugitivas!I16)
	"hfc227ea":               3600.0,  // HFC-227ea (4. Emisiones fugitivas!I17)
	"hfc236cb":               1350.0,  // HFC-236cb (4. Emisiones fugitivas!I18)
	"hfc236ea":               1500.0,  // HFC-236ea (4. Emisiones fugitivas!I19)
	"hfc236fa":               8690.0,  // HFC-236fa (4. Emisiones fugitivas!I20)
	"hfc245ca":               787.0,   // HFC-245ca (4. Emisiones fugitivas!I21)
	"hfc245fa":               962.0,   // HFC-245fa (4. Emisiones fugitivas!I22)
	"hfc365mfc":              914.0,   // HFC-365mfc (4. Emisiones fugitivas!I23)
	"hfc4310mee":             1600.0,  // HFC-43-10mee (4. Emisiones fugitivas!I24)
	"hcfc22":                 1960.0,  // HCFC-22 (4. Emisiones fugitivas!I25)
	"r22":                    1960.0,  // alias R-22
	"r404a":                  4728.0,  // R-404A (4. Emisiones fugitivas!I26)
	"r407a":                  2262.0,  // R-407A (4. Emisiones fugitivas!I27)
	"r407b":                  3001.0,  // R-407B (4. Emisiones fugitivas!I28)
	"r407c":                  1908.0,  // R-407C (4. Emisiones fugitivas!I29)
	"r407f":                  1965.0,  // R-407F (4. Emisiones fugitivas!I30)
	"r410a":                  2256.0,  // R-410A (4. Emisiones fugitivas!I31)
	"r410b":                  2404.0,  // R-410B (4. Emisiones fugitivas!I32)
	"r413a":                  2183.0,  // R-413A (4. Emisiones fugitivas!I33)
	"r417a":                  2508.0,  // R-417A (4. Emisiones fugitivas!I34)
	"r417b":                  3235.0,  // R-417B (4. Emisiones fugitivas!I35)
	"r422a":                  3359.0,  // R-422A (4. Emisiones fugitivas!I36)
	"r422d":                  2917.0,  // R-422D (4. Emisiones fugitivas!I37)
	"r424a":                  2608.0,  // R-424A (4. Emisiones fugitivas!I38)
	"r426a":                  1614.0,  // R-426A (4. Emisiones fugitivas!I39)
	"r427a":                  2397.0,  // R-427A (4. Emisiones fugitivas!I40)
	"r428a":                  4061.0,  // R-428A (4. Emisiones fugitivas!I41)
	"r434a":                  3654.0,  // R-434A (4. Emisiones fugitivas!I42)
	"r437a":                  1930.0,  // R-437A (4. Emisiones fugitivas!I43)
	"r438a":                  2425.0,  // R-438A (4. Emisiones fugitivas!I44)
	"r442a":                  2042.0,  // R-442A (4. Emisiones fugitivas!I45)
	"r449a":                  1504.0,  // R-449A (4. Emisiones fugitivas!I46)
	"r452a":                  2292.0,  // R-452A (4. Emisiones fugitivas!I47)
	"r453a":                  1905.0,  // R-453A (4. Emisiones fugitivas!I48)
	"r507a":                  4775.0,  // R-507A (4. Emisiones fugitivas!I49)
	"co2":                    1.0,     // alias Dióxido de Carbono (4. Emisiones fugitivas!I57)
	"dioxidodecarbono":       1.0,     // Dióxido de Carbono (4. Emisiones fugitivas!I57)
	"metano":                 27.9,    // Metano (4. Emisiones fugitivas!I58)
	"oxidonitroso":           273.0,   // Óxido nitroso (4. Emisiones fugitivas!I59)
	"sf6":                    24300.0, // Hexafluoruro de azufre (4. Emisiones fugitivas!I60)
	"hexafluorurodeazufre":   24300.0, // alias (4. Emisiones fugitivas!I60)
	"trifluorurodenitrogeno": 17400.0, // Trifluoruro de nitrógeno (4. Emisiones fugitivas!I61)
	"nf3":                    17400.0, // alias (4. Emisiones fugitivas!I61)
	"isoflurano":             539.0,   // Isoflurano (4. Emisiones fugitivas!I62)
	"desflurano":             2590.0,  // Desflurano (4. Emisiones fugitivas!I63)
	"sevoflurano":            195.0,   // Sevoflurano (4. Emisiones fugitivas!I64)
	"hexafluoroetano":        12400.0, // Hexafluoroetano (4. Emisiones fugitivas!I65)
	"octofluorpropano":       9290.0,  // Octofluorpropano (4. Emisiones fugitivas!I66)
}

// GWP devuelve el GWP100 (AR6) de un gas refrigerante u otro gas fugitivo.
// Acepta variantes de notación ("R410A", "r-410a", "R-410A", "sf6", ...).
func GWP(gas string) (float64, bool) {
	k := strings.NewReplacer("-", "", " ", "").Replace(strings.ToLower(gas))
	v, ok := gwpClaves[k]
	return v, ok
}
