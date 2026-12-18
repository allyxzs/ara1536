<p align="center"><img src="assets/demo.gif" alt="ARA 1536 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1536 logo" width="120"></p>

# ARA 1536 — Lista de Transferencia de Vehículo

**Un planificador de entrega de llaves: documentos, bloqueos y el plazo de transferencia, paso a paso — privado y sin conexión.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1536/actions/workflows/ci.yml/badge.svg)

## Qué hace

Un planificador de entrega de llaves: documentos, bloqueos y el plazo de transferencia, paso a paso — privado y sin conexión.

- Preparación as the hero number, key metrics, detail rows and next steps
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself
- Go, standard library only, zero dependencies

## Interfaz

![ARA 1536](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1536 demo
./bin/ara1536 analyze exemplo/input.json
./bin/ara1536 grafico assets/grafico.svg
./bin/ara1536 serve   # http://127.0.0.1:15360
make check
```

## Demo determinista

```text
ARA 1536 — Vehicle Transfer Checklist (demo, 2026-12-18)
headline 50% · status blocked
- Required done: 2/4
- All items done: 3/6
- Transfer deadline: 2027-01-09
- Days left: 22
- Blockers: 4
  * Lien release letter — finance · required [missing]
  * Inspection report — inspection · required [missing]
  * CRV / title document — documents · required [done]
  * Buyer ID and proof of address — documents · required [done]
  * Spare key and manual — handover · optional [done]
  * Service history folder — handover · optional [pending]
actions: [clear_fines release_lien book_inspection sign_at_notary notify_insurer]
```

## Ejemplo de entrada

Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. Mira [`exemplo/`](exemplo/).

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1536","porta":15360}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/analyze` | Analiza el JSON de entrada (mismo formato que `exemplo/input.json`) |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Límites honestos: organizador local de lista de verificación. No consulta registros, financieras ni tribunales, no verifica gravámenes, multas ni propiedad, y no sustituye a notario, abogado ni el procedimiento y plazos oficiales.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
