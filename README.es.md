<p align="center"><img src="assets/demo.gif" alt="ARA 1112 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1112 logo" width="120"></p>

# ARA 1112 — Diario de Movimiento Diario

**Tus minutos de movimiento diario, energía percibida y síntomas anotados — registrados y resumidos, nunca interpretados, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1112/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1112 es un diario privado de movimiento diario. Para cada día registras los minutos que te moviste, tu energía percibida (1–10) y, si quieres, una nota de síntomas en texto libre, con tus palabras. El agente resume el diario: minutos totales y promedio, tendencia de la segunda mitad del período frente a la primera, mejor día, racha activa más larga, energía percibida media y cuántos días tienen un síntoma anotado. Las notas de síntomas solo se guardan, se muestran de vuelta y se cuentan — el agente nunca las interpreta.

- Gráfico de barras naranja de minutos por día, con tapa violeta en los días con síntoma anotado
- Registro diario con minutos, energía percibida y tus notas
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1112](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1112 demo
./bin/ara1112 demo --lang es        # también: --lang pt
./bin/ara1112 summarize exemplo/diario.json
./bin/ara1112 grafico assets/grafico.svg
./bin/ara1112 serve   # http://127.0.0.1:11120
make check
```

## Demo determinista

```text
ARA 1112 — Diario de Movimiento Diario (demo, 2026-12-17)
- 2026-12-08   25 min  energía 6/10
- 2026-12-09   40 min  energía 7/10
- 2026-12-10   15 min  energía 5/10  nota: stiff knee in the morning (my note)
- 2026-12-11   55 min  energía 8/10
- 2026-12-12   30 min  energía 6/10
- 2026-12-13   70 min  energía 9/10
- 2026-12-14   20 min  energía 5/10  nota: tired legs after the walk (my note)
- 2026-12-15   45 min  energía 7/10
- 2026-12-16   60 min  energía 8/10
- 2026-12-17   50 min  energía 8/10
total 410 min · promedio 41.0 min/día · tendencia subiendo (+16.0 min/día, +48.5%) · 2 días con síntomas anotados · energía media 6.9/10
Solo registro y resumen — sin diagnóstico ni prescripción. Síntomas persistentes: consulta a un profesional de salud.
```

## Ejemplo de entrada

Ver [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión. Cada registro es `{"date": "YYYY-MM-DD", "minutes": 30, "energy": 7, "symptoms": "tu nota"}`.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1112","porta":11120}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/summarize` | resume `{"entries":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff byte a byte del gráfico + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tu diario nunca sale de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Esto es **solo registro y resumen** de lo que anotaste. **No** diagnostica, no prescribe, no recomienda tratamiento y no sustituye a un profesional de salud, y nunca interpreta tus notas de síntomas — solo cuenta los días que tienen una. Si los síntomas persisten, empeoran o te preocupan, consulta a un profesional de salud.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
