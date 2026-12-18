# ARA 1452 · Saturn Rings Lab

[Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Tilt the rings, watch them open, close and vanish edge-on.

## What it does

Saturn's rings are a geometry lesson that runs on a 29-year clock: wide open, then edge-on and gone, then open the other way. This lab computes the ring opening angle for any date, the apparent ellipse and angular sizes of rings and disc at your chosen distance, and when the next edge-on crossing and widest opening fall.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (deterministic, offline)

```console
$ ./bin/ara1452 demo
ARA 1452 · Saturn Rings Lab — 2026-12-18
  tilt 9.55° · ellipse 0.17 · rings 41.91 arcsec · disc 18.47 arcsec
  next edge-on 2040.0 · next widest 2032.6 · opening
```

## Run it

Zero dependencies, standard library only. The server binds to `127.0.0.1` only — nothing leaves your machine. The web UI is trilingual (EN default, PT, ES) with a saved language preference.

```bash
./bin/ara1452 demo                 # deterministic offline demo
./bin/ara1452 rings exemplo/anel.json
./bin/ara1452 grafico assets/grafico.svg
./bin/ara1452 serve                # http://127.0.0.1:14520
make check                        # tests + chart diff + demo + example
```

## Local API

- `GET /api/health` → `{"ok":true,"agente":"ara1452","porta":14520}`
- `GET /api/demo` → demo result as JSON
- `POST /api/rings` → JSON body like `exemplo/anel.json`, result as JSON

## Tests

`make check` runs the full suite (core math, trilingual UI key parity across EN/PT/ES, README links, server health), regenerates `assets/grafico.svg` and diffs it byte for byte.

## Privacy

Local-first by design: no accounts, no telemetry, no external requests, no CDN. Your inputs never leave this computer.

## Honest limits

Opening angle from Saturn's axial tilt and orbital period only — the real value wobbles a little with Earth's own position. A planning model, not an ephemeris.

## License

MIT © 2026 allyxzs. Part of the ARA family of local, private agents.
