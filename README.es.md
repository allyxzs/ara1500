# ARA 1500 — Traductor Jurídico · Derechos del Consumidor

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1500 logo">

> Sus derechos del consumidor en palabras sencillas — plazos, reembolsos y próximos pasos.

⚖️ **Aviso honesto:** información educativa en lenguaje sencillo. Esto **no** sustituye a un abogado, defensor público, organismo de consumo ni orientación oficial del tribunal, y no es asesoramiento jurídico para su caso concreto. Las leyes y plazos cambian y dependen de los hechos y la jurisdicción — confirme con un profesional calificado o fuente oficial antes de actuar.

## Qué hace

Un escritorio traductor local para situaciones de consumo en Brasil (CDC): arrepentimiento en compra en línea, producto defectuoso, demora en reparación, cobro indebido y falla de servicio. Relaciona sus hechos con los plazos clásicos (7 / 30 / 90 días), dice si la ventana sigue abierta y redacta un mensaje amable y firme para el vendedor — en inglés, portugués o español.

### Destacados

- Situación → regla probable, ventana de plazo y días restantes
- Mensaje listo para el vendedor en EN/PT/ES
- Lista de pruebas (recibo, protocolo, fotos)

## Demo (determinista, datos ficticios, fecha de referencia 2026-12-18)

```console
$ ./bin/ara1500 demo
ARA 1500 — Traductor Jurídico · Derechos del Consumidor (demo, 2026-12-18)
- online_regret: ventana ABIERTA, quedan 4 de 7 días -> reembolso total con envío
...
```

![screenshot](assets/print.png)

![chart](assets/grafico.svg)

## Cómo ejecutarlo

Go, standard library only, zero dependencies. The server binds **127.0.0.1:15000** only.

```console
./bin/ara1500 demo
./bin/ara1500 explain exemplo/caso.json
./bin/ara1500 grafico assets/grafico.svg
./bin/ara1500 serve          # http://127.0.0.1:15000/
./bin/ara1500 --version
```

The web interface is fully trilingual (EN/PT/ES selector, preference saved in
`localStorage`, English by default). CLI accepts `--lang en|pt|es` for titles.

## API local

| Route | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1500","porta":15000}` |
| `GET /api/demo` | deterministic demo result as JSON |
| `POST /api/explain` | your JSON case (see `exemplo/caso.json`) → plain-language result |

## Pruebas

```console
make check   # tests (incl. EN/PT/ES i18n + README links) + chart diff + demo + example
```

## Privacidad

Local-first and private: no account, no telemetry, no CDN, no external network.
Your case data never leaves this machine.

## Límites honestos

⚖️ **Aviso honesto:** información educativa en lenguaje sencillo. Esto **no** sustituye a un abogado, defensor público, organismo de consumo ni orientación oficial del tribunal, y no es asesoramiento jurídico para su caso concreto. Las leyes y plazos cambian y dependen de los hechos y la jurisdicción — confirme con un profesional calificado o fuente oficial antes de actuar.

Los plazos mostrados son las ventanas clásicas de referencia del CDC; defectos ocultos, productos esenciales, garantías y práctica judicial pueden cambiarlos. Los montos son ilustrativos.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
