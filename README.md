# ARA 1468 — Backyard Astronomy Club

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Chairs in a circle, scopes assigned, targets queued.

A star-party planner for astronomy clubs: list members, telescopes and target objects (magnitude, altitude, best time), and it assigns scopes to targets, seats the lawn-chair circle, builds a timed observing queue that respects altitude windows, and flags targets too faint for the smallest scope. The hero is the club lawn-chair circle under a lime-green sky.

![print](assets/print.png)

![chart](assets/grafico.svg)

## Run

```sh
make demo
make serve   # http://127.0.0.1:14680
./bin/ara1468 plan exemplo/session.json
./bin/ara1468 grafico assets/grafico.svg
./bin/ara1468 --version
```

The web interface is complete in English (default), Portuguese and Spanish, with a visible EN/PT/ES selector and the preference saved in `localStorage`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1468","porta":14680}`
- `GET /api/demo` → deterministic offline demo JSON
- `POST /api/plan` → same analysis as the CLI, JSON in/out

## Example

Input: `exemplo/session.json`. Demo headline: `5 targets · 4 scopes`.

## Tests

```sh
make check
```

Tests cover the core logic, the three interface languages (same i18n keys in EN/PT/ES), the three READMEs and the deterministic chart.

## Privacy & honest limits

Local-first and private: binds only `127.0.0.1:14680`, standard library only, zero dependencies, no cloud, no telemetry, no external network. This is a planning aid, not professional advice; verify real-world details (careers, child safety, observing conditions, venues) with qualified people and official sources.

## License

MIT © 2026 allyxzs
