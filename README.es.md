<p align="center"><img src="assets/logo.svg" width="110" alt="ARA 1008 logo"></p>

# ARA 1008 — Guardián de Bosques

[English](README.md) · [Português](README.pt-BR.md) · [**Español**](README.es.md)

![demo](assets/demo.gif)

> Mira qué fragmento de bosque te necesita primero: incendio, sequía, plagas y deforestación en una matriz de riesgos.

ARA 1008 puntúa cuatro riesgos forestales (0–100) para cada fragmento que vigilas, a partir de lecturas de campo que aportas: humedad del suelo, días sin lluvia, temperatura, viento, focos de calor, cobertura de copa, incidencia de plagas y presión de invasión. Cada índice es una fórmula simple y auditable, y cada fragmento recibe un plan de prevención concreto. Funciona por completo en tu máquina: sin satélites, sin nube, sin telemetría.

## Qué hace

- **Matriz de riesgos** — incendio, sequía, plagas y deforestación por fragmento, con semáforos verde/ámbar/rojo.
- **Plan de prevención** — acciones concretas por fragmento (cortafuegos, patrullas, trampas, patrulla de bordes…) guiadas por los índices.
- **Simulador de campo** — mueve humedad del suelo, días secos y viento y mira cómo se mueve el riesgo general antes de que cambie el tiempo.
- **Interfaz trilingüe** — inglés (predeterminado), portugués y español, con la elección guardada en tu navegador.
- **API local + CLI** — evalúa tus fragmentos desde un archivo JSON o `POST /api/assess`.

## Demostración

```console
$ ./bin/ara1008 demo
ARA 1008 — Forest Guardian · demo (fictional readings, 2026-12-17)
Serra Alta              420 ha  fire  87.4  drought  67.4  pests  30.6  deforestation  61.7  overall  65.6  [amber]
    - Open/maintain firebreaks around the fragment
    - Round-the-clock fire patrol while risk stays red
    - ...
```

<p align="center"><img src="assets/print.png" width="820" alt="Guardián de Bosques screenshot"></p>

<p align="center"><img src="assets/grafico.svg" width="720" alt="Gráfico de riesgos generado por el propio código"></p>

## Cómo ejecutarlo

```console
./bin/ara1008 demo                              # lecturas ficticias de la demo
./bin/ara1008 assess exemplo/fragmentos.json    # tus fragmentos (JSON)
./bin/ara1008 grafico assets/grafico.svg        # regenera el gráfico
./bin/ara1008 serve                             # http://127.0.0.1:10080
make check                                       # pruebas + diff del gráfico
```

Requiere Go 1.22+ (solo biblioteca estándar, cero dependencias). El servidor escucha solo en `127.0.0.1:10080`.

## API

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1008","porta":10080}` |
| `GET /api/demo` | Evaluaciones de los fragmentos ficticios de la demo |
| `POST /api/assess` | `{"fragments":[...]}` → índices, nivel y plan de prevención por fragmento |

## Pruebas

```console
make check
```

Las pruebas en Go cubren límites de los índices, planificación de riesgo rojo, demo/gráfico deterministas, la API HTTP, y que los diccionarios EN/PT/ES tienen las mismas claves y los tres README se enlazan entre sí.

## Privacidad

Local y privado por diseño: las lecturas nunca salen de tu máquina, no hay peticiones externas, CDNs ni telemetría, y el servidor solo escucha en `127.0.0.1`.

## Límites honestos

Los índices son fórmulas simples de campo a partir de las lecturas que **tú** aportas: datos malos, resultados malos. Esta herramienta **no** sustituye a los organismos oficiales de incendios, medio ambiente o defensa civil, la monitorización de fuego por satélite ni el criterio de un ingeniero forestal. En una emergencia, llama primero a los servicios de emergencia locales.

## Licencia

MIT © 2026 allyxzs — úsalo, haz un fork, protege un bosque con él.
