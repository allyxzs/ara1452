# ARA 1452 · Laboratório dos Anéis de Saturno

[English](README.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Incline os anéis, veja-os abrir, fechar e sumir de perfil.

## O que faz

Os anéis de Saturno são uma lição de geometria num relógio de 29 anos: bem abertos, depois de perfil e sumidos, depois abertos para o outro lado. Este laboratório calcula o ângulo de abertura dos anéis para qualquer data, a elipse aparente e os tamanhos angulares de anéis e disco na distância escolhida, e quando caem o próximo perfil e a maior abertura.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (determinística, offline)

```console
$ ./bin/ara1452 demo
ARA 1452 · Saturn Rings Lab — 2026-12-18
  tilt 9.55° · ellipse 0.17 · rings 41.91 arcsec · disc 18.47 arcsec
  next edge-on 2040.0 · next widest 2032.6 · opening
```

## Como rodar

Zero dependências, só biblioteca padrão. O servidor escuta só em `127.0.0.1` — nada sai da sua máquina. A interface web é trilíngue (EN padrão, PT, ES) com preferência de idioma salva.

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

## Testes

`make check` runs the full suite (core math, trilingual UI key parity across EN/PT/ES, README links, server health), regenerates `assets/grafico.svg` and diffs it byte for byte.

## Privacidade

Local por desenho: sem contas, sem telemetria, sem requisições externas, sem CDN. Suas entradas nunca saem deste computador.

## Limites honestos

Ângulo de abertura só da inclinação axial e do período orbital de Saturno — o valor real oscila um pouco com a posição da Terra. Modelo de planejamento, não efeméride.

## Licença

MIT © 2026 allyxzs. Parte da família ARA de agentes locais e privados.
