# alcance1

Calcula el **alcance 1** de la huella de carbono de tu empresa en 10 minutos y
obtén la respuesta lista para el cuestionario de sostenibilidad de tu cliente.

> ¿Tu cliente grande te ha mandado un cuestionario de proveedores con
> preguntas de CO2? Esto calcula la parte que te toca hacer tú (alcance 1) con
> **factores oficiales españoles (MITECO/IPCC AR6)**, sin registro, sin
> formulario, sin consultora.

## Instalación

```sh
# Opción A: con Go
go install github.com/cesarempathy/alcance1@latest

# Opción B: descarga el binario de los releases (no hace falta Go)
# https://github.com/cesarempathy/alcance1/releases
```

## Uso

```sh
alcance1 calc inventario.json -o salida/
```

Sale:

- `result.json` — desglose con trazabilidad (cada factor con su fuente)
- `respuesta.txt` — texto plano **pegable en el cuestionario de tu cliente**
- `informe.pdf` — una página, con metodología citada, para enviar

## Ejemplo de inventario

```json
{
  "empresa": "Metalmecánica Demo S.L.",
  "año": 2025,
  "combustión": [
    {"tipo": "gasoil_c", "unidad": "litros", "cantidad": 12000, "nota": "caldera + maquinaria"},
    {"tipo": "gas_natural", "unidad": "kwh_pcs", "cantidad": 40000, "nota": "hornos"}
  ],
  "flota": [
    {"tipo": "gasoil_a", "unidad": "litros", "cantidad": 3500, "nota": "flota diésel"}
  ],
  "frio": [
    {"gas": "r410a", "fugas_pct": 10, "carga_kg": 50}
  ]
}
```

Resultado de ese ejemplo:

| Categoría | tCO2e |
|---|---|
| Combustión estacionaria | 42,06 |
| Flota propia | 8,81 |
| Fugas de refrigerantes | 11,28 |
| **Total alcance 1** | **62,15** |

(Factores MITECO V6, publicados 07/05/2026, periodo 2007-2025: gasóleo C
2,898 kg/l, gas natural 0,182 kg/kWhPCS, diésel flota 2,517 kg/l, R410A
GWP 2.256 según la hoja "4. Emisiones fugitivas" del Excel MITECO V6.)

## Qué calcula

- Combustión estacionaria: gasoil A/C, gasolina 95/98, gas natural
- Flota propia: litros de fuel × factor
- Fugas de fluidos refrigerantes (GWP IPCC AR6)

**No calcula** alcance 2 (electricidad) ni alcance 3. A propósito: el alcance 2
de la red española tiene su propia historia y el alcance 3 es el de tu
cliente, no el tuyo. El alcance 2 está disponible bajo petición.

## Tipos y unidades válidos

| `tipo` | `unidad` |
|---|---|
| `gasoil_a`, `gasoil_c`, `gasolina_95`, `gasolina_98` | `litros` |
| `gas_natural` | `kwh_pcs` |

Gases refrigerantes: `r134a`, `r32`, `r407c`, `r410a`, `r404a`, `sf6`.

## Metodología

GHG Protocol Corporate Standard (alcance 1: combustión estacionaria, flota
propia, fugas). Factores:

- Combustibles y flota: Excel oficial de factores del MITECO —
  edición 2026 (V6, publicada 07/05/2026), periodo 2007-2025; cada valor
  citado celda a celda en `internal/factors/factors.go`
- Refrigerantes: GWP a 100 años, IPCC AR6

Cada valor está citado en el código. Si un factor no está verificado, esa
categoría no existe: mejor no calcularla que calcularla mal.

## El PDF

El `informe.pdf` incluye la edición de factores usada, pensado para que un
auditor de tu cliente no lo rechace.

## Licencia

MIT. Hecho en Luarca, Asturias — para pymes a las que les llega el
cuestionario y no saben por dónde empezar. ¿Dudas? hola@ecopunk.es
