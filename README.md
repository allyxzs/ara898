<p align="center">
  <img src="assets/logo.svg" width="170" alt="Planta de galeria com duas salas, obras numeradas e percurso tracejado vermelho">
</p>

<h1 align="center">ARA 898 — Curadoria de Exposições</h1>

<p align="center"><em>A mostra inteira cabe numa planta — e a planta mora na sua máquina.</em></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="Percurso da mostra Maré de Papel acendendo obra a obra na planta da galeria">
</p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Planta da galeria com três salas, obras numeradas, narrativa e medidor de fluxo">
</p>

O **Curadoria de Exposições** monta mostras com narrativa e percurso
**100% na sua máquina**: recebe a lista de obras (sala, parede, posição,
largura, tema), numera a ordem de visita, desenha a **planta da galeria**
com as obras encostadas nas paredes, escreve ou confere os **textos de
parede**, estima tempo de visita e metragem linear e calcula o **fluxo
de visitantes** com a sala-gargalo — tudo com a biblioteca padrão do Go,
sem dependência, sem nuvem, sem conta, sem telemetria.

É o agente **898** da família ARA, na leva **8xx Criação & Mídia**,
fechando a galeria antes da Central Suprema Criativa (899).

## A mostra de demonstração

`./bin/ara898 demo` analisa a exposição fictícia fixa **Maré de Papel**
(12 obras, 3 salas, referência 2026-12-16). Saída real, sempre a mesma:

```text
Mostra: Maré de Papel (curadoria de Equipe ARA (fictícia), referência 2026-12-16)
Obras: 12 em 3 salas · parede linear: 28,3 m · visita estimada: 38,4 min
Narrativa: origem → trabalho → viagem → memória → horizonte → retorno
Fluxo: 110 visitantes/hora de 130 de capacidade (84,6%) · gargalo: Travessia

Percurso:
  1. [Origens · parede A] Primeira Maré — Lia Prado (2019) · origem · texto ok (45 palavras)
  2. [Origens · parede A] Mapa de Sal — Rui Tavares (2020) · origem · texto ok (46 palavras)
  3. [Origens · parede B] Rede de Papel — Ana Serra (2021) · trabalho · texto ok (46 palavras)
  4. [Origens · parede B] Cais Vazio — João Maré (2018) · trabalho · texto ok (45 palavras)
  5. [Travessia · parede A] Travessia I — Lia Prado (2022) · viagem · texto ok (45 palavras)
  6. [Travessia · parede A] Vento de Proa — Marta Luz (2022) · viagem · texto ok (46 palavras)
  7. [Travessia · parede B] Diário de Bordo — Rui Tavares (2023) · memória · texto ok (23 palavras)
  8. [Travessia · parede B] Farol Apagado — Ana Serra (2023) · memória · texto ok (45 palavras)
  9. [Horizonte · parede A] Horizonte Partido — João Maré (2024) · horizonte · texto ok (45 palavras)
 10. [Horizonte · parede A] Maré Cheia — Marta Luz (2024) · horizonte · texto ok (45 palavras)
 11. [Horizonte · parede B] Carta ao Futuro — Lia Prado (2025) · retorno · texto ok (46 palavras)
 12. [Horizonte · parede B] Porto de Papel — Equipe ARA (2025) · retorno · texto ok (46 palavras)

Salas:
 - Origens: 4 obras, 8,7 m de parede, capacidade 160/hora
 - Travessia: 4 obras, 7,7 m de parede, capacidade 130/hora
 - Horizonte: 4 obras, 10,7 m de parede, capacidade 180/hora

Sem alertas: percurso, textos e fluxo em equilíbrio.
```

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Planta SVG gerada pelo próprio código: salas, obras numeradas, percurso tracejado e fluxo">
</p>

## O que ele confere

- **Percurso numerado** por sala → parede → posição, com a sequência de
  temas que forma a narrativa da mostra.
- **Parede linear** com respiro de 0,6 m entre obras vizinhas, comparada
  à parede útil de cada sala.
- **Textos de parede**: sugere um texto quando a obra não traz o seu e
  marca como curto/longo fora da faixa de 18–55 palavras.
- **Fluxo de visitantes**: capacidade confortável de ~2 visitantes/hora
  por m², sala-gargalo e alerta de entrada escalonada acima de 85%.
- **Planta SVG** determinística (byte a byte) gerada pelo próprio código.

## Como rodar

Requer Go 1.22+. Sem instalar nada além disso:

```sh
./bin/ara898 demo                              # mostra de demonstração
./bin/ara898 analisar exemplo/mostra-demo.json # a sua mostra (JSON)
./bin/ara898 percurso exemplo/mostra-demo.json # ordem numerada em JSON
./bin/ara898 grafico assets/grafico.svg        # planta SVG da demo
./bin/ara898 serve                             # planta interativa
```

A planta interativa abre em <http://127.0.0.1:8980>: papel milimetrado,
paredes grossas, obras numeradas clicáveis com a cartela (texto de
parede) ao lado, medidor de fluxo e caixa para analisar a sua mostra em
JSON sem sair da página.

O formato da mostra está em `exemplo/mostra-demo.json`: título, curadoria,
data de referência, visitantes/hora, salas (número, nome, área, parede
útil) e obras (id, título, artista, ano, sala, parede, posição, largura
em metros, tema e texto de parede opcional).

## API local (JSON)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara898","porta":8980}` |
| `GET /api/demo` | análise completa da mostra de demonstração |
| `POST /api/analisar` | análise da mostra enviada em JSON |

## Testes

```sh
make check   # vet + testes + gráfico com diff + demo + exemplo
```

8 testes cobrem a análise da demo (percurso, narrativa, gargalo, fluxo),
textos de parede, alerta de fluxo alto, validações, planta e demo
determinísticas e o servidor (health, demo, página, POST e JSON inválido).

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1:8980`,
nada sai da máquina, sem CDN, sem telemetria, sem conta. A lista de obras
da sua mostra é sua — o agente só desenha a planta.

## Licença

MIT © 2026 allyxzs. Veja `LICENSE`.
