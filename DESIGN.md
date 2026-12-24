---
name: MusicDock
description: Player de música com a capa em destaque
colors:
  dark-surface: "#090909"
  dark-panel: "#171717"
  dark-ink: "#f8f7f6"
  dark-accent: "#ff853e"
  light-surface: "#f5f2ef"
  light-panel: "#ffffff"
  light-ink: "#24201d"
  light-accent: "#a83c0a"
typography:
  interface:
    fontFamily: "Segoe UI, system-ui, sans-serif"
  track-title:
    fontSize: "20px"
    fontWeight: 700
    lineHeight: 1.16
rounded:
  artwork: "26px"
  panel: "26px"
  control: "14px"
spacing:
  compact: "8px"
  standard: "16px"
components:
  player-panel:
    backgroundColor: "{colors.dark-panel}"
    rounded: "{rounded.panel}"
  search-shortcut:
    backgroundColor: "{colors.dark-panel}"
    rounded: "{rounded.control}"
    height: "40px"
---

## Overview

A capa da faixa é o foco visual. No celular ela ocupa a área principal e o painel de reprodução fica logo abaixo; na janela compacta de desktop os dois aparecem lado a lado. A busca e a navegação permanecem acessíveis.

## Colors

Preto e grafite formam o tema escuro, com laranja para progresso e estados ativos. O tema claro usa superfícies neutras e um laranja mais escuro para manter a leitura.

## Typography

Use a pilha de fontes de interface do sistema. O nome da faixa é o texto de maior destaque; tempos de reprodução usam algarismos tabulares.

## Layout

Em retrato, a capa ocupa o espaço disponível acima do painel arredondado. Em janelas baixas, use uma composição em duas colunas. As listas rolam dentro da área de conteúdo e a navegação principal continua visível.

## Shapes

Capas e painel de reprodução usam cantos arredondados. Controles de reprodução usam formas circulares ou de cápsula.

## Components

**Busca.** O atalho inicial abre e focaliza a busca.

**Reprodução.** Título, progresso e controles ficam agrupados em um painel. A capa usa a imagem real da faixa, quando disponível.

**Navegação.** Cinco destinos com ícone e nome distinguem o destino selecionado.

## Do's and Don'ts

- Preserve estados de foco, carregamento, erro e desativação nos dois temas.
- Não apresente imagem ou texto de uma faixa fictícia como conteúdo real.
- Adapte controles próprios do desktop à plataforma móvel.
