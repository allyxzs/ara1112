<p align="center"><img src="assets/demo.gif" alt="ARA 1112 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1112 logo" width="120"></p>

# ARA 1112 — Diário de Movimento Diário

**Seus minutos de movimento diário, energia percebida e sintomas anotados — registrados e resumidos, nunca interpretados, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1112/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1112 é um diário privado de movimento diário. Para cada dia você registra os minutos que se moveu, sua energia percebida (1–10) e, se quiser, uma anotação de sintomas em texto livre, nas suas palavras. O agente resume o diário: minutos totais e média, tendência da segunda metade do período contra a primeira, melhor dia, maior sequência ativa, energia percebida média e quantos dias têm sintoma anotado. As anotações de sintomas são apenas guardadas, mostradas de volta e contadas — o agente nunca as interpreta.

- Gráfico de barras laranja de minutos por dia, com topo violeta nos dias com sintoma anotado
- Registro diário com minutos, energia percebida e suas anotações
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1112](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1112 demo
./bin/ara1112 demo --lang pt        # também: --lang es
./bin/ara1112 summarize exemplo/diario.json
./bin/ara1112 grafico assets/grafico.svg
./bin/ara1112 serve   # http://127.0.0.1:11120
make check
```

## Demo determinística

```text
ARA 1112 — Diário de Movimento Diário (demo, 2026-12-17)
- 2026-12-08   25 min  energia 6/10
- 2026-12-09   40 min  energia 7/10
- 2026-12-10   15 min  energia 5/10  anotação: stiff knee in the morning (my note)
- 2026-12-11   55 min  energia 8/10
- 2026-12-12   30 min  energia 6/10
- 2026-12-13   70 min  energia 9/10
- 2026-12-14   20 min  energia 5/10  anotação: tired legs after the walk (my note)
- 2026-12-15   45 min  energia 7/10
- 2026-12-16   60 min  energia 8/10
- 2026-12-17   50 min  energia 8/10
total 410 min · média 41.0 min/dia · tendência subindo (+16.0 min/dia, +48.5%) · 2 dias com sintomas anotados · energia média 6.9/10
Apenas registro e resumo — sem diagnóstico nem prescrição. Sintomas persistentes: procure um profissional de saúde.
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline. Cada registro é `{"date": "YYYY-MM-DD", "minutes": 30, "energy": 7, "symptoms": "sua anotação"}`.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1112","porta":11120}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/summarize` | resume `{"entries":[...]}` |

## Testes

```bash
make test
make check   # testes + diff byte a byte do gráfico + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seu diário nunca sai da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Isto é **apenas registro e resumo** do que você anotou. **Não** diagnostica, não prescreve, não recomenda tratamento e não substitui um profissional de saúde, e nunca interpreta suas anotações de sintomas — só conta os dias que têm uma. Se os sintomas persistirem, piorarem ou preocuparem, procure um profissional de saúde.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
