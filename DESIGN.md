---
name: Pauta
description: Quadro de ideias em grafite escuro, com painéis encostados e linhas densas, em que a cor diz o projeto.
colors:
  ground: "#16181a"
  raised: "#1e2225"
  control: "#282d31"
  lifted: "#30363b"
  seam: "#33383d"
  stroke: "#6f7a82"
  text: "#e3e6e8"
  muted: "#a3acb3"
  receded: "#8b959d"
  action: "#7fd1b9"
  action-hover: "#9adfcb"
  on-action: "#10201b"
  danger: "#f28b82"
  on-danger: "#2a0f0c"
  project-1: "#e6a96b"
  project-2: "#7fd1b9"
  project-3: "#86b6f5"
  project-4: "#b79cf2"
  project-5: "#e58fb1"
  project-6: "#d9cf7a"
  project-7: "#9ccc7c"
  project-8: "#7cc7dc"
typography:
  display:
    fontFamily: "Hanken Grotesk, system-ui, sans-serif"
    fontSize: "1.625rem"
    fontWeight: 600
    lineHeight: 1.45
    letterSpacing: "-0.01em"
  headline:
    fontFamily: "Hanken Grotesk, system-ui, sans-serif"
    fontSize: "1.375rem"
    fontWeight: 600
    lineHeight: 1.3
    letterSpacing: "-0.01em"
  title:
    fontFamily: "Hanken Grotesk, system-ui, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: 1.35
  body:
    fontFamily: "Hanken Grotesk, system-ui, sans-serif"
    fontSize: "0.9375rem"
    fontWeight: 400
    lineHeight: 1.45
  body-strong:
    fontFamily: "Hanken Grotesk, system-ui, sans-serif"
    fontSize: "0.9375rem"
    fontWeight: 500
    lineHeight: 1.45
  label:
    fontFamily: "Hanken Grotesk, system-ui, sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 500
    lineHeight: 1.45
  code:
    fontFamily: "JetBrains Mono, ui-monospace, monospace"
    fontSize: "0.8125rem"
    fontWeight: 400
rounded:
  control: "3px"
spacing:
  "4": "4px"
  "6": "6px"
  "8": "8px"
  "10": "10px"
  "14": "14px"
  "16": "16px"
  "20": "20px"
components:
  button:
    textColor: "{colors.text}"
    typography: "{typography.body-strong}"
    rounded: "{rounded.control}"
    padding: "0 14px"
    height: "36px"
  button-hover:
    backgroundColor: "{colors.control}"
  button-active:
    backgroundColor: "{colors.seam}"
  button-disabled:
    backgroundColor: "{colors.control}"
    textColor: "{colors.muted}"
  button-primary:
    backgroundColor: "{colors.action}"
    textColor: "{colors.on-action}"
    rounded: "{rounded.control}"
    padding: "0 14px"
    height: "36px"
  button-primary-hover:
    backgroundColor: "{colors.action-hover}"
  button-quiet:
    textColor: "{colors.muted}"
    rounded: "{rounded.control}"
    padding: "0 14px"
    height: "36px"
  button-quiet-hover:
    backgroundColor: "{colors.control}"
    textColor: "{colors.text}"
  button-danger:
    textColor: "{colors.danger}"
    rounded: "{rounded.control}"
    padding: "0 14px"
    height: "36px"
  button-danger-hover:
    backgroundColor: "{colors.danger}"
    textColor: "{colors.on-danger}"
  project-filter-selected:
    backgroundColor: "{colors.control}"
    rounded: "{rounded.control}"
    padding: "0 14px"
    height: "36px"
  field:
    backgroundColor: "{colors.ground}"
    textColor: "{colors.text}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    padding: "7px 10px"
    height: "36px"
  idea-row:
    textColor: "{colors.text}"
    typography: "{typography.body-strong}"
    padding: "14px 20px"
  idea-row-hover:
    backgroundColor: "{colors.lifted}"
  segment-selected:
    backgroundColor: "{colors.lifted}"
    textColor: "{colors.text}"
    height: "34px"
---

# Design System: Pauta

## Overview

**Creative North Star: "Console de grafite"**

O Pauta parece um editor de código em tela cheia: painéis de altura inteira encostados uns nos outros, separados por emendas de um pixel, com linhas densas em vez de cartões soltos. A interface fica em grafite para que a cor tenha um trabalho só: dizer de qual projeto é cada ideia, como a cor de sintaxe diz o que é cada palavra.

O sistema existe apenas em modo escuro. Isso é um compromisso do usuário, e o código o declara no esquema de cores do documento e na cor do navegador. A densidade vem do uso: uma pessoa, no computador, várias vezes por dia. O texto fala direto, em português do Brasil, com frases curtas.

A assinatura é o foco de projeto. Focar acende as linhas daquele projeto e recua as outras, sem tirar nenhuma do lugar. O movimento segue a mesma contenção: painéis se abrem em um eixo só e as mudanças de estado duram entre 150ms e 220ms.

**Key Characteristics:**
- Só modo escuro, em quatro tons de grafite.
- Painéis encostados e emendas de 1px, sem sombra difusa.
- Oito cores de projeto, usadas no texto que nomeia o projeto.
- Verde-água preenchido na ação primária.
- Algarismos monoespaçados em códigos e contagens.
- Cantos quase retos (3px) nos controles.

## Colors

Uma paleta de grafite levemente azulado, com acentos dessaturados o bastante para conviver lado a lado em texto pequeno.

### Primary
- **Verde-água de ação** (action): preenche o botão primário e desenha tudo que responde à pessoa: anel de foco, cursor de texto, seleção, marca de onde a ideia vai cair, aba ativa no celular e confirmação de ideia anotada. Clareia ao passar o mouse (action-hover) e leva texto quase preto (on-action).

### Secondary
- **Cores de projeto** (project-1 a project-8): laranja, verde-água, azul, lilás, rosa, amarelo, verde e ciano. São atribuídas pela ordem do projeto no quadro e recomeçam depois do oitavo. Aparecem no nome do projeto na linha, no filtro da barra e no seletor de projeto.

### Tertiary
- **Coral de descarte** (danger): contorno e texto do botão de descartar e mensagens de erro. Só vira preenchimento, com texto escuro (on-danger), quando o botão recebe mouse ou foco.

### Neutral
- **Grafite de base** (ground): fundo da página, das colunas e dos campos.
- **Grafite erguido** (raised): coluna Fazendo, detalhe, formulário de nova ideia, avisos e linhas acesas pelo foco.
- **Grafite de controle** (control): fundo de botão sob o mouse, filtro selecionado, linha acesa dentro de Fazendo.
- **Grafite levantado** (lifted): linha sob o mouse, linha aberta e etapa selecionada.
- **Emenda** (seam): divisórias de 1px entre painéis e abaixo dos títulos de coluna. Entre linhas de ideia, a divisória usa o tom de controle, mais discreto.
- **Traço** (stroke): contorno de botões, campos e segmentos.
- **Texto** (text), **texto de apoio** (muted) e **texto recuado** (receded): conteúdo; rótulos, códigos e contagens; linhas fora do projeto em foco.

### Named Rules
**Regra da Sintaxe.** Cor de projeto entra como cor do nome do projeto, nunca como fundo, faixa ou borda de linha. O nome está sempre escrito: a cor acelera o reconhecimento, mas não o carrega sozinha.

**Regra do Preenchimento.** Verde-água preenchido é ação primária. O segundo projeto tem hoje o mesmo valor de cor, e o que separa os dois papéis é a forma: botão cheio de um lado, nome escrito do outro.

**Regra do Degrau.** Fazendo é a única coluna um tom acima da base. É assim que o que está em andamento aparece antes do resto.

## Typography

**Display Font:** Hanken Grotesk (com system-ui, sans-serif)
**Body Font:** Hanken Grotesk (com system-ui, sans-serif)
**Label/Mono Font:** JetBrains Mono (com ui-monospace, monospace)

**Character:** Uma grotesca só, em três pesos, faz toda a interface. A monoespaçada marca o que é dado do sistema: código da ideia, contagem e tecla de atalho.

### Hierarchy
- **Display** (600, 1.625rem, 1.45): nome do produto na barra.
- **Headline** (600, 1.375rem, 1.3): títulos das colunas.
- **Title** (600, 1.125rem, 1.35): título da ideia aberta, editável no detalhe.
- **Body** (400, 0.9375rem, 1.45): texto corrido, campos e avisos. Texto de coluna vazia para em 32ch.
- **Body forte** (500, 0.9375rem, 1.45): título da ideia na linha e rótulo de botão; o botão primário sobe para 600.
- **Label** (500, 0.8125rem): rótulos de campo e título da seção Descartadas, em caixa normal. O nome do projeto na linha usa o mesmo tamanho em peso 400.
- **Código** (400, 0.8125rem, JetBrains Mono): "#14", "4", "1 de 4". A tecla de atalho no botão usa 0.75rem.

### Named Rules
**Regra do Algarismo.** Código de ideia, contagem e tecla de atalho são monoespaçados. Palavra de interface é sempre Hanken Grotesk.

**Regra da Caixa Normal.** Rótulos e títulos usam só a primeira maiúscula, sem caixa alta e sem espaçamento aberto.

## Layout

A tela ocupa a altura toda da janela e a página não rola: cada coluna rola por conta própria, sob um título fixo. No topo fica uma barra de 64px com o nome, os projetos e, à direita, a ação primária. Abaixo, quatro colunas iguais sem espaço entre elas.

O recuo horizontal de 20px vale para barra, títulos, linhas, formulário e detalhe, e alinha tudo pela mesma margem esquerda de cada painel. Linhas têm 14px em cima e embaixo e 8px entre título e dados. Grupos pequenos usam 4px a 10px.

O detalhe da ideia abre à direita com 400px, e as colunas cedem espaço a ele. O formulário de nova ideia abre em faixa única entre a barra e o quadro, com o título como campo mais largo.

- **Até 1180px:** o detalhe se sobrepõe ao quadro em vez de estreitar as colunas.
- **Até 900px:** aparece uma coluna por vez, escolhida por abas com contagem; os projetos descem para uma segunda linha com rolagem horizontal; o formulário empilha; o detalhe ocupa a largura toda; botões, campos e segmentos sobem para 44px de altura; a tecla de atalho some.

### Named Rules
**Regra do Lugar Fixo.** Focar um projeto nunca reordena nem esconde linhas. Só a luz muda, e a contagem passa a dizer "1 de 4".

## Elevation & Depth

Não há sombra difusa. A profundidade vem de quatro tons de grafite: quanto mais perto da mão da pessoa, mais claro. As divisões são emendas de 1px. Quando o código usa sombra, ela é uma linha nítida, sem desfoque, que marca estado sem mexer no tamanho do elemento.

### Shadow Vocabulary
- **Contorno da linha aberta** (`box-shadow: inset 0 0 0 1px var(--stroke)`): a ideia que está no detalhe.
- **Contorno da etapa escolhida** (`box-shadow: 0 0 0 1px var(--text)`): o segmento selecionado.
- **Marca de fim da coluna** (`box-shadow: 0 2px 0 var(--action)`): a ideia arrastada vai para o fim.

### Named Rules
**Regra da Emenda.** Painéis se encostam e uma linha de 1px os separa. Um painel novo ganha emenda e tom, não margem e sombra.

## Shapes

Controles têm cantos quase retos (3px). Painéis, colunas, linhas, avisos e abas têm cantos retos, porque se encostam. Todo contorno tem 1px; o tracejado é reservado ao descarte. Linhas de 2px são sinais de interação: anel de foco, marca de soltar e aba ativa.

Ícones são traços de 1.5px com pontas redondas em uma grade de 16px, na cor do texto. São poucos: adicionar projeto, ideia com notas e a seta do seletor. O ícone do site repete a ideia do quadro com três barras nas cores dos três primeiros projetos.

## Components

### Buttons
- **Shape:** cantos quase retos (3px), 36px de altura e 14px nas laterais; 44px de altura até 900px.
- **Padrão:** transparente, com contorno no tom de traço. O fundo sobe um tom sob o mouse e mais um ao clicar.
- **Primário:** verde-água preenchido, texto quase preto em peso 600. Pode levar a tecla de atalho ao lado do rótulo.
- **Discreto:** sem contorno e em texto de apoio; ganha fundo e texto pleno sob o mouse ou quando ligado. Serve para Fechar, Descartadas e o botão de adicionar projeto, que é quadrado (36px).
- **Descartar:** contorno tracejado em coral. Sob mouse ou foco, o contorno fica contínuo e o fundo se preenche. Fica isolado no pé do detalhe, com 48px de respiro. Recuperar usa o botão padrão.
- **Desativado:** fundo no tom de controle, texto de apoio e contorno de emenda, sem transparência.
- **Focus:** anel verde-água de 2px, afastado 2px. As transições de cor duram 150ms.

### Chips
- **Style:** o filtro de projeto é um botão sem contorno visível, com o nome na cor do projeto. "Todos" usa a cor de texto.
- **State:** selecionado, ganha contorno na própria cor e fundo no tom de controle. Clicar de novo volta para Todos.

### Cards / Containers
- **Corner Style:** retos.
- **Background:** base nas colunas; um tom acima em Fazendo, no detalhe, no formulário e nos avisos.
- **Border:** emenda de 1px do lado que encosta.
- **Coluna vazia:** uma frase em texto de apoio que diz o que cabe ali ou como começar.
- **Aviso:** faixa de largura total com pelo menos 48px, ação discreta à direita. Erro muda só a cor do texto para coral.

### Inputs / Fields
- **Style:** fundo no grafite de base, contorno no tom de traço, 3px de raio, rótulo sempre visível acima. A exceção é o campo de nome do projeto, na barra, que usa o texto de exemplo e um nome acessível.
- **Hover / Focus:** o contorno clareia sob o mouse; no foco aparece o anel verde-água.
- **Seletor de projeto:** mostra o nome na cor do projeto escolhido.
- **Etapa:** quatro segmentos unidos por emendas. O escolhido sobe para o tom mais claro, com contorno na cor do texto e peso 600.

### Navigation
- **Barra:** nome, filtro de projetos, Descartadas (só quando existem) e Nova ideia.
- **Abas de etapa (até 900px):** quatro abas em texto de apoio com contagem. A ativa usa texto pleno e linha inferior verde-água de 2px. Somem enquanto o detalhe está aberto.

### Linha de ideia
O componente central. Título em cima; embaixo, nome do projeto na sua cor, ícone de notas quando houver e código alinhado à direita. A linha inteira é o link.

- **Sob o mouse:** sobe para o tom mais claro.
- **Aberta:** mesmo tom, com contorno interno de 1px.
- **Acesa pelo foco:** fundo um tom acima da coluna e título em branco puro.
- **Recuada pelo foco:** título, projeto, código e ícone passam juntos ao texto recuado em 180ms, sem opacidade.
- **Recém-chegada:** nasce com fundo verde escuro que se apaga em 1.6s, inclusive quando foi o Claude que criou.
- **Arrastada:** opacidade de 0.45; uma linha verde-água de 2px mostra onde ela vai cair.
- **Descartada:** título riscado em texto de apoio, em seção própria no fim da coluna.

### Movimento
Painéis abrem com uma curva só, de saída rápida e chegada lenta: o detalhe alarga em 220ms e o formulário desenrola em 200ms. Com movimento reduzido no sistema, animações e transições são desligadas.

## Do's and Don'ts

### Do:
- **Do** manter toda superfície em modo escuro e escolher o tom entre os quatro grafites existentes.
- **Do** separar painéis com emenda de 1px e, se for preciso destacar, um tom de diferença.
- **Do** escrever o nome do projeto junto da cor, sempre.
- **Do** mostrar o anel de foco verde-água de 2px em todo controle.
- **Do** usar JetBrains Mono em códigos, contagens e teclas de atalho.
- **Do** levar controles a 44px de altura até 900px.
- **Do** isolar o descarte das outras ações e oferecer a recuperação.

### Don't:
- **Don't** criar tema claro. O modo escuro único é pedido do usuário.
- **Don't** transformar ideias em cartões soltos e arredondados; elas são linhas encostadas.
- **Don't** usar sombra desfocada para dar profundidade. Linhas nítidas de estado, sem desfoque, fazem parte do sistema.
- **Don't** usar cor de projeto para indicar etapa, urgência ou estado.
- **Don't** esconder ou reordenar ideias ao focar um projeto.
- **Don't** usar o contorno tracejado fora do descarte.
