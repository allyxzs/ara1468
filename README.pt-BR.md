# ARA 1468 — Backyard Astronomy Club

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Cadeiras em círculo, telescópios distribuídos, alvos na fila.

Um planejador de star parties para clubes de astronomia: liste membros, telescópios e objetos-alvo (magnitude, altura, melhor horário) e ele distribui telescópios, organiza o círculo de cadeiras, monta uma fila cronometrada respeitando janelas de altura e sinaliza alvos fracos demais para o menor telescópio.

![print](assets/print.png)

![gráfico](assets/grafico.svg)

## Como rodar

```sh
make demo
make serve   # http://127.0.0.1:14680
./bin/ara1468 plan exemplo/session.json
./bin/ara1468 grafico assets/grafico.svg
./bin/ara1468 --version
```

A interface web é completa em inglês (padrão), português e espanhol, com seletor EN/PT/ES visível e preferência salva em `localStorage`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1468","porta":14680}`
- `GET /api/demo` → JSON da demonstração offline determinística
- `POST /api/plan` → mesma análise da CLI, JSON de entrada/saída

## Exemplo

Entrada: `exemplo/session.json`. Resultado principal da demonstração: `5 targets · 4 scopes`.

## Testes

```sh
make check
```

Os testes cobrem o núcleo, os três idiomas da interface (mesmas chaves i18n em EN/PT/ES), os três READMEs e o gráfico determinístico.

## Privacidade e limites honestos

Local e privado: escuta só em `127.0.0.1:14680`, só biblioteca padrão, zero dependências, sem nuvem, sem telemetria, sem rede externa. É uma ajuda de planejamento, não aconselhamento profissional; confira detalhes do mundo real (carreiras, segurança de crianças, condições de observação, locais) com pessoas qualificadas e fontes oficiais.

## Licença

MIT © 2026 allyxzs
