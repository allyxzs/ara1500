# ARA 1500 — Consumer Rights Translator

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1500 logo">

> Your consumer rights in plain words — deadlines, refunds and next steps.

⚖️ **Honest disclaimer:** educational information only, in plain language. This does **not** replace a lawyer, public defender, Procon, or official court guidance, and it is not legal advice for your specific case. Laws and deadlines change and depend on facts and jurisdiction — confirm with a qualified professional or official source before acting.

## What it does

A local translator desk for Brazilian consumer situations (CDC): online purchase regret, defective products, repair delays, undue charges and service failures. It maps your facts to the classic deadlines (7 / 30 / 90 days), says whether the window is still open, and drafts a polite, firm message you can send to the seller — in English, Portuguese or Spanish.

### Highlights

- Situation → likely rule, deadline window and days left
- Ready-to-send message to the seller in EN/PT/ES
- Evidence checklist (receipt, protocol, photos)

## Demo (deterministic, fictional data, reference date 2026-12-18)

```console
$ ./bin/ara1500 demo
ARA 1500 — Consumer Rights Translator (demo, 2026-12-18)
- online_regret: window OPEN, 4 of 7 days left -> full refund incl. shipping
...
```

![screenshot](assets/print.png)

![chart](assets/grafico.svg)

## Run it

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

## Local API

| Route | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1500","porta":15000}` |
| `GET /api/demo` | deterministic demo result as JSON |
| `POST /api/explain` | your JSON case (see `exemplo/caso.json`) → plain-language result |

## Tests

```console
make check   # tests (incl. EN/PT/ES i18n + README links) + chart diff + demo + example
```

## Privacy

Local-first and private: no account, no telemetry, no CDN, no external network.
Your case data never leaves this machine.

## Honest limits

⚖️ **Honest disclaimer:** educational information only, in plain language. This does **not** replace a lawyer, public defender, Procon, or official court guidance, and it is not legal advice for your specific case. Laws and deadlines change and depend on facts and jurisdiction — confirm with a qualified professional or official source before acting.

Deadlines shown are the classic CDC reference windows; hidden defects, essential products, guarantees and court practice can change them. Amounts are illustrative.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
