# ARA 632 · Ponte de Entregas

![Demonstração do ARA 632](assets/demo.gif)

<img src="assets/logo.svg" alt="Logo do ARA 632" width="120">

**Pedidos enviados às transportadoras sem digitação.**

O ARA 632 transforma os pedidos da sua loja (arquivo JSON ou CSV local) em
remessas prontas para postar: calcula o **peso cubado**, descobre a **região
pelo CEP**, cota **custo e prazo** em cada transportadora pela tabela de
tarifas, escolhe a melhor opção, gera **etiquetas** e monta a **fila de
postagem** ordenada. Tudo na sua máquina — nenhum dado sai dela.

## O que ele faz

- **Peso cubado** por transportadora: `(comprimento × largura × altura) ÷ divisor`
  (divisor configurável; padrão 6000). O peso faturado é o maior entre o real
  e o cubado, como as transportadoras cobram.
- **CEP e região**: valida o CEP (8 dígitos), identifica a região do primeiro
  dígito (0 = SP capital, 2 = RJ/ES, 9 = RS…) e a faixa de tarifa —
  `local`, `vizinha` (região limítrofe de verdade: SP faz divisa com RJ, MG
  e PR) ou `nacional`.
- **Tabela de tarifas configurável** no próprio JSON: base, preço por kg e
  prazo por faixa, além de divisor de cubagem, peso máximo e dimensão máxima
  de cada transportadora. Sem configurar nada, valem três transportadoras de
  exemplo (Linha Leve, Rota Nacional e Carga Sul) com tarifas padrão.
- **Escolha automática**: menor custo no pedido normal; menor prazo no
  `urgente`; `prazo_max_dias` elimina quem não cumpre; transportadora
  preferida elegível sempre vence. Limites de peso/dimensão eliminam quem
  não aceita a caixa — e o motivo fica registrado em cada cotação.
- **Seguro** sobre o valor declarado (padrão 1%, configurável).
- **Etiquetas** com código determinístico (ex.: `LL000001-0BR`), resumo por
  transportadora e fila de postagem ordenada por prazo.
- **Rejeitados com motivo**: CEP inválido, peso/dimensão fora do limite ou
  prazo impossível não travam o lote — voltam listados, um a um.
- **Integração honesta**: URL e credencial de transportadora só entram se
  você declarar no JSON, aparecem mascaradas (`••••9876`) e **nada é enviado
  automaticamente** — a ponte planeja localmente; o envio externo é um passo
  seu, explícito. Sem declaração, nenhuma conexão é fingida.

## Exemplo conferido (demo offline)

`./bin/ara632 demo` — pedidos fictícios, data fixa de 2026-12-15, saída real:

```text
ARA 632 · Ponte de Entregas — demo offline (pedidos fictícios, 2026-12-15)
Origem CEP 01310-100 · 5 remessa(s) na fila · 1 rejeitado(s) · custo total R$ 323.12

Fila de postagem (prazo mais curto primeiro):
 1. P-1001 → Ana Fictícia (01310-100) · Linha Leve · peso faturado 1.200 kg (real 1.200, cubado 1.000) · R$ 16.50 · 2 dia(s), previsão 2026-12-17 · etiqueta LL000001-0BR
 2. P-1003 → Carla Modelo (30130-010) · Rota Nacional · peso faturado 12.000 kg (real 4.500, cubado 12.000) · R$ 86.20 · 3 dia(s), previsão 2026-12-18 · etiqueta RN000001-0BR
 3. P-1002 → Bruno Exemplo (20040-020) · Linha Leve · peso faturado 0.800 kg (real 0.800, cubado 0.600) · R$ 22.10 · 4 dia(s), previsão 2026-12-19 · etiqueta LL000002-8BR
 4. P-1005 → Elisa Teste (69005-070) · Linha Leve · peso faturado 2.188 kg (real 2.000, cubado 2.188) · R$ 44.32 · 7 dia(s), previsão 2026-12-22 · etiqueta LL000003-6BR
 5. P-1004 → Diego Amostra (90010-150) · Carga Sul · peso faturado 30.000 kg (real 12.000, cubado 30.000) · R$ 154.00 · 8 dia(s), previsão 2026-12-23 · etiqueta CS000001-5BR

Resumo por transportadora:
 - Linha Leve: 3 remessa(s), 4.188 kg faturados, R$ 82.92
 - Rota Nacional: 1 remessa(s), 12.000 kg faturados, R$ 86.20
 - Carga Sul: 1 remessa(s), 30.000 kg faturados, R$ 154.00
Rejeitado P-1006: CEP inválido "123": esperados 8 dígitos

Nada foi enviado: sem URL/credencial declaradas por você, a ponte só planeja localmente.
```

Repare no P-1003: a caixa pesa 4,5 kg, mas o volume fatura 12 kg — e, como o
pedido é urgente com prazo máximo de 3 dias, só a Rota Nacional serve. Já o
P-1004, pesado e volumoso, sai mais barato na Carga Sul, que cobra menos por kg.

## O balcão de expedição

![Print do balcão de expedição](assets/print.png)

A interface web é um balcão de correio: tampo de madeira, balança de
ponteiro que sobe com o peso faturado total, caixa de papelão com fita onde
você cola os pedidos e etiquetas com carimbo **POSTAR** na fila de postagem.

![Gráfico de custo por transportadora](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências). O lançador
compila na primeira chamada:

```bash
./bin/ara632 demo                                    # ensaio offline
./bin/ara632 remessas exemplo/pedidos-exemplo.json   # pedidos → remessas (JSON)
./bin/ara632 remessas exemplo/pedidos-exemplo.csv    # idem, a partir de CSV
./bin/ara632 etiquetas exemplo/pedidos-exemplo.json  # etiquetas imprimíveis
./bin/ara632 grafico assets/grafico.svg              # gráfico SVG da demo
./bin/ara632 serve                                   # balcão em http://127.0.0.1:6320
./bin/ara632 versao
./bin/ara632 help
```

### Formato dos pedidos

JSON (veja `exemplo/pedidos-exemplo.json`): `data_referencia`, `origem_cep`,
`seguro_percentual`, `transportadoras` (opcional — nome, `url`, `credencial`,
`divisor_cubagem`, `peso_max_kg`, `dimensao_max_cm`, `tarifas` por faixa) e
`pedidos` (`id`, `destinatario`, `cep`, `cidade`, `uf`, `peso_kg`,
`altura_cm`, `largura_cm`, `comprimento_cm`, `valor_declarado`,
`prioridade`, `prazo_max_dias`, `transportadora_preferida`).

CSV (veja `exemplo/pedidos-exemplo.csv`): separador `;` ou `,` detectado,
decimais com vírgula aceitos, mesmas colunas dos pedidos.

## API JSON (local)

| Rota | Descrição |
| --- | --- |
| `GET /api/health` | `{"ok":true,"agente":"ara632","porta":6320}` |
| `GET /api/demo` | resultado completo da demo determinística |
| `POST /api/remessas` | corpo JSON de pedidos (ou CSV com `Content-Type: text/csv`) → fila, rejeitados e resumo |

## Testes

```bash
make test    # go vet + go test
make check   # testes + gráfico com diff + demo + exemplo JSON/CSV + etiquetas
```

Os testes cobrem peso cubado e divisores, validação e faixas de CEP, escolha
por custo/urgência/preferência, custo com seguro, limites que rejeitam, fila
ordenada e etiquetas, mascaramento de credencial, tarifa configurável,
equivalência CSV×JSON nos exemplos, determinismo de demo/gráfico e o servidor
(health, demo, POST JSON/CSV, erros e página).

## Privacidade

Local e privado por construção: o servidor escuta só em `127.0.0.1:6320`,
sem CDN, sem telemetria e sem rede externa. Endereços, CEPs e credenciais
ficam na sua máquina; credenciais declaradas por você aparecem sempre
mascaradas (`••••1234`) e nenhum envio a transportadora acontece sem um passo
explícito seu fora desta ferramenta.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).

Família ARA 6xx · Automação & Integrações.
