<p align="center"><img src="assets/demo.gif" alt="ARA 1840 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1840 logo" width="120"></p>

# ARA 1840 — Planificador de Viaje Lento

**Estadías más largas, rutinas locales y tramos de bajo carbono — mira lo que ahorra ir despacio.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1840/actions/workflows/ci.yml/badge.svg)

## Qué hace

Slow travel stays, local routines and low-carbon routes. Funciona totalmente en tu máquina (solo 127.0.0.1), solo biblioteca estándar, cero dependencias, sin nube, sin telemetría. Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada; README en los tres idiomas.

- Ventana del tren lento
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 1840](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Go, standard library only.

```bash
./bin/ara1840 demo
./bin/ara1840 plan exemplo/stays.json
./bin/ara1840 grafico assets/grafico.svg
./bin/ara1840 serve   # http://127.0.0.1:18400
make check
```

## Demo determinista

```text
ARA 1840 — Slow Travel Planner (demo, 2026-12-18)
- Porto                  14 nights · lodging 770.00 · train 310 km · 10.85 kg CO2e · routine 100/100
- Coimbra                10 nights · lodging 420.00 · train 120 km · 4.20 kg CO2e · routine 71/100
- Évora                  7 nights · lodging 336.00 · bus 210 km · 12.60 kg CO2e · routine 50/100
- Sintra                 5 nights · lodging 325.00 · bike 45 km · 0.00 kg CO2e · routine 36/100
36 nights · lodging 1851.00 · avg stay 9.00 nights · 27.65 kg CO2e (saved 95.65 vs flying) · slow score 64/100
```

## Entrada de ejemplo

[`exemplo/stays.json`](exemplo/stays.json) — Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1840","porta":18400}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/plan` | analiza tu JSON (mismo formato del ejemplo) |

## Pruebas

```bash
make check   # tests (incl. EN/PT/ES coverage) + demo + chart diff
```

## Privacidad

Tus datos nunca salen de la máquina: el servidor escucha solo en 127.0.0.1 y no hace peticiones externas.

## Límites honestos

Los factores de emisión son estimaciones aproximadas, no contabilidad certificada. Consulta horarios con los operadores.

## Licencia

MIT — ver [LICENSE](LICENSE).
