<p align="center"><img src="assets/demo.gif" alt="ARA 1840 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1840 logo" width="120"></p>

# ARA 1840 — Planejador de Viagem Lenta

**Estadias mais longas, rotinas locais e trechos de baixo carbono — veja o que desacelerar economiza.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1840/actions/workflows/ci.yml/badge.svg)

## O que faz

Slow travel stays, local routines and low-carbon routes. Roda inteiramente na sua máquina (só 127.0.0.1), só biblioteca padrão, zero dependências, sem nuvem, sem telemetria. Interface trilíngue EN (padrão) / PT / ES com preferência salva; READMEs nos três idiomas.

- Janela do trem lento
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 1840](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Go, standard library only.

```bash
./bin/ara1840 demo
./bin/ara1840 plan exemplo/stays.json
./bin/ara1840 grafico assets/grafico.svg
./bin/ara1840 serve   # http://127.0.0.1:18400
make check
```

## Demo determinística

```text
ARA 1840 — Slow Travel Planner (demo, 2026-12-18)
- Porto                  14 nights · lodging 770.00 · train 310 km · 10.85 kg CO2e · routine 100/100
- Coimbra                10 nights · lodging 420.00 · train 120 km · 4.20 kg CO2e · routine 71/100
- Évora                  7 nights · lodging 336.00 · bus 210 km · 12.60 kg CO2e · routine 50/100
- Sintra                 5 nights · lodging 325.00 · bike 45 km · 0.00 kg CO2e · routine 36/100
36 nights · lodging 1851.00 · avg stay 9.00 nights · 27.65 kg CO2e (saved 95.65 vs flying) · slow score 64/100
```

## Entrada de exemplo

[`exemplo/stays.json`](exemplo/stays.json) — Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1840","porta":18400}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/plan` | analisa seu JSON (mesmo formato do exemplo) |

## Testes

```bash
make check   # tests (incl. EN/PT/ES coverage) + demo + chart diff
```

## Privacidade

Seus dados nunca saem da máquina: o servidor escuta só em 127.0.0.1 e não faz requisições externas.

## Limites honestos

Fatores de emissão são estimativas grosseiras de planejamento, não contabilidade certificada. Confira horários com as operadoras.

## Licença

MIT — veja [LICENSE](LICENSE).
