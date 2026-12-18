# ARA 2096 — Explicador de Matéria Programável

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="84" alt="logo">

**Uma pilha de peças espertas vira uma ponte — conte módulos, energia e minutos.**

## O que faz

Um explicador de materiais que mudam de forma e matéria enxame. Escolha a forma-alvo (cubo, ponte, esfera, garra, torre), número de módulos, tamanho do módulo, energia armazenada e modo de controle; ele estima módulos necessários, taxa de preenchimento, passos de transformação, tempo com paralelismo, energia necessária versus armazenada, complexidade de coordenação e uma nota de viabilidade com motivos claros. A demo transforma quatro cenários fixos.

## Demo determinística (dados fictícios fixos, data de referência 2026-12-18)

```sh
./bin/ara2096 demo
./bin/ara2096 explain exemplo/cenarios.json
./bin/ara2096 grafico assets/grafico.svg   # TypeScript: ./bin/ara2096 grafico > assets/grafico.svg
./bin/ara2096 --version
```

Exemplo input (`exemplo/cenarios.json` is a JSON array; a single object also works on the API):

```json
{"shape":"bridge","modules":140,"moduleMm":20,"energyWh":6,"control":"central"}
```

## Print

![print](assets/print.png)

## Gráfico (gerado pelo próprio código)

![grafico](assets/grafico.svg)

## Como rodar

```sh
make check     # tests + deterministic chart diff + demo + example
make serve     # http://127.0.0.1:20960
```

Interface: dark premium dashboard, **morphing tile grid**, accent `#fb923c`. Full UI in English / Português / Español with a visible selector, saved preference (localStorage), English by default.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara2096","porta":20960}`
- `GET /api/demo` → deterministic demo JSON
- `POST /api/explain` → JSON body like the example above; returns the computed result with score, grade and recommendation codes.

## Testes

```sh
make test
```

Tests cover the core math, edge cases, the HTTP API, and the three languages (same i18n keys in EN/PT/ES, selector + localStorage, the three READMEs linked).

## Privacidade

Local primeiro: escuta só em `127.0.0.1:20960`, sem rede externa, sem CDN, sem telemetria, só biblioteca padrão, zero dependências. Suas entradas nunca saem desta máquina.

## Limites honestos

Limite honesto: matéria programável nessa escala é pesquisa, não produto. Os números são estimativas didáticas de ordem de grandeza (complexidade fixa por forma), não garantias de engenharia para nenhum enxame robótico real.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
