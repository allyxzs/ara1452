# ARA 1452 · Laboratorio de los Anillos de Saturno

[English](README.md) · [Português](README.pt-BR.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Inclina los anillos, míralos abrirse, cerrarse y desaparecer de perfil.

## Qué hace

Los anillos de Saturno son una lección de geometría en un reloj de 29 años: bien abiertos, luego de perfil e invisibles, luego abiertos hacia el otro lado. Este laboratorio calcula el ángulo de apertura de los anillos para cualquier fecha, la elipse aparente y los tamaños angulares de anillos y disco a la distancia elegida, y cuándo caen el próximo perfil y la mayor apertura.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (determinista, sin conexión)

```console
$ ./bin/ara1452 demo
ARA 1452 · Saturn Rings Lab — 2026-12-18
  tilt 9.55° · ellipse 0.17 · rings 41.91 arcsec · disc 18.47 arcsec
  next edge-on 2040.0 · next widest 2032.6 · opening
```

## Cómo ejecutarlo

Cero dependencias, solo biblioteca estándar. El servidor escucha solo en `127.0.0.1`: nada sale de tu máquina. La interfaz web es trilingüe (EN por defecto, PT, ES) con preferencia de idioma guardada.

```bash
./bin/ara1452 demo                 # deterministic offline demo
./bin/ara1452 rings exemplo/anel.json
./bin/ara1452 grafico assets/grafico.svg
./bin/ara1452 serve                # http://127.0.0.1:14520
make check                        # tests + chart diff + demo + example
```

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1452","porta":14520}`
- `GET /api/demo` → demo result as JSON
- `POST /api/rings` → JSON body like `exemplo/anel.json`, result as JSON

## Pruebas

`make check` runs the full suite (core math, trilingual UI key parity across EN/PT/ES, README links, server health), regenerates `assets/grafico.svg` and diffs it byte for byte.

## Privacidad

Local por diseño: sin cuentas, sin telemetría, sin peticiones externas, sin CDN. Tus datos nunca salen de esta computadora.

## Límites honestos

Ángulo de apertura solo de la inclinación axial y el período orbital de Saturno: el valor real oscila un poco con la posición de la Tierra. Modelo de planificación, no una efeméride.

## Licencia

MIT © 2026 allyxzs. Parte de la familia ARA de agentes locales y privados.
