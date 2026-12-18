# ARA 2096 — Explicador de Materia Programable

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="84" alt="logo">

**Una pila de piezas listas se vuelve un puente — cuenta módulos, energía y minutos.**

## Qué hace

Un explicador de materiales que cambian de forma y materia enjambre. Elige la forma objetivo (cubo, puente, esfera, garra, torre), número de módulos, tamaño del módulo, energía almacenada y modo de control; estima módulos necesarios, tasa de relleno, pasos de transformación, tiempo con paralelismo, energía necesaria frente a almacenada, complejidad de coordinación y una nota de viabilidad con motivos claros. La demo transforma cuatro escenarios fijos.

## Demo determinista (datos ficticios fijos, fecha de referencia 2026-12-18)

```sh
./bin/ara2096 demo
./bin/ara2096 explain exemplo/cenarios.json
./bin/ara2096 grafico assets/grafico.svg   # TypeScript: ./bin/ara2096 grafico > assets/grafico.svg
./bin/ara2096 --version
```

Ejemplo input (`exemplo/cenarios.json` is a JSON array; a single object also works on the API):

```json
{"shape":"bridge","modules":140,"moduleMm":20,"energyWh":6,"control":"central"}
```

## Captura

![print](assets/print.png)

## Gráfico (generado por el propio código)

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```sh
make check     # tests + deterministic chart diff + demo + example
make serve     # http://127.0.0.1:20960
```

Interface: dark premium dashboard, **morphing tile grid**, accent `#fb923c`. Full UI in English / Português / Español with a visible selector, saved preference (localStorage), English by default.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara2096","porta":20960}`
- `GET /api/demo` → deterministic demo JSON
- `POST /api/explain` → JSON body like the example above; returns the computed result with score, grade and recommendation codes.

## Pruebas

```sh
make test
```

Tests cover the core math, edge cases, the HTTP API, and the three languages (same i18n keys in EN/PT/ES, selector + localStorage, the three READMEs linked).

## Privacidad

Local primero: escucha solo en `127.0.0.1:20960`, sin red externa, sin CDN, sin telemetría, solo biblioteca estándar, cero dependencias. Tus entradas nunca salen de esta máquina.

## Límites honestos

Límite honesto: la materia programable a esta escala es investigación, no un producto. Los números son estimaciones didácticas de orden de magnitud (complejidad fija por forma), no garantías de ingeniería para ningún enjambre robótico real.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
