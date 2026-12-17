<p align="center"><img src="assets/logo.svg" width="110" alt="ARA 1008 logo"></p>

# ARA 1008 — Guardião de Florestas

[English](README.md) · [**Português**](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

> Veja qual fragmento de floresta precisa de você primeiro — incêndio, seca, pragas e desmate numa matriz de riscos.

O ARA 1008 pontua quatro riscos florestais (0–100) para cada fragmento que você acompanha, a partir de leituras de campo que você informa: umidade do solo, dias sem chuva, temperatura, vento, focos de calor, cobertura de copa, incidência de pragas e pressão de invasão. Cada índice é uma fórmula simples e auditável, e cada fragmento ganha um plano de prevenção concreto. Roda totalmente na sua máquina — sem satélite, sem nuvem, sem telemetria.

## O que faz

- **Matriz de riscos** — incêndio, seca, pragas e desmate por fragmento, com semáforos verde/amarelo/vermelho.
- **Plano de prevenção** — ações concretas por fragmento (aceiros, patrulhas, armadilhas, patrulha de borda…) guiadas pelos índices.
- **Simulador de campo** — arraste umidade do solo, dias secos e vento e veja o risco geral se mover antes do tempo virar.
- **Interface trilíngue** — inglês (padrão), português e espanhol, com a escolha salva no navegador.
- **API local + CLI** — avalie seus fragmentos por arquivo JSON ou `POST /api/assess`.

## Demonstração

```console
$ ./bin/ara1008 demo
ARA 1008 — Forest Guardian · demo (fictional readings, 2026-12-17)
Serra Alta              420 ha  fire  87.4  drought  67.4  pests  30.6  deforestation  61.7  overall  65.6  [amber]
    - Open/maintain firebreaks around the fragment
    - Round-the-clock fire patrol while risk stays red
    - ...
```

<p align="center"><img src="assets/print.png" width="820" alt="Guardião de Florestas screenshot"></p>

<p align="center"><img src="assets/grafico.svg" width="720" alt="Gráfico de riscos gerado pelo próprio código"></p>

## Como rodar

```console
./bin/ara1008 demo                              # leituras fictícias da demo
./bin/ara1008 assess exemplo/fragmentos.json    # seus fragmentos (JSON)
./bin/ara1008 grafico assets/grafico.svg        # regenera o gráfico
./bin/ara1008 serve                             # http://127.0.0.1:10080
make check                                       # testes + diff do gráfico
```

Requer Go 1.22+ (só biblioteca padrão, zero dependências). O servidor escuta só em `127.0.0.1:10080`.

## API

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1008","porta":10080}` |
| `GET /api/demo` | Avaliações dos fragmentos fictícios da demo |
| `POST /api/assess` | `{"fragments":[...]}` → índices, nível e plano de prevenção por fragmento |

## Testes

```console
make check
```

Os testes em Go cobrem limites dos índices, planejamento de risco vermelho, demo/gráfico determinísticos, a API HTTP, e que os dicionários EN/PT/ES têm as mesmas chaves e os três READMEs se linkam.

## Privacidade

Local e privado por desenho: as leituras nunca saem da sua máquina, não há requisições externas, CDNs nem telemetria, e o servidor escuta só em `127.0.0.1`.

## Limites honestos

Os índices são fórmulas simples de campo a partir das leituras que **você** informa — dado ruim entra, resultado ruim sai. Esta ferramenta **não** substitui órgãos oficiais de incêndio, meio ambiente ou defesa civil, monitoramento de fogo por satélite, nem o julgamento de um engenheiro florestal. Em emergência, ligue primeiro para os serviços de emergência locais.

## Licença

MIT © 2026 allyxzs — use, faça fork, proteja uma floresta com ele.
