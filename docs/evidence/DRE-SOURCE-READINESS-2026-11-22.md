# DRE — verificação direta das fontes locais

**Data:** 22/11/2026  
**Escopo:** consultas somente de leitura no PostgreSQL local do protótipo, usando a conta restrita do worker. Nenhuma linha financeira foi alterada.

## Resultado observado

- A conexão Bling consta como `CONNECTED`; a última sincronização bem-sucedida registrada foi em 21/11/2026 às 17:24 (horário de Brasília).
- A última carga normalizada de Contas a Receber terminou em `SUCCESS` em 21/11/2026 às 21:49 e publicou 15.650 linhas. Dentro desse snapshot, 14.778 estão sem competência e sem categoria de origem.
- A verificação dos estados dessa carga não encontrou títulos parcialmente pagos. Não aplicar a hipótese de saldo restante parcial aos dados atuais.
- Gisele confirmou que não há nenhum título pago parcialmente. A sincronização da lista continua reconhecendo o código de status Bling para compatibilidade, mas esse estado não deve ser apresentado como encontrado nos dados dela.
- A última carga normalizada concluída de Contas a Pagar terminou em `PARTIAL` em 21/11/2026 às 18:57, com 10.363 linhas; 76 linhas não têm categoria. Existe uma tentativa posterior em estado `RUNNING`, sem registros lidos e sem término. A carga parcial não comprova cobertura completa.
- A tabela normalizada de recebimentos efetivos contém zero linhas.
- A consulta direta às execuções locais não encontrou snapshot DRE salvo. O runtime também não tem leitura liberada para a view `dre_snapshots`; por isso, a conferência de existência usou a tabela `statement_snapshots` diretamente, que não retornou execução do tipo DRE.
- As estruturas de linhagem da DRE (fontes, linhas, custos, passos e vínculos) existem no banco, mas sua existência não significa que há uma execução calculada ou fontes classificadas.

## Consequência

Ainda não é possível apresentar uma DRE de setembro reconciliada a partir dessas cargas. A falta de competência/categoria em recebíveis impede a composição e a rastreabilidade de várias linhas; a carga parcial de pagamentos impede afirmar cobertura; não há baixa de recebimentos importada; e CMV continua dependendo da âncora histórica de estoque/custo em 2026-01-09 (9 de janeiro de 2026) e da conciliação das 26 diferenças de quantidade encontradas no relatório de estoque.

Não substituir essas ausências por zero, pelo valor da DRE de referência, pelo saldo bancário nem por inferência de descrição. As regras de mapeamento aprovadas só classificam IDs de categoria conhecidos; elas não criam competência, categoria ou custo ausente.

## Próximo trabalho independente das pendências

1. Regra de período de atraso de T03 e T04 confirmada e aplicada: De–Até inclusivo, vencimento anterior à data atual. Não há títulos parcialmente pagos na carga analisada; portanto, essa hipótese não deve alterar os valores atuais.
2. Implementar o importador/enriquecimento da DRE com referências RAW e IDs de origem, validar a cobertura completa de cada carga e manter as linhas sem classificação como pendência visível.
3. Ligar cálculo, memória e publicação de snapshot somente após a fonte e a regra de cada parcela estarem comprovadas.
4. Comparar setembro linha a linha com a referência aprovada. Não marcar correto até reconciliar todas as diferenças e confirmar outra competência pelo seletor.

Esta evidência é diagnóstico técnico, não uma DRE, cálculo homologado ou aprovação contábil.

## Auditoria adicional dos arquivos-fonte de setembro — 22/11/2026

A referência de conferência é a matriz oficial `Majucau_DRE_Setembro_2026_revisada.html`, conforme a precedência expressa do manual (`PADRAO_OFICIAL_DRE_MENSAL.md`). Uma exportação detalhada do Drive diverge dela e não a substitui. Setembro é somente o caso de teste; não é valor fixo nem competência padrão.

O pacote local `Setembro.zip` contém dois CSVs intitulados Contas a Receber — recebidos. A primeira cópia tem 1.474 linhas pagas, todas com liquidação em setembro. A segunda tem 1.476 linhas: as 1.474 transações coincidem com a primeira; as duas linhas adicionais não têm situação nem data de liquidação e não são transações válidas. Não somar as cópias. Nas 1.474 linhas únicas, o total da coluna `Valor` é R$ 383.116,45 e o total da coluna `Recebido` é R$ 374.249,14. Esses são controles do relatório de liquidações, não receita bruta da DRE; ainda precisam ser ligados à categoria, competência, venda/NF e baixa sem duplicar Caixa e Bancos.

O extrato Nuvem do mesmo pacote possui 1.491 linhas com entradas e saídas e valores assinados; o campo líquido somado sem separar o tipo de movimento resulta em valor negativo. Por isso, não usar esse total como receita. É necessário classificar o sentido e a finalidade de cada registro conforme os campos originais e reconciliar as liquidações.

Na fotografia do PostgreSQL exportada para consulta em 22/11, Contas a Receber tem 15.650 títulos. O CSV de normalização não contém valor líquido em nenhum deles. Há categoria e competência em apenas 872 linhas; 14.778 linhas, correspondentes às situações pagas e canceladas, não têm esses dados porque a coleta atual não solicita o detalhe desses estados. Isso explica a lacuna: não é ausência de vendas nem autorização para preencher o líquido, a categoria ou a competência por aproximação. A correção da extração deve obter e persistir os detalhes necessários, com lote, RAW e checkpoint, antes de produzir linhas da DRE.

O manual é a fonte da regra e define a âncora em `2026-01-09` (9 de janeiro de 2026). O trecho `07_06_2026` faz parte do nome do arquivo citado e não substitui a data escrita na regra. O arquivo auxiliar [Majucau_DRE_Rastreavel_Setembro_2026.html](https://drive.google.com/file/d/1mS8Qh70KY-y8cNjDQ0GzGtUdN0dRBiaK/view) contém apenas saldos agregados de estoque por grupo em 01/09 e 30/09 — total de R$ 160.454,96 no início e R$ 166.427,04 no fim — e declara que essas posições do ERP não provam o CMV vendido. Ele não traz a posição/custo detalhados por SKU nem substitui os eventos históricos de compra, produção e venda exigidos para o CMP, e não substitui a matriz oficial de setembro. Portanto, a regra de data está definida; falta localizar a fonte histórica detalhada da posição/custo de 09/01/2026 e conciliar as diferenças de quantidade.

### Correção de extração de recebíveis quitados

Em 22/11/2026, a preparação da sincronização foi ajustada para buscar o detalhe dos títulos quitados, porque a listagem não fornece categoria e competência necessárias à composição histórica da DRE. A validação do saldo em aberto foi separada da necessidade de ler o detalhe: título quitado não precisa trazer campo `saldo`; seu saldo normalizado permanece zero, enquanto categoria e competência vêm do payload detalhado. Títulos cancelados continuam sem consulta de detalhe para não incluir registros cancelados na composição. Nenhuma conta foi presumida como parcialmente paga.

Validação focada: `go test ./internal/integrations/bling -count=1` passou. A alteração habilita o enriquecimento na próxima sincronização completa de Contas a Receber; ela não retroage as linhas ao banco antes de essa sincronização terminar e não substitui a fonte histórica detalhada do CMV.

### Consequência para implementação

O motor puro do waterfall já existe e sua matemática foi validada com testes sintéticos. Ainda não há base para gravar uma DRE real: recebimentos, categorias, custos e movimentações precisam de fonte rastreável e cobertura completa. Não criar um snapshot numérico parcial que pareça DRE fechada. Próximo passo de engenharia: completar a carga DRE auditável preservando payload/arquivo bruto e metadados de títulos; localizar a posição/custo detalhados da âncora aprovada em 09/01/2026; conciliar as operações de setembro. O seletor mensal deverá rodar a mesma regra em outras competências quando a fonte da competência estiver completa.

## Auditoria da referência de setembro — divergência interna encontrada

O arquivo `Majucau_DRE_Setembro_2026_revisada.html`, encontrado dentro de `Majucau_DRE_Setembro_2026_exportavel.zip` na pasta Downloads, é a referência indicada pelo manual para o teste de setembro. A inspeção é documental; nenhum valor foi importado como lançamento ou usado para preencher o Intelligence.

Na referência, a composição de deduções apresenta DAS de R$ 42.116,17 e ICMS-ST de R$ 1.165,73, totalizando R$ 43.281,90. A linha publicada de Receita líquida, R$ 389.517,77, fecha com `R$ 432.799,67 − R$ 43.281,90`. Porém, o detalhe “Mostrar cálculo da Receita líquida” exibe deduções de R$ 47.722,01, embora a expressão ao lado volte a subtrair R$ 43.281,90. A diferença entre os dois valores de dedução é R$ 4.440,11. A mesma referência mostra R$ 47.722,01 como “Tributos pagos” no mapa de pagamentos.

Portanto, os cálculos publicados de Receita líquida fecham usando a composição de R$ 43.281,90, mas o detalhamento do cálculo está inconsistente e parece reaproveitar o total pago de tributos. Não corrigir essa linha por inferência: confirmar a fonte e a competência de cada tributo, respeitando a regra de pagamento em M+1, antes de homologar o detalhe. Os demais valores exibidos na referência são alvos de comparação, não entradas autorizadas para a DRE calculada.

## Ordem de trabalho confirmada pela responsável — 22/11/2026

A responsável determinou concluir a DRE (T06) antes de voltar ao card **TOTAL RECEBIDO** da T03. Também confirmou que não há títulos pagos parcialmente no relatório atual; nenhum cálculo de saldo restante parcial se aplica aos dados existentes. Essa informação não transforma o card de recebidos em zero: a tabela `receipts` continua sem linhas porque a extração/persistência do relatório de liquidações ainda não está ligada à sincronização automática. O zero anterior foi falta de carga, não um total de recebimentos confirmado.

A DRE permanece sem snapshot real. O seletor mensal já existe e consulta a competência escolhida, mas não há cálculo de origem gravado para exibir. Para setembro, as fontes locais auditadas não cobrem todos os lançamentos e não foi localizada a posição/custo por SKU da âncora definida pelo manual em 09/01/2026. Na carga Bling atualmente salva, 14.778 recebíveis pagos/cancelados não têm detalhe/categoria e o ledger de recebimentos liquidados está vazio. A aplicação não deve exibir resultado calculado como confirmado enquanto esses insumos estiverem faltando. Próximo passo do CMV: localizar a posição/custo detalhados de 09/01/2026 e conciliar os eventos de estoque; em paralelo, continuar a extração rastreável das fontes restantes. Depois de conciliar e aprovar a T06, retornar à T03 para concluir a carga do relatório de recebidos e fechar o card com a mesma lista do detalhe.

### Atualização da tela T06 — 22/11/2026

Corrigido o botão **Atualizar dados da tela** para, após concluir a sincronização, consultar novamente a memória da competência DRE atualmente selecionada. Isso elimina a situação em que o usuário clicava em atualizar e a tabela continuava usando a consulta anterior. A ação somente relê a execução salva; não cria cálculo ou snapshot quando as fontes ainda não foram processadas. A ausência de execução real continua informada sem substituir os valores por zeros.

Validação desta correção: teste do `frontend/src/App.test.tsx` (42 testes), compilação e build do frontend, e `go test ./internal/financial ./internal/drememory` passaram. Esses resultados verificam o botão e os módulos de cálculo/memória; não homologam valores financeiros nem finalizam a DRE.

### Busca adicional na pasta compartilhada de arquivos — 22/11/2026

Também foi inspecionada a pasta compartilhada `Inteligência Financeira Majucau/outputs/bling-banco-base-20261122`. Ela contém cópias de consulta de Caixa e Bancos, Contas a Pagar e Contas a Receber, além do resumo de cobertura. O próprio `LEIA-ME.txt` registra que o ledger de recebimentos efetivos ainda não tem linhas e que esta pasta é uma fotografia exportada do PostgreSQL, não uma nova base de dados nem uma carga de CMV. Não foram encontrados ali posição histórica de estoque e custo por SKU em 09/01/2026, eventos de compra/produção suficientes para reconstrução ou a fonte de classificação de todas as linhas da DRE.

Essa busca adicional confirma que o zero do card **Recebidos** não deve ser tratado como ausência de vendas: o relatório de liquidações continua sem importação para `receipts`. Também não libera usar o estado `PAGO` da conta como se fosse comprovante de data e valor liquidado. O arquivo de conferência de saldo do Itaú tem data de 06/11; a tela que mostrou valor posterior não substitui a resposta da API nem a âncora do CMV.

**Estado após a busca:** continua faltando a fonte histórica detalhada necessária para o CMV e a carga completa/classificada das demais fontes. A execução DRE real permanece inexistente; não se publica valor calculado como correto até a entrada dos documentos faltantes e a reconciliação da competência selecionada.

### Reconfirmação da fonte histórica da âncora — 22/11/2026

Foi feita uma busca adicional no Drive conectado por `ancora estoque`, `estoque janeiro 2026 SKU`, `custo medio ponderado SKU 2026` e `inventario janeiro Majucau`, além da verificação dos nomes de arquivos de relatórios na pasta Downloads. O Drive retornou a página auxiliar de DRE rastreável e documentos sem relação com inventário; a pasta local tem fontes de vendas, estrutura e custos pendentes, mas não apareceu um relatório de posição e custo por SKU em 09/01/2026. O ZIP exportado do Drive contém extratos, contas a pagar/receber, vendas e PDFs correspondentes, sem posição histórica de estoque por SKU.

Gisele confirmou que **não há títulos pagos parcialmente**. Essa confirmação foi registrada como característica dos dados atuais; o cálculo não deve aplicar saldo restante parcial nem usar essa ausência como justificativa para transformar recebimentos em zero. A pendência de CMV permanece especificamente a fonte histórica detalhada em 09/01/2026 e a conciliação das 26 diferenças já identificadas, não uma regra de pagamento parcial.

Uma busca no Drive também localizou o PDF **Majucau_Resumo_Compras_Producao_Estoque.pdf**. O próprio documento descreve a posição como classificação aproximada do estoque atual, por grupos, baseada em relatório de posição financeira; não traz posição/custo por SKU em 09/01/2026 nem os eventos históricos necessários para refazer o CMV/CMP. Portanto, ele acrescenta contexto operacional, mas não substitui a âncora exigida pelo manual.

### Persistência do waterfall da referência — 22/11/2026

A auditoria do caminho de memória confirmou que `drememory.Repository.Execute` persistia o cálculo contábil genérico (`CalculateDRE`), embora a T06 aprovada mostre o waterfall gerencial do manual (`CalculateDREReference`). Foi acrescentado `ExecuteReference`, que grava as linhas e a memória aritmética do waterfall correto, incluindo estados indisponíveis e memória da resolução do DAS; não converte entradas ausentes em zero. Foi acrescentado teste de integração sintético para provar que a memória salva contém `MERCHANDISE_SOLD` e `MANAGERIAL_EBITDA` e não mistura linhas genéricas como `GROSS_PROFIT`/`EBITDA`.

Validação executada: `go build ./...` passou; `go test ./internal/drememory ./internal/financial -count=1` passou; `git diff --check` passou. O teste de persistência do repositório em PostgreSQL ficou ignorado porque `MAJUCAU_TEST_DATABASE_URL` não está configurada. Este incremento corrige a persistência disponível no pacote, mas ainda não conecta o método ao worker, não importa fatos nem contribuições RAW e não cria uma execução real da DRE. Conferência dos scripts de permissão: o runtime pode inserir execução, linhas do demonstrativo e memória aritmética; ainda não pode gravar `dre_source_rows`, `dre_inventory_events`, `dre_sale_costs`, `dre_adjustments` ou `dre_line_sources`. Logo, a persistência aritmética está permitida, mas o caminho completo com fatos e linhagem ainda exige implementação e concessão revisada de acesso.

### Correção da tabela T06 para o waterfall aprovado — 22/11/2026

A tabela da T06 estava construída com códigos e subtotais da DRE contábil genérica (`GROSS_REVENUE`, `SELLING_EXPENSES`, `INCOME_TAXES` etc.), enquanto a memória persistida e o motor de referência usam o waterfall gerencial mensal do manual. Isso faria valores gravados sob `MERCHANDISE_SOLD`, `SHIPPING_COST`, `CONTRIBUTION_MARGIN`, `MANAGERIAL_EBITDA`, `CAPEX` e outros códigos não aparecerem nas respectivas linhas da T06. A tabela agora usa os códigos reais do waterfall e, havendo execução, desenha as linhas persistidas daquela execução em vez de exigir correspondência com uma lista incompatível.

Também foi removida da lista da interface a linha genérica **Tributos sobre o Lucro**: ela não faz parte do waterfall de referência da seção 6.4. O DAS é mostrado em Deduções da Receita, com a regra do manual: apresentar estimativa calculada enquanto não houver pagamento real ligado à competência e substituir a estimativa pelo realizado quando pago. A interface anterior ainda afirmava incorretamente que a fórmula do DAS não estava cadastrada; essa mensagem foi substituída por uma descrição coerente com a regra existente. O resultado financeiro e o lucro líquido permanecem com os nomes e as fórmulas do espelho, sem chamar o cálculo de lucro líquido contábil.

Esta correção elimina o desencontro entre os códigos da memória e as linhas da tela, mas não cria dados financeiros nem um snapshot. Os indicadores aprovados de EBIT, EBITDA, CAPEX pago e CAPEX acumulado foram mantidos; a linha CAPEX também permanece na memória/tabela conforme o waterfall do manual. As verificações de interface foram alinhadas ao código da regra atual: CAPEX pertence ao waterfall, DAS tem regra M+1, e não há linha genérica “Tributos sobre o Lucro” na referência. Validação em 22/11: build e lint do frontend passaram; os 42 testes de `App.test.tsx` passaram; `go test ./internal/financial ./internal/drememory -count=1` passou. A DRE continua sem execução real até completar a carga classificada, o CMV/CMP baseado na âncora de 09/01/2026, as outras fontes e a reconciliação de setembro com a matriz oficial.

### Atualização integral do Bling — resultado auditado em 22/11/2026

A responsável confirmou que não há títulos pagos parcialmente. Não aplicar a hipótese de saldo restante parcial aos registros atuais.

A atualização completa executada pelo worker local terminou em `PARTIAL`. A consulta somente de leitura aos lotes registrou:

| Recurso | Resultado | Registros | Motivo |
| --- | --- | ---: | --- |
| Contas a Pagar | `PARTIAL` | 10.363 | `BLING_CATEGORY_INCOMPLETE` |
| Contas contábeis | `FAILED` | 0 | `BLING_API_SCOPE_INSUFFICIENT` |
| Contas a Receber | último sucesso mantido | 15.650 | a execução recente reutilizou uma correlação e pulou a fonte já publicada |

A chamada não enriqueceu os recebíveis quitados com o normalizador atualizado. A função manual `syncNow` estava reaproveitando uma correlação incompleta; ao retomar, pulava recursos que já apareciam como publicados, mesmo quando a intenção era uma nova atualização. A função agora cria uma correlação nova a cada atualização manual e consulta novamente os recursos publicados. A retomada agendada também ignora uma correlação antiga quando já começou uma atualização integral mais recente. `go build ./...` e `git diff --check` passaram após as alterações. **O worker e a janela do protótipo ainda não foram reconstruídos/reabertos com essa versão, e a nova sincronização ainda não foi executada.**

A DRE continua sem snapshot real. Para calcular e reconciliar CMV/CMP, falta o relatório histórico de posição e custo por SKU em 09/01/2026, conforme o manual. A carga das categorias também não fecha: Contas a Pagar permanece parcial e a API negou acesso ao recurso Contas contábeis. O cálculo não deve ser publicado com valores de setembro copiados ou com fontes ausentes convertidas em zero.

Depois da DRE, retornar à T03: o card **TOTAL RECEBIDO** segue sem linhas porque o relatório de liquidações não foi importado para `receipts`. Estado `PAID` não prova data de liquidação nem valor líquido. Card e detalhe precisam vir das mesmas linhas do relatório e somar o campo líquido “Recebido”.

### Nova evidência direta do Bling: âncora de estoque em 09/01/2026 — 22/11/2026

A autorização de leitura foi refeita nesta sessão e o relatório `Visão Financeira do Estoque` foi consultado diretamente no Bling para `09/01/2026`, usando `Custo médio`. Foram obtidas 334 linhas; 41 têm quantidade diferente de zero; o total informado é R$ 85.960.736,37. A extração detalhada ficou em `tmp/bling-financial-stock-anchor-2026-01-09.json` e sua auditoria está em `DRE-BLING-STOCK-ANCHOR-2026-01-09.md`. Isso substitui, para a existência da fonte da âncora, a conclusão anterior de que o relatório não havia sido encontrado.

O resultado contém uma divergência material: SKU `97001` (“AMOSTRA 70% CACAU”) informa 10.000.000 unidades a R$ 8,59, total de R$ 85.930.000,00. A responsável informou que não conhece o produto e determinou deixá-lo fora enquanto questiona a origem. O registro permanece na extração para auditoria, mas não pode compor a âncora nem o cálculo do CMV/CMP até nova orientação; essa exclusão não equivale a zero ou baixa. A posição por SKU foi encontrada, mas a âncora integral continua incompleta e os resultados dependentes não podem ser conciliados. A decisão está registrada em `G0-DECISION-REGISTER.md`.

