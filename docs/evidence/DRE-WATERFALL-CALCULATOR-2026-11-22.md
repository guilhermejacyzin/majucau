# DRE — primeiro incremento do waterfall oficial

**Data:** 22/11/2026  
**Fonte normativa:** `docs/source/Manual_DRE_Intelligence_Majucau_Dev.md`, seções 5, 6.1 e 6.4.

## O que foi implementado

- Novo cálculo puro `financial.CalculateDREReference`, separado do cálculo contábil genérico que já existia.
- A sequência do waterfall segue o manual: receita bruta; deduções negativas e receita líquida; Mercadoria Vendida e Custo de Envios; despesas variáveis e Margem de Contribuição; fixos e EBITDA Gerencial; resultado financeiro e Lucro Líquido; CAPEX e Lucro Líquido Ajustado.
- Valores de origem devem entrar como magnitudes não negativas classificadas pelos códigos já previstos no mapa; o motor aplica o sinal de cada linha. Entrada de origem negativa ou código fora do mapa é rejeitado.
- Linha de origem ausente ou incompleta mantém subtotais dependentes como indisponíveis. O motor não converte falta de fonte em zero. A execução permanece provisória mesmo quando as entradas matemáticas estão completas.
- Cada subtotal devolve uma memória aritmética com códigos e valores dos operandos.
- A fórmula gravada pela camada `drememory` reconhece os operadores de grupo negativo; os subtotais do novo waterfall usam valores já assinados e a soma exibida.

## Validação executada

`go test ./internal/financial ./internal/drememory` passou em 22/11/2026. Testes cobrem os subtotais do waterfall, custos/deduções negativos, memória aritmética e a propagação de entradas ausentes.

## Limite atual — a DRE ainda não está correta/homologada na tela

Este incremento implementa e testa matemática com entradas sintéticas. Ele **não** importa os registros do Bling, não resolve competência/categoria ausente, não calcula o CMV/CMP, não guarda contribuições de origem e não cria um snapshot consumido pela T06. Não utilizar o resultado de teste como dado financeiro. A T06 permanece sem uma execução real reconciliada até conectar o importador, memória de fontes e publicação em uma transação única.

Setembro de 2026 continua sendo o mês-base de comparação indicado pela responsável; não é fonte nem entrada fixa do cálculo. A posição de estoque/custo pedida pelo manual como âncora é de `2026-01-09` (**9 de janeiro de 2026**), para reconstrução histórica do CMV. O nome do arquivo citado e o estoque agregado de 01/09/2026 do HTML auxiliar não mudam a data definida pelo manual. A busca desta etapa não encontrou a posição/custo detalhados por SKU da âncora na pasta do projeto nem no Drive conectado. Também seguem pendentes os dados de origem e a conciliação das diferenças de estoque descritas em `DRE-SOURCE-READINESS-2026-11-22.md`.

Em auditoria adicional, foi identificada a causa da lacuna de títulos pagos: a integração consultava o detalhe somente para alguns status; títulos pagos ficavam sem categoria e competência na normalização. A integração agora consulta o detalhe dos títulos quitados, sem exigir saldo em aberto. A próxima sincronização completa é necessária para gravar os campos no banco. O inventário da extração de setembro e os limites da carga estão registrados em `DRE-SOURCE-READINESS-2026-11-22.md`. Isso precisa ser resolvido no estágio de ingestão, não no cálculo.

## Próximas etapas técnicas

1. Integrar a regra ao gravador de snapshot e à consulta de memória sem misturar o perfil “espelho do painel” com a DRE contábil genérica.
2. Implementar leitores de fonte com lote completo, IDs de categoria, competência, status, documento e referências RAW; registrar inclusões e exclusões por lançamento.
3. Reconciliar receita, deduções e despesas em setembro sem somar relatórios que duplicam operações.
4. Implementar reconstrução de estoque e CMP desde as entradas verificáveis, com CMV por pedido/item e bloqueio quando faltar a âncora, ficha ou evento.
5. Localizar a posição/custo detalhados de 09/01/2026, conciliar os eventos de estoque, executar setembro, conferir cada linha e memória com a matriz oficial de referência e listar divergências sem forçar igualdade.
6. Repetir para outra competência escolhida no seletor e só depois apresentar como correta para aprovação.
