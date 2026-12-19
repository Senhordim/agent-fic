---
name: Agentfic Design System
version: 2.0
updated: 2026-12
stack: React + Tailwind CSS v4 + shadcn/ui + next-themes + lucide-react
themes: [light, dark]
source: Manual de Marca Agentfic v2.0
tokens:
  brand:
    ink: "#0B2545"
    emerald: "#059669"
    cyan: "#0E7490"
    mint: "#CCFBF1"
    amber: "#FBBF24"
    slate: "#5B7A99"
    mist: "#CBD5E1"
    mint-vivid: "#5EEAD4"
    gradient: "linear-gradient(135deg, #0E7490 0%, #059669 100%)"
  light:
    background: "#F4F6FA"
    foreground: "#0B2545"
    card: "#FFFFFF"
    popover: "#FFFFFF"
    primary: "#0B2545"
    primary-foreground: "#FFFFFF"
    secondary: "#CCFBF1"
    secondary-foreground: "#0B2545"
    muted: "#F4F6FA"
    muted-foreground: "#4A6785"
    accent: "#ECFDF5"
    accent-foreground: "#0B2545"
    destructive: "#B91C1C"
    border: "#E2E8F0"
    input: "#E2E8F0"
    ring: "#0E7490"
    brand: "#059669"
    brand-text: "#047857"
    brand-soft: "#CCFBF1"
    amber: "#FBBF24"
    amber-foreground: "#B45309"
    amber-soft: "#FEF3C7"
    tagline: "#5B7A99"
  dark:
    background: "#071A33"
    foreground: "#FFFFFF"
    card: "#12305A"
    popover: "#12305A"
    primary: "#FFFFFF"
    primary-foreground: "#0B2545"
    secondary: "#1B4669"
    secondary-foreground: "#5EEAD4"
    muted: "#0B2545"
    muted-foreground: "#94A3B8"
    accent: "#1B4669"
    accent-foreground: "#FFFFFF"
    destructive: "#F87171"
    border: "rgba(203,213,225,0.14)"
    input: "rgba(203,213,225,0.18)"
    ring: "#5EEAD4"
    brand: "#34D399"
    brand-text: "#5EEAD4"
    brand-soft: "rgba(94,234,212,0.12)"
    amber: "#FBBF24"
    amber-foreground: "#FBBF24"
    amber-soft: "rgba(251,191,36,0.14)"
    tagline: "#CBD5E1"
  radius:
    base: "1rem"
    sm: "10px"
    md: "14px"
    lg: "16px"
    xl: "24px"
    icon: "28%"
    pill: "9999px"
  spacing: [4, 8, 12, 16, 20, 24, 32, 48, 64]
  font:
    sans: "'Liberation Sans', Inter, Arial, Helvetica, sans-serif"
    display: "Poppins, 'Liberation Sans', Arial, sans-serif"
---

# Agentfic — Design System

> Sistema de gestão financeira familiar **AI-first agentic**: um agente que organiza, planeja e protege o dinheiro da casa.
> Este arquivo é a fonte de verdade para humanos e agentes de IA que constroem interfaces do Agentfic. Em caso de conflito, prevalece o **Manual de Marca v2.0**.

---

## 1. Princípios

| Princípio                 | Na prática                                                                      |
| ------------------------- | ------------------------------------------------------------------------------- |
| **Solidez**               | Geometria firme, grid consistente, hierarquia clara.                            |
| **Cuidado**               | Cantos arredondados, espaço generoso, âmbar quente nos momentos humanos.        |
| **Inteligência que age**  | A "faísca" âmbar representa o agente: aparece quando ele sugere, alerta ou age. |
| **Clareza acima de tudo** | Uma ação primária por tela. Números grandes e legíveis.                         |

**Regras de ouro**

1. **Só um botão `brand` (degradê) por tela.**
2. **Âmbar só em pontos de decisão:** variação positiva, alertas do agente, CTA secundária. Nunca como fundo extenso.
3. **Nunca recolorir, esticar ou redesenhar a logo.** Use os arquivos oficiais.
4. **Nunca usar emoji como ícone.** Só SVG vetorial (lucide-react).
5. **O dark não é uma inversão:** as superfícies sobem de nível e não há sombras pretas.

---

## 2. Cores

### 2.1 Paleta oficial da marca (imutável)

| Token        | Hex       | Papel                                      |
| ------------ | --------- | ------------------------------------------ |
| `ink`        | `#0B2545` | Texto sobre claro, fundos escuros oficiais |
| `emerald`    | `#059669` | "fic" do logo, sucesso, fim do degradê     |
| `cyan`       | `#0E7490` | Início do degradê                          |
| `mint`       | `#CCFBF1` | Hastes do símbolo, superfícies suaves      |
| `amber`      | `#FBBF24` | Faísca do agente, decisões                 |
| `slate`      | `#5B7A99` | Tagline, texto secundário sobre branco     |
| `mist`       | `#CBD5E1` | Tagline no escuro                          |
| `mint-vivid` | `#5EEAD4` | "fic" no logo escuro, links no dark        |

**Degradê institucional:** `linear-gradient(135deg, #0E7490 0%, #059669 100%)`, igual nos dois temas.
Use só em: selo/logo, cartão de saldo principal, botão `brand` e splash.
Nunca em: fundo de texto longo, seções inteiras, texto, ícones finos ou bordas.

### 2.2 Tokens semânticos (padrão shadcn + extensões da marca)

| Token                  | Light                                     | Dark                                      | Uso                                               |
| ---------------------- | ----------------------------------------- | ----------------------------------------- | ------------------------------------------------- |
| `background`           | `#F4F6FA`                                 | `#071A33`                                 | Fundo do app                                      |
| `foreground`           | `#0B2545`                                 | `#FFFFFF`                                 | Texto principal                                   |
| `card` / `popover`     | `#FFFFFF`                                 | `#12305A`                                 | Cartões, folhas, menus                            |
| `primary`              | `#0B2545`                                 | `#FFFFFF`                                 | Botão padrão sólido                               |
| `primary-foreground`   | `#FFFFFF`                                 | `#0B2545`                                 | Texto do botão padrão                             |
| `secondary`            | `#CCFBF1`                                 | `#1B4669`                                 | Botão/superfície secundária                       |
| `secondary-foreground` | `#0B2545`                                 | `#5EEAD4`                                 |                                                   |
| `muted`                | `#F4F6FA`                                 | `#0B2545`                                 | Campos, áreas neutras                             |
| `muted-foreground`     | `#4A6785`                                 | `#94A3B8`                                 | Legendas, datas, texto secundário                 |
| `accent`               | `#ECFDF5`                                 | `#1B4669`                                 | Hover de menus e itens (**não** é a cor da marca) |
| `destructive`          | `#B91C1C`                                 | `#F87171`                                 | Erros, valores de despesa                         |
| `border`               | `#E2E8F0`                                 | `rgba(203,213,225,.14)`                   | Bordas                                            |
| `input`                | `#E2E8F0`                                 | `rgba(203,213,225,.18)`                   | Bordas de campo                                   |
| `ring`                 | `#0E7490`                                 | `#5EEAD4`                                 | Anel de foco                                      |
| `brand`                | `#059669`                                 | `#34D399`                                 | Ícones, item ativo, receitas, texto grande        |
| `brand-text`           | `#047857`                                 | `#5EEAD4`                                 | Links, texto verde pequeno, eyebrow               |
| `brand-soft`           | `#CCFBF1`                                 | `rgba(94,234,212,.12)`                    | Círculos de ícone, avatar, chips                  |
| `amber`                | `#FBBF24`                                 | `#FBBF24`                                 | Faísca, destaques de decisão                      |
| `amber-foreground`     | `#B45309`                                 | `#FBBF24`                                 | Texto âmbar                                       |
| `amber-soft`           | `#FEF3C7`                                 | `rgba(251,191,36,.14)`                    | Fundo de alerta suave                             |
| `tagline`              | `#5B7A99`                                 | `#CBD5E1`                                 | Tagline da marca                                  |
| `chart-1…5`            | `#0E7490 #059669 #FBBF24 #5B7A99 #0B2545` | `#22D3EE #34D399 #FBBF24 #94A3B8 #5EEAD4` | Gráficos                                          |

> Os tons `#4A6785`, `#047857`, `#B45309`, `#071A33`, `#12305A`, `#1B4669`, `#34D399`, `#94A3B8`, `#F87171`, `#22D3EE` e `#ECFDF5` são **derivados** da paleta oficial para garantir contraste nos dois temas.

### 2.3 Superfícies (elevação)

| Nível              | Light                           | Dark                     |
| ------------------ | ------------------------------- | ------------------------ |
| 0 — base           | `background` `#F4F6FA`          | `background` `#071A33`   |
| 1 — cartão         | `card` `#FFFFFF` + sombra suave | `card` `#12305A` + borda |
| 2 — destaque/hover | `accent` `#ECFDF5`              | `accent` `#1B4669`       |

Sombra (só no light): `0 4px 16px rgba(11,37,69,.06)`. No dark: `shadow-none` + `border`.

### 2.4 Contraste (WCAG 2.1 AA)

| Par                       | Razão  | Uso                                         |
| ------------------------- | ------ | ------------------------------------------- |
| `#0B2545` sobre `#FFFFFF` | 15,4:1 | Qualquer texto                              |
| `#4A6785` sobre `#F4F6FA` | 5,4:1  | Texto secundário                            |
| `#047857` sobre `#FFFFFF` | 5,5:1  | Links, texto verde                          |
| `#B45309` sobre `#FFFFFF` | 5,0:1  | Texto âmbar no light                        |
| `#B91C1C` sobre `#FFFFFF` | 6,5:1  | Despesas, erros                             |
| `#5B7A99` sobre `#FFFFFF` | 4,5:1  | **Limite:** só sobre branco, ≥12px          |
| `#FFFFFF` sobre `#059669` | 3,8:1  | **Só texto ≥16px em negrito** (botão brand) |
| `#FFFFFF` sobre `#12305A` | 13,2:1 | Qualquer texto (dark)                       |
| `#94A3B8` sobre `#12305A` | 5,1:1  | Legendas (dark)                             |
| `#5EEAD4` sobre `#12305A` | 8,9:1  | Links (dark)                                |
| `#34D399` sobre `#0B2545` | 8,0:1  | Brand (dark)                                |
| `#FBBF24` sobre `#12305A` | 7,9:1  | Âmbar (dark)                                |
| `#F87171` sobre `#12305A` | 4,8:1  | Despesas (dark)                             |
| `#FFFFFF` sobre `#FBBF24` | 1,7:1  | ❌ **Proibido**                             |

---

## 3. Tipografia

Stack oficial (produto e logo): `'Liberation Sans', Arial, Helvetica, sans-serif`.
Alternativas web: **Inter** (texto) e **Poppins** (títulos de marketing).

| Estilo    | Tamanho / peso                 | Tracking | Cor              | Exemplo                                |
| --------- | ------------------------------ | -------- | ---------------- | -------------------------------------- |
| `display` | 40px / 700                     | −0,02em  | foreground       | R$ 4.872,50                            |
| `h1`      | 28–32px / 700                  | −0,015em | foreground       | Painel da família                      |
| `h2`      | 20–22px / 700                  | 0        | foreground       | Últimos lançamentos                    |
| `eyebrow` | 12–13px / 700, CAIXA ALTA      | +0,18em  | brand-text       | FINANÇAS DA FAMÍLIA                    |
| `body`    | 15–16px / 400                  | 0        | foreground       | Contas fixas entram sozinhas no plano. |
| `caption` | 12–13px / 400                  | 0        | muted-foreground | hoje, 12h                              |
| `tagline` | proporcional / 400, minúsculas | +0,11em  | tagline          | gestão financeira familiar             |

- Títulos em caixa mista (só a primeira letra maiúscula, mais os nomes próprios).
- Valores monetários sempre com `tabular-nums`, no formato `R$ 1.234,56`.
- Despesas com sinal: `-R$ 284,90`.

---

## 4. Forma, espaço e movimento

- **Raio do selo:** 34/120 ≈ **28%** do lado (ícones de app, avatares quadrados).
- **Raios:** `sm 10px` (chips) · `md 14px` (botões, campos) · `lg 16px` (cartões) · `xl 24px` (cartão de saldo, folhas, modais) · `pill` (badges de variação).
- **Espaçamento:** escala de 4px; margem lateral no mobile de 20–24px; gap entre cartões de 12–16px; seções do site com 64px+.
- **Movimento:** transições de 150–200ms `ease-out`; pressed `scale(.98)`; troca de tema animando só cor e fundo; respeitar `prefers-reduced-motion`.
- **Foco:** `ring-2 ring-ring ring-offset-2 ring-offset-background` em todo elemento interativo.

---

## 5. Iconografia

- Biblioteca: **lucide-react**, `strokeWidth={2}`, pontas e junções arredondadas.
- Tamanhos: 16 (inline) · 20 (botões, navegação) · 24 (atalhos).
- Ícone em círculo: 40–48px, fundo `brand-soft`, glifo `brand` ou `foreground`.
- Mapeamento: Início `Home` · Lançamentos `List` · Metas `Target` · Perfil `User` · Planejar `CalendarDays` · Relatórios `BarChart3` · Nova despesa `Plus` · Segurança `Lock` · Alertas `Bell`.
- **Faísca do agente:** círculo âmbar sólido com halo âmbar a 35%. Reservado às ações e alertas do agente de IA.

---

## 6. Componentes

### Button

| Variant       | Light                                 | Dark          | Quando usar                            |
| ------------- | ------------------------------------- | ------------- | -------------------------------------- |
| `brand`       | degradê + texto branco **bold ≥16px** | igual         | **A** ação principal da tela (só uma)  |
| `default`     | `primary` ink sólido                  | branco sólido | Ações importantes secundárias          |
| `outline`     | borda 1,5px `foreground`              | igual         | Alternativa ao brand ("Como funciona") |
| `secondary`   | `secondary` menta                     | `#1B4669`     | Ações de apoio                         |
| `ghost`       | transparente, hover `accent`          | igual         | Barras de ferramentas, ícones          |
| `link`        | `brand-text`                          | `brand-text`  | Navegação textual                      |
| `destructive` | `destructive`                         | `destructive` | Excluir, cancelar plano                |

Tamanhos: `sm 36px` · `default 44px` · `lg 52px` (largura total no mobile) · `icon 44×44`. Estados: hover `brightness-105`, active `scale-[.98]`, disabled com 40% de opacidade.

### Input (FloatingLabelInput)

- Fundo `muted` (light) / `card` (dark), borda `input`, raio `md`, altura 56px.
- Rótulo flutuando **dentro** do campo (12px, `muted-foreground`).
- Senha com pontos desenhados em CSS/SVG, nunca bullets de fonte.
- Erro: borda e mensagem `destructive`; ícone `AlertCircle`.

### Card

`bg-card border rounded-lg p-4 md:p-5`, sombra suave no light e `dark:shadow-none`.

### BalanceCard

- `bg-brand` (degradê), `rounded-xl`, texto branco.
- Rótulo "Saldo do mês" a 85% de opacidade · valor em `display`.
- Badge de variação: texto âmbar sobre `ink` a 35% (exceção documentada).
- Minigráfico: linha branca com **ponto final âmbar**; a direção deve combinar com o sinal da variação.

### QuickAction

Card clicável (grid de 4 colunas): círculo de 48px `brand-soft` + ícone + rótulo em 2 linhas no máximo. Padrão: Nova despesa · Planejar · Metas · Relatórios.

### TransactionItem

Ícone em círculo · título `foreground` · data `muted-foreground` · valor à direita (`destructive` despesa, `brand` receita), `tabular-nums`.

### Money

`<Money value sign tone />` — valor em centavos com `tabular-nums`, sinal opcional (`auto`/`always`/`never`) e cor por sinal (`auto`: negativo em `destructive`; `positive`: `brand-text`; `inherit` para superfícies coloridas). Substitui formatações ad hoc de BRL em Home, Contas e Movimentos para garantir consistência de sinal e contraste.

### EmptyState

`<EmptyState icon title description action />` — cartão tracejado com círculo `brand-soft`, ícone lucide, título, descrição e ação opcional. Usado em Cartões, Dívidas, Entradas futuras, Contas, Categorias e Movimentos.

### ErrorState

`<ErrorState message onRetry />` — bloco `destructive/10` com ícone, mensagem e botão "Tentar novamente". Usado em listas carregadas no cliente (ex.: Movimentos) e no `error.tsx` do segmento `(app)`.

### Badge

`default` (brand-soft) · `success` (texto brand-text) · `amber` (amber-soft + amber-foreground) · `destructive` · `outline`. Raio `pill` para variações (+12%) e `sm` para tags.

### BottomNav

4 itens: Início, Lançamentos, Metas, Perfil. Ativo `text-brand` + rótulo em negrito; inativos `muted-foreground`. `bg-card border-t`, respeitando a safe area. Alvo de toque ≥44px.

### SiteHeader

Sticky, `bg-card/85 backdrop-blur border-b`. Logo (notag) à esquerda · links Recursos, Preços, Segurança, Sobre em `muted-foreground` · botão `brand` "Começar grátis". Gap ≥24px entre os itens; no mobile o menu vira `Sheet`.

### AgentToast (sonner)

Borda esquerda de 4px âmbar + ícone da faísca + texto `foreground`. Usado quando o agente sugere ou executa algo ("Agendei a conta de luz para o dia 10").

### SecurityNote

Ícone `Lock` 14px + "Dados protegidos de ponta a ponta" em `caption`. Obrigatório no login e no cadastro.

### Logo

`<Logo variant="horizontal | notag | stacked | mark" />`

| Tema         | Arquivo                                                                            |
| ------------ | ---------------------------------------------------------------------------------- |
| Light        | `agentfic-logo.svg` / `-notag.svg` / `-stacked.svg`                                |
| Dark         | `agentfic-logo-dark.svg` / `-stacked-dark.svg`                                     |
| Mark (ambos) | `agentfic-mark.svg`                                                                |
| Mono         | `agentfic-logo-mono-dark.svg` (fundos claros) · `-mono-light.svg` (fundos escuros) |

`alt="Logotipo Agentfic"`. Largura mínima da logo completa: 180px (abaixo disso, use `notag`); mark ≥24px. Área de respiro = altura de uma haste do "A" (≈57% do selo).

### ThemeToggle

`DropdownMenu` com Claro / Escuro / Sistema (Sun / Moon / Monitor), usando `next-themes` com `attribute="class"`, `defaultTheme="system"` e sem flash na hidratação.

---

## 7. Padrões de tela

**Splash / Login (mobile)**

1. Metade superior com o degradê integral + símbolo grande + "Agentfic" em branco + tagline em menta (sem sobreposição).
2. Folha `card` sobreposta (`rounded-t-xl`) com título "Bem-vinda de volta!", 2 campos, botão `brand` "Entrar" (largura total), links "Esqueci a senha" (muted) e "Criar conta da família" (brand-text), e SecurityNote no rodapé.

**Home do app**
Header (saudação + nome + avatar `brand-soft`) → BalanceCard → 4 QuickActions → "Últimos lançamentos" (TransactionItems) → BottomNav.

**Site — home**
SiteHeader → Hero em 2 colunas (eyebrow, h1, traço âmbar de 48×4px, subtítulo muted, botão `brand` + `outline`; à direita, um card de prova de produto com saldo e gráfico de barras) → 3 cards de recursos → Footer `ink` (nome em âmbar com tracking largo, links em `mist`, copyright "© 2026 Agentfic — Feito para famílias brasileiras."). No mobile: coluna única, mantendo o card de produto perto do topo.

---

## 8. Tom de voz (microcopy)

- Fala com a família no plural e de forma acolhedora: "Olá, família!".
- Frases curtas, verbos de ação, benefício concreto: "Alertas antes do susto."
- O agente explica o que fez e por quê: "Separei R$ 200 para a meta da viagem porque sobrou no orçamento de mercado."
- **Evitar:** jargão bancário, culpa ou alarmismo, promessas de ganho, emojis na interface.

---

## 9. Faça / Não faça

| ✅ Faça                                    | ❌ Não faça                                          |
| ------------------------------------------ | ---------------------------------------------------- |
| Usar tokens (`bg-card`, `text-brand-text`) | Colocar hex direto nos componentes                   |
| Um `brand` por tela                        | Vários botões com degradê                            |
| Âmbar em variação positiva e alertas       | Fundo âmbar em seções ou texto branco sobre âmbar    |
| Logo oficial por tema                      | Recolorir, esticar, rotacionar ou pôr sombra na logo |
| Ícones lucide                              | Emojis ou caracteres especiais como ícone            |
| Esmeralda em texto grande e ícones         | `#059669` em texto pequeno (use `brand-text`)        |
| Superfícies em níveis no dark              | Inverter cores ou usar sombras pretas no dark        |
| Degradê em selo, saldo, CTA e splash       | Degradê atrás de parágrafos ou seções inteiras       |

---

## 10. Implementação (Tailwind v4 + shadcn)

```css
/* app/globals.css */
@import "tailwindcss";
@custom-variant dark (&:is(.dark *));

:root {
  --background: #f4f6fa;
  --foreground: #0b2545;
  --card: #ffffff;
  --card-foreground: #0b2545;
  --popover: #ffffff;
  --popover-foreground: #0b2545;
  --primary: #0b2545;
  --primary-foreground: #ffffff;
  --secondary: #ccfbf1;
  --secondary-foreground: #0b2545;
  --muted: #f4f6fa;
  --muted-foreground: #4a6785;
  --accent: #ecfdf5;
  --accent-foreground: #0b2545;
  --destructive: #b91c1c;
  --border: #e2e8f0;
  --input: #e2e8f0;
  --ring: #0e7490;
  --radius: 1rem;
  --chart-1: #0e7490;
  --chart-2: #059669;
  --chart-3: #fbbf24;
  --chart-4: #5b7a99;
  --chart-5: #0b2545;
  --brand-gradient: linear-gradient(135deg, #0e7490 0%, #059669 100%);
  --brand: #059669;
  --brand-text: #047857;
  --brand-soft: #ccfbf1;
  --amber: #fbbf24;
  --amber-foreground: #b45309;
  --amber-soft: #fef3c7;
  --tagline: #5b7a99;
  --shadow-card: 0 4px 16px rgba(11, 37, 69, 0.06);
}

.dark {
  --background: #071a33;
  --foreground: #ffffff;
  --card: #12305a;
  --card-foreground: #ffffff;
  --popover: #12305a;
  --popover-foreground: #ffffff;
  --primary: #ffffff;
  --primary-foreground: #0b2545;
  --secondary: #1b4669;
  --secondary-foreground: #5eead4;
  --muted: #0b2545;
  --muted-foreground: #94a3b8;
  --accent: #1b4669;
  --accent-foreground: #ffffff;
  --destructive: #f87171;
  --border: rgba(203, 213, 225, 0.14);
  --input: rgba(203, 213, 225, 0.18);
  --ring: #5eead4;
  --chart-1: #22d3ee;
  --chart-2: #34d399;
  --chart-3: #fbbf24;
  --chart-4: #94a3b8;
  --chart-5: #5eead4;
  --brand: #34d399;
  --brand-text: #5eead4;
  --brand-soft: rgba(94, 234, 212, 0.12);
  --amber: #fbbf24;
  --amber-foreground: #fbbf24;
  --amber-soft: rgba(251, 191, 36, 0.14);
  --tagline: #cbd5e1;
  --shadow-card: none;
}

@theme inline {
  --color-background: var(--background);
  --color-foreground: var(--foreground);
  --color-card: var(--card);
  --color-card-foreground: var(--card-foreground);
  --color-popover: var(--popover);
  --color-popover-foreground: var(--popover-foreground);
  --color-primary: var(--primary);
  --color-primary-foreground: var(--primary-foreground);
  --color-secondary: var(--secondary);
  --color-secondary-foreground: var(--secondary-foreground);
  --color-muted: var(--muted);
  --color-muted-foreground: var(--muted-foreground);
  --color-accent: var(--accent);
  --color-accent-foreground: var(--accent-foreground);
  --color-destructive: var(--destructive);
  --color-border: var(--border);
  --color-input: var(--input);
  --color-ring: var(--ring);
  --color-chart-1: var(--chart-1);
  --color-chart-2: var(--chart-2);
  --color-chart-3: var(--chart-3);
  --color-chart-4: var(--chart-4);
  --color-chart-5: var(--chart-5);
  --color-brand: var(--brand);
  --color-brand-text: var(--brand-text);
  --color-brand-soft: var(--brand-soft);
  --color-amber: var(--amber);
  --color-amber-foreground: var(--amber-foreground);
  --color-amber-soft: var(--amber-soft);
  --color-tagline: var(--tagline);
  --color-ink: #0b2545;
  --color-mint: #ccfbf1;
  --color-mist: #cbd5e1;
  --background-image-brand: var(--brand-gradient);
  --shadow-card: var(--shadow-card);
  --radius-sm: calc(var(--radius) - 6px);
  --radius-md: calc(var(--radius) - 2px);
  --radius-lg: var(--radius);
  --radius-xl: calc(var(--radius) + 8px);
  --font-sans: "Liberation Sans", Inter, Arial, Helvetica, sans-serif;
  --font-display: Poppins, "Liberation Sans", Arial, sans-serif;
}

@layer base {
  * {
    @apply border-border;
  }
  body {
    @apply bg-background text-foreground font-sans antialiased;
    transition:
      background-color 0.2s ease-out,
      color 0.2s ease-out;
  }
}
@media (prefers-reduced-motion: reduce) {
  body {
    transition: none;
  }
}

@utility text-display {
  font-size: 2.5rem;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.1;
  font-variant-numeric: tabular-nums;
}
@utility text-eyebrow {
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.18em;
  text-transform: uppercase;
  color: var(--brand-text);
}
```

```tsx
// components/ui/button.tsx — variantes (trecho)
const buttonVariants = cva(
  "inline-flex items-center justify-center gap-2 rounded-md font-semibold transition-all active:scale-[.98] disabled:opacity-40 disabled:pointer-events-none focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background [&_svg]:size-5",
  {
    variants: {
      variant: {
        /** Ação principal da tela. Use apenas UM por tela. */
        brand: "bg-brand text-white font-bold text-base hover:brightness-105",
        default: "bg-primary text-primary-foreground hover:bg-primary/90",
        outline:
          "border-[1.5px] border-foreground bg-transparent text-foreground hover:bg-accent",
        secondary:
          "bg-secondary text-secondary-foreground hover:bg-secondary/80",
        ghost: "hover:bg-accent hover:text-accent-foreground",
        link: "text-brand-text underline-offset-4 hover:underline",
        destructive: "bg-destructive text-white hover:bg-destructive/90",
      },
      size: {
        sm: "h-9 px-3 text-sm",
        default: "h-11 px-5",
        lg: "h-13 px-6 w-full sm:w-auto",
        icon: "size-11",
      },
    },
    defaultVariants: { variant: "default", size: "default" },
  },
);
```

---

## 11. Checklist de PR

- [ ] Nenhum hex fora de `globals.css` (exceção: badge do BalanceCard).
- [ ] No máximo um `variant="brand"` por tela.
- [ ] Testado em light **e** dark, sem flash na troca de tema.
- [ ] Todos os pares texto/fundo passam no WCAG AA.
- [ ] Ícones lucide, sem emojis.
- [ ] Logo oficial do tema correto, com `alt`.
- [ ] Foco visível e alvos de toque ≥44px.
- [ ] Valores em `R$` com `tabular-nums` e sinal nas despesas.
