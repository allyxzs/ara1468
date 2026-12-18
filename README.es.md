# ARA 1468 — Backyard Astronomy Club

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Sillas en círculo, telescopios asignados, objetivos en fila.

Un planificador de fiestas de estrellas para clubes de astronomía: enumera miembros, telescopios y objetos objetivo (magnitud, altitud, mejor hora) y asigna telescopios, organiza el círculo de sillas, crea una cola cronometrada que respeta las ventanas de altitud y marca los objetivos demasiado débiles para el telescopio más pequeño.

![captura](assets/print.png)

![gráfico](assets/grafico.svg)

## Cómo ejecutar

```sh
make demo
make serve   # http://127.0.0.1:14680
./bin/ara1468 plan exemplo/session.json
./bin/ara1468 grafico assets/grafico.svg
./bin/ara1468 --version
```

La interfaz web está completa en inglés (predeterminado), portugués y español, con selector EN/PT/ES visible y preferencia guardada en `localStorage`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1468","porta":14680}`
- `GET /api/demo` → JSON de la demostración determinista sin conexión
- `POST /api/plan` → mismo análisis que la CLI, JSON de entrada/salida

## Ejemplo

Entrada: `exemplo/session.json`. Resultado principal de la demostración: `5 targets · 4 scopes`.

## Pruebas

```sh
make check
```

Las pruebas cubren el núcleo, los tres idiomas de la interfaz (mismas claves i18n en EN/PT/ES), los tres README y el gráfico determinista.

## Privacidad y límites honestos

Local y privado: escucha solo en `127.0.0.1:14680`, solo biblioteca estándar, cero dependencias, sin nube, sin telemetría, sin red externa. Es una ayuda de planificación, no asesoramiento profesional; verifica los detalles del mundo real (carreras, seguridad infantil, condiciones de observación, lugares) con personas cualificadas y fuentes oficiales.

## Licencia

MIT © 2026 allyxzs
