# Auditoria das formas de recebimento — T03

**Data:** 22/11/2026  
**Período observado na T03:** 22/11/2026 a 20/01/2027  
**Origem:** registros normalizados de Contas a Receber e catálogo de Formas de Pagamento da API do Bling, no banco local do protótipo.

## Falha encontrada

A T03 classificava o cartão pelo campo `dadosCartao`, mas deixava todos os demais tipos sem uma categoria adequada. Por isso depósitos bancários e carteiras digitais/transferências apareciam como **Não identificados**, mesmo quando a API do Bling informava seus códigos `tipoPagamento`.

Isso era um erro de classificação do Majucau. Os dados de origem estavam presentes; a regra da tela não usava o tipo oficial de pagamento para classificá-los.

## Evidência observada na API

As três formas Nuvem Pago têm os seguintes sinais no detalhe oficial da Forma de Pagamento:

| Nome da origem | ID da forma | Evidência do registro | Títulos no período | Valor líquido calculado pela taxa cadastrada |
|---|---:|---|---:|---:|
| NUVEMPAGO 1X | 8988525 | Campo `dadosCartao` presente | 352 | R$ 74.952,30 |
| NUVEMPAGO 2X | 8988880 | Campo `dadosCartao` presente | 117 | R$ 31.481,52 |
| NUVEMPAGO 3X | 8988888 | Campo `dadosCartao` presente | 164 | R$ 66.381,50 |
| **Total identificado como cartão** |  |  | **633** | **R$ 172.815,32** |

Os valores são o saldo aberto menos a taxa percentual e a taxa fixa cadastradas para cada forma. São previsões líquidas dos títulos ainda em aberto, não recebimentos já liquidados.

## Classificação confirmada para as demais formas

A consulta dos detalhes de Contas a Receber mostra que os nomes abaixo compartilham códigos oficiais de tipo de pagamento. A tela agora classifica pelo código devolvido pela origem e conserva o nome original em cada linha:

| Grupo exibido | Tipo Bling | Formas observadas | Títulos | Valor líquido no período |
|---|---:|---|---:|---:|
| Depósito bancário | 16 | ST MARCHE | 32 | R$ 36.942,63 |
| Carteira digital / transferência | 18 | APPMAX 1 X/2X/3 X; MERCADO PAGO | 12 | R$ 6.033,69 |

O Bling define o tipo 16 como **Depósito Bancário** e o tipo 18 como **Transferência Bancária**. Como o produto também inclui provedores digitais nessas formas (por exemplo, Mercado Pago e Appmax), a T03 usa o rótulo explicativo **Carteira digital / transferência** sem alterar o nome da forma nos detalhes. A tabela oficial de tipos está na [documentação de formas de pagamento do Bling](https://ajuda.bling.com.br/hc/pt-br/articles/360035630474-Como-cadastrar-uma-forma-de-pagamento-no-Bling).

## Reconciliação da distribuição atual

| Grupo | Títulos | Valor líquido |
|---|---:|---:|
| PIX | — | R$ 4.969,47 |
| Boletos | — | R$ 54.554,51 |
| Cartão | 633 | R$ 172.815,32 |
| Depósito bancário | 32 | R$ 36.942,63 |
| Carteira digital / transferência | 12 | R$ 6.033,69 |
| Não identificados | 0 | R$ 0,00 |
| **Total de Contas a Receber no período** |  | **R$ 275.315,62** |

Os valores reconciliam com o total exibido para o período selecionado. Os valores de recebíveis representam títulos a receber por vencimento e continuam distintos de dinheiro já liquidado/recebido.

## Correção aplicada e conferida no protótipo

- A classificação agora usa `tipoPagamento` da API (PIX 17/20, boleto 15, cartão 3/4 ou `dadosCartao`, depósito bancário 16 e carteira digital/transferência 18) e mantém fallback por nome conhecido.
- O grupo **Não identificados** só recebe formas sem código ou evidência reconhecida. No período conferido, ficou em R$ 0,00.
- A tela T03 passou a ter um card **Não identificados** com acesso aos títulos desse grupo.
- Os detalhes de recebíveis passaram a exibir **Forma de recebimento**, inclusive na lista de vencidos e nos detalhes por grupo.
- O detalhe e o resumo usam a mesma categoria calculada, evitando divergência entre gráfico e composição.

## Limite desta conferência

Esta correção fecha a identificação das formas de recebimento na distribuição de **Contas a Receber** para o período observado. Ela não altera nem homologa o card separado **Total Recebido**, que representa liquidações e exige a fonte/relatório de recebidos correspondente. A T03 continua seguindo o intervalo De/Até escolhido no topo.
