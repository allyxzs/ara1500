# ARA 1500 — Tradutor Jurídico · Direitos do Consumidor

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1500 logo">

> Seus direitos do consumidor em palavras simples — prazos, reembolsos e próximos passos.

⚖️ **Ressalva honesta:** informação educativa em linguagem simples. Isto **não** substitui advogado, defensoria pública, Procon ou orientação oficial do tribunal, e não é aconselhamento jurídico para o seu caso concreto. Leis e prazos mudam e dependem dos fatos e da jurisdição — confirme com profissional qualificado ou fonte oficial antes de agir.

## O que faz

Uma mesa tradutora local para situações de consumo no Brasil (CDC): arrependimento em compra online, produto com defeito, demora no reparo, cobrança indevida e falha de serviço. Mapeia seus fatos para os prazos clássicos (7 / 30 / 90 dias), diz se a janela ainda está aberta e rascunha uma mensagem educada e firme para enviar ao vendedor — em inglês, português ou espanhol.

### Destaques

- Situação → regra provável, janela de prazo e dias restantes
- Mensagem pronta para o vendedor em EN/PT/ES
- Checklist de provas (nota, protocolo, fotos)

## Demo (determinística, dados fictícios, data de referência 2026-12-18)

```console
$ ./bin/ara1500 demo
ARA 1500 — Tradutor Jurídico · Direitos do Consumidor (demo, 2026-12-18)
- online_regret: janela ABERTA, restam 4 de 7 dias -> reembolso total com frete
...
```

![screenshot](assets/print.png)

![chart](assets/grafico.svg)

## Como rodar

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

## Testes

```console
make check   # tests (incl. EN/PT/ES i18n + README links) + chart diff + demo + example
```

## Privacidade

Local-first and private: no account, no telemetry, no CDN, no external network.
Your case data never leaves this machine.

## Limites honestos

⚖️ **Ressalva honesta:** informação educativa em linguagem simples. Isto **não** substitui advogado, defensoria pública, Procon ou orientação oficial do tribunal, e não é aconselhamento jurídico para o seu caso concreto. Leis e prazos mudam e dependem dos fatos e da jurisdição — confirme com profissional qualificado ou fonte oficial antes de agir.

Os prazos exibidos são as janelas clássicas de referência do CDC; defeito oculto, produto essencial, garantias e prática dos tribunais podem alterá-los. Valores são ilustrativos.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
