# DRE — composição das fontes por categoria e competência

**Data:** 22/11/2026  
**Tela:** T06 — DRE  
**Escopo:** primeira etapa pura de composição entre fatos de origem e o mapa aprovado do manual.

## O que entrou no código

`internal/financial.AggregateDREReferenceSources` recebe fatos Bling já identificados pelo importador e:

- exige uma competência mensal completa e compara a competência do título/movimento, sem usar vencimento ou data de pagamento como substituto;
- busca o ID da categoria somente no mapa de 76 regras aprovado; não tenta classificar por nome ou histórico;
- rejeita tipo de origem incompatível com a categoria;
- exclui categorias pai/subtotal para não somar subtotal com suas filhas;
- exclui do Caixa e Bancos o tipo de lançamento `2` (baixa), evitando duplicar a baixa que já está representada no título;
- exige direção explícita para Caixa e Bancos e recusa crédito em linha de despesa ou débito em linha de receita;
- preserva cada inclusão e exclusão com a regra e o motivo;
- retorna linha indisponível se uma fonte permitida não estiver completa, se faltar competência, se aparecer categoria sem mapa ou se origem/direção não corresponder à regra;
- mantém zero disponível somente quando todas as fontes permitidas da linha estão marcadas como completas.

## Verificação executada

`go test ./internal/financial` passou em 22/11/2026. Os cenários cobrem agrupamento por competência, categorias pai, baixa tipo 2, ausência de cobertura, categoria desconhecida, direção incompatível, competência ausente, valor negativo e período que não fecha um mês.

## Limite atual

Este incremento ainda não importa os fatos da API/arquivos, não define a validade histórica de cada situação, não calcula CMV ou a estimativa de DAS, não grava `dre_source_rows`/`dre_line_sources`, não chama `CalculateDREReference` a partir do worker e não publica snapshot na T06. Nenhum valor real foi calculado ou aprovado. A agregação só poderá ser ligada depois que o adaptador fornecer a lista completa de fatos e o estado de cobertura validado de cada fonte.

## Próximo passo

Implementar a leitura DRE do banco/API em lotes retomáveis e fornecer ao agregador fatos com RAW ligado, IDs de categoria, competência original, valor, situação/direção e motivo de exclusão. Depois, persistir as contribuições e a memória aritmética atomicamente. O CMV continua bloqueado pela âncora de estoque e custo de 09/01/2026; DAS continua dependendo de notas fiscais, pagamentos e resolução mensal aprovados. Não publicar linha dependente como confirmada enquanto alguma fonte exigida estiver incompleta.
