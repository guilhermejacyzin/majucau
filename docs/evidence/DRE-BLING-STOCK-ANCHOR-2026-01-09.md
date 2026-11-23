# Evidência de extração da âncora de estoque do Bling

**Data da extração:** 22/11/2026 13:52:54 America/Sao_Paulo  
**Data de posição solicitada pelo manual:** 09/01/2026  
**Origem:** Bling, `Relatório de Visão Financeira do Estoque`  
**Valorização selecionada:** Custo médio  
**Arquivo bruto local:** `tmp/bling-financial-stock-anchor-2026-01-09.json` (não versionar; contém linhas detalhadas de produtos)

## Resultado técnico da extração

- O Bling aceitou a data histórica 09/01/2026.
- Foram retornadas 334 linhas, com as colunas Código, Produto, Unidade, Quantidade, Valor unitário e Valor total.
- 41 linhas apresentaram quantidade diferente de zero.
- Soma das quantidades: 10.004.401 unidades (soma de unidades heterogêneas; não é medida econômica consolidável).
- Soma de `Valor total`: R$ 85.960.736,37.
- Uma única linha, SKU `97001`, produto “AMOSTRA 70% CACAU”, apresenta 10.000.000 unidades, custo médio de R$ 8,59 e valor total de R$ 85.930.000,00. Ela responde por praticamente todo o total financeiro da extração.

## Tratamento controlatório

O relatório foi de fato obtido diretamente da interface autenticada do Bling; a antiga afirmação de que a âncora não foi localizada deixa de valer para esta etapa. A extração comprova a existência da posição por SKU na data pedida e pode ser preservada como fonte auditável.

Em 22/11/2026, a responsável informou que não conhece o produto e determinou deixá-lo fora até questionar sua origem. Assim, o registro do SKU `97001` permanece preservado neste arquivo e na extração bruta apenas como evidência; fica excluído do valor de âncora usado nos cálculos de CMV/CMP até nova orientação. Não substituir por zero, corrigir o valor, nem tratar o restante da extração como âncora integralmente conciliada. O impacto permanece pendente; CMV e resultados dependentes não podem ser marcados como completos ou conciliados.

## Continuidade da auditoria

1. Preservar o JSON bruto no computador de origem; manter `tmp/` fora do Git.
2. Manter o SKU `97001` fora do cálculo até a responsável confirmar o tratamento; não converter a exclusão temporária em baixa ou zero.
3. Reconciliar os demais SKUs entre posição de 09/01/2026, entradas/saídas e custo médio; não usar apenas o total agregado.
4. Importar linhas RAW e memória de origem no banco local somente após validar identidades, moeda, datas e decimal; guardar lote, arquivo, data do relatório e critério de valorização.
5. Executar a reconstrução desde 01/01/2025 somente com a cobertura e as pendências identificadas; comparar CMV da competência selecionada com a DRE-base de setembro/2026 sem marcar o resultado como completo enquanto o SKU estiver pendente.

## Referências

- Manual normativo: `docs/source/Manual_DRE_Intelligence_Majucau_Dev.md`, em particular seções 5 e 6.
- O relatório oficial de saldo em estoque permite selecionar uma data histórica; o relatório financeiro expõe custo unitário/total e permite escolher a regra de valorização. [Ajuda do Bling — saldo de estoque em uma data](https://ajuda.bling.com.br/hc/pt-br/articles/360038485653-Como-gerar-um-relat%C3%B3rio-com-o-saldo-do-meu-estoque) e [Relatórios do Bling](https://ajuda.bling.com.br/hc/pt-br/articles/10448301650455-Relat%C3%B3rios-do-Bling).
