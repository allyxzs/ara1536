<p align="center"><img src="assets/demo.gif" alt="ARA 1536 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1536 logo" width="120"></p>

# ARA 1536 — Checklist de Transferência de Veículo

**Um planejador de entrega das chaves: documentos, bloqueios e o prazo de transferência, passo a passo — privado e offline.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1536/actions/workflows/ci.yml/badge.svg)

## O que faz

Um planejador de entrega das chaves: documentos, bloqueios e o prazo de transferência, passo a passo — privado e offline.

- Prontidão as the hero number, key metrics, detail rows and next steps
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself
- Go, standard library only, zero dependencies

## Interface

![ARA 1536](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1536 demo
./bin/ara1536 analyze exemplo/input.json
./bin/ara1536 grafico assets/grafico.svg
./bin/ara1536 serve   # http://127.0.0.1:15360
make check
```

## Demo determinística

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

## Exemplo de entrada

Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. Veja [`exemplo/`](exemplo/).

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1536","porta":15360}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/analyze` | Analisa o JSON de entrada (mesmo formato de `exemplo/input.json`) |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Limites honestos: organizador local de checklist. Não consulta Detran, financeiras ou tribunais, não verifica gravames, multas ou propriedade, e não substitui cartório, advogado nem o procedimento e prazos oficiais de transferência.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
