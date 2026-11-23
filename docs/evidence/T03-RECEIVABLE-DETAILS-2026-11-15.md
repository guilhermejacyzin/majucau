# T03 — detalhes de Contas a Receber

**Data de abertura:** 15/11/2026
**Estado atual (21/11/2026):** o card e o detalhe ainda não exibem os recebimentos reais. A leitura foi direcionada à tabela `receipts`, mas a sincronização API não a popula. A T03 não está homologada.

## Pedido registrado

- Tirar a tabela de títulos da página principal e mostrá-la ao clicar em “Ver detalhes” do card correspondente.
- Fazer os demais cards manterem sua própria ação de detalhes.
- Explicar o gráfico e usar categorias financeiras que a origem permita conferir.
- Não apagar o gráfico com base na pergunta sobre o seu significado.
- Remover os cards “Ambíguos” e “Chargebacks”, que não têm finalidade aprovada para esta tela.
- Substituir o card “Conciliação” por “TOTAL RECEBIDO”. A regra inicial de usar entradas conciliadas de Caixa e Bancos foi revogada pela responsável; ver a decisão atual no final deste arquivo.
- Incluir no topo um período personalizado “De” e “Até” que controle os valores, o gráfico, a distribuição e os detalhes dos recebíveis.
- Fazer a distribuição da T01 espelhar a mesma distribuição líquida da T03, originada em Contas a Receber, e não no saldo do Itaú.

## Alterações

- A tabela principal de recebíveis foi retirada do fluxo visual da T03. “TOTAL A RECEBER” abre uma janela com Cliente, Origem, Vencimento, Valor bruto, Valor líquido e Status. O período De/Até controla os cards, o gráfico, a distribuição e os detalhes. “TOTAL A RECEBER”, PIX, Boletos e Cartão somam o líquido dos títulos com vencimento no intervalo; “EM ATRASO” considera vencimentos anteriores ao início. A regra de “TOTAL RECEBIDO” foi corrigida depois e não usa movimentos conciliados.
- A primeira implementação de “TOTAL RECEBIDO” usava movimentos de entrada do snapshot oficial `situacaoConciliacao=1`, com detalhe Data, Conta, Origem e Valor. Essa regra foi revogada em 21/11/2026 e não deve ser reutilizada.
- Auditoria da regra corrigiu a confusão entre os dois campos da API: `situacao=R` significa que o lançamento é um registro ativo; a conciliação é indicada separadamente por `situacaoConciliacao=1` e pela lista de IDs retornada por esse filtro. A consulta agora exige essa associação oficial para os totais e detalhes. A situação opcional não é usada como prova de conciliação nem exclui uma linha que esteja na lista oficial.
- A atualização do protótipo revelou e corrigiu outra falha: o detalhe de recebíveis parava porque a consulta tinha dois campos chamados `payment_method`. O nome associado à forma de pagamento agora tem alias próprio, eliminando a ambiguidade no banco real.
- A auditoria da tela reaberta encontrou um elo faltando entre o worker e a janela Majucau: `WailsDashboardSnapshot` descartava `receivables_by_method`. O backend já fazia o cálculo, mas os cards e a legenda recebiam traços. O DTO do aplicativo agora encaminha o campo, com teste de mapeamento e serialização.
- A conferência seguinte encontrou a divergência entre a soma por forma e “TOTAL A RECEBER”: o total de uma única origem era deduplicado contra registros da outra origem que não estavam atualizados. O cálculo do subtotal Bling agora usa seus registros elegíveis sem deduplicar contra uma origem Nuvem Pago desatualizada; a distribuição usa a mesma seleção da origem atual e aplica a deduplicação cruzada apenas quando ambas estão atualizadas. Um teste PostgreSQL verifica ambos os cenários e exige que PIX + boleto + cartão + não identificados feche exatamente com “TOTAL A RECEBER”.
- As listas do dashboard aceitam até 10.000 linhas por tipo, dentro do limite de 16 MiB do snapshot. A lista de recebíveis agora prioriza vencimentos a partir da data-base e depois os atrasados mais recentes, para que milhares de títulos antigos não ocultem as semanas selecionadas. O detalhamento por período usa a mesma lista e os valores dos cards são recalculados nela.
- O nome da forma de pagamento é mapeado no backend para somar valores líquidos de PIX, boleto, cartão e não identificados sobre o conjunto completo deduplicado. Os três cards inferiores e o gráfico usam esses mesmos totais, sem depender do limite de 200 linhas da janela de detalhes.
- “Ver detalhes” dos outros cards permanece acionável. Quando o snapshot não possui uma lista de origem para aquele indicador, a janela informa essa ausência e não fabrica linhas.
- O gráfico de distribuição permanece na T03 e agora mostra a participação por forma de recebimento, em valor líquido. “Não identificados” reúne as linhas sem uma forma reconhecida como PIX, boleto ou cartão. Quando não há dados atuais, o círculo fica neutro e não sugere percentuais.
- A distribuição exibida na T01 usa a mesma agregação de Contas a Receber da T03 e compartilha o período enquanto a navegação permanece aberta. Ela mostra PIX, Boletos, Cartão e Não identificados, sem usar saldo bancário do Itaú ou categorias genéricas de conciliação.
- Os cards “Ambíguos” e “Chargebacks” foram removidos da faixa inferior. PIX, Boletos e Cartão permanecem com valores líquidos e detalhes sob demanda.

## Validação

Os itens desta seção registram verificações anteriores à revisão do card
“TOTAL RECEBIDO” em 21/11. Eles cobrem a implementação antiga e não provam que
o card atual esteja recebendo os valores reais; ver a seção “Regra atual” abaixo.

- O teste de integração existente foi atualizado para exigir o snapshot oficial de conciliação e conferir que apenas IDs presentes nele entram nos totais, mesmo com `situacao` opcional ausente.
- `go test ./internal/dashboard -count=1` passou; os testes focados de sincronização/normalização do Bling passaram.
- `npm test -- --run src/T03ReceivablesDetails.test.tsx` cobre o intervalo De/Até, os totais líquidos por forma, os detalhes sob demanda, o espelhamento T01/T03 e a ausência dos cards Ambíguos e Chargebacks.
- `npm run build` passou (TypeScript e Vite).
- Teste da camada Wails confirma o encaminhamento e a serialização de `receivables_by_method`.
- `go test ./internal/dashboard -run TestReadStreamSummaryPostgresRequiresNormalizedDailyStages -count=1` passou contra o banco isolado do protótipo; a divisão por forma reconcilia com o total no cenário de integração.
- A versão local da T03 foi reaberta para conferência visual; a aprovação final da responsável ainda está pendente.

## Estado da sincronização e limite observado

- A tabela principal de títulos fica recolhida. PIX, Boletos e Cartão mantêm a ação “Ver detalhes”; Ambíguos e Chargebacks não aparecem. A primeira reabertura revelou o DTO Wails sem a divisão calculada; uma conferência seguinte também apontou a diferença de escopo entre a origem atual e a desatualizada. Ambas as falhas foram corrigidas. Na T03 reconstruída, “TOTAL A RECEBER” e o total do gráfico são R$ 363.381,42; PIX R$ 26.372,06 + Boletos R$ 74.391,26 + Cartão R$ 222,79 + Não identificados R$ 262.395,31 = R$ 363.381,42. Essa tela mostra o snapshot local datado de 15/11/2026 11:03; a conferência não acionou uma nova sincronização do Bling.
- O botão de atualização foi acionado durante a conferência. A tentativa atual do Bling falhou para recebíveis com `BLING_API_SCOPE_INSUFFICIENT` (0 recebíveis lidos) e terminou parcial; por isso, a tela conserva o último snapshot publicado, datado de 15/11/2026 02:13. Não considerar esse snapshot como uma nova importação bem-sucedida.
- Histórico anterior à regra atual: após a correção da consulta SQL ambígua (`payment_method`), o snapshot do dashboard voltou a carregar no protótipo. O card antigo usava IDs do snapshot oficial de conciliação e mostrava R$ 0,00 quando não havia entrada conciliada. Essa causa não explica o recebido atual e essa implementação não deve ser reutilizada.
- Para que a atualização diária produza novos recebíveis, a conexão precisa ter o escopo de leitura de contas a receber. A conexão atual não o concedeu; será necessário reautorizar a integração com esse escopo antes de declarar os novos valores como atualizados.
- O botão “Atualizar dados da tela” agora preserva e mostra o motivo de uma atualização parcial. Para o erro de escopo, informa que a leitura de Contas a Receber não foi autorizada, que esses valores continuam vindo da última atualização concluída e que a conexão precisa ser reautorizada. Teste dedicado em `App.test.tsx` passou (38 testes do arquivo) e `npm run build` passou.
- Histórico de implementação anterior: a atualização da T03 chamava Contas a Receber, Caixa e Bancos, conciliação, formas de pagamento e contas financeiras. Caixa e conciliação não são a fonte do card recebido sob a regra atual; o card precisa da carga de liquidações de Contas a Receber.
- A legenda do gráfico explica PIX, boletos, cartão e não identificados com os totais líquidos recebidos no snapshot. O círculo permanece neutro quando esses dados estão indisponíveis. Os cards “Ambíguos” e “Chargebacks” foram removidos da T03 conforme pedido.

## Pendência de aprovação

A T03 ainda não está pronta para aprovação visual: o card “TOTAL RECEBIDO” segue sem valor real porque a sincronização API não preenche `receipts`. A autorização e a leitura de liquidações são dependências abertas; não declarar a tela concluída até validar os valores e detalhes.

Os resultados da T02 e a sincronização Bling permanecem conforme o estado documentado no README; esta evidência não declara a carga de Contas a Pagar atualizada nem a T02 homologada.

## Auditoria do recorte “EM ATRASO” — 21/11/2026

A leitura do código atual confirmou que o card e o detalhe filtram títulos em aberto por `vencimento < De`. Esse predicado inclui qualquer título anterior ao início selecionado, mesmo que esteja anos antes do intervalo exibido; o campo `Até` não participa do cálculo do atraso. Isso explica a lista histórica extensa observada, mas não define por si só qual regra a responsável quer para o card. A escolha entre “todos em aberto vencidos até a data final” e “somente vencimentos dentro de De/Até” foi solicitada antes de alterar os números. Até a resposta, não mudar a regra financeira nem declarar a correção pronta.

## Correção confirmada do intervalo de atraso — 22/11/2026

A responsável escolheu “De e Até”: o card e seu detalhe incluem somente recebíveis com saldo em aberto cujo vencimento esteja dentro do intervalo selecionado e já tenha passado na data atual. O card e a janela usam a mesma lista e o mesmo total líquido. Títulos anteriores ao início do intervalo e vencimentos futuros são excluídos.

Implementação: `mockupDashboard.tsx` aplica `due_date >= De`, `due_date <= Até` e `due_date < hoje` tanto para a lista do card quanto para o detalhe. Teste automatizado fixa a data de referência e confere o intervalo, o total e os registros mostrados. Esta mudança corrige o recorte; não resolve a pendência separada de recebimentos efetivos sem fonte/API.

## Regra revisada e auditoria do card “TOTAL RECEBIDO” — 21/11/2026

A responsável esclareceu que receitas e despesas devem ser determinadas,
respectivamente, pelos relatórios de Contas a Receber e Contas a Pagar. Portanto,
o card “TOTAL RECEBIDO” da T03 não pode usar Caixa e Bancos; essa tela é a fonte
do saldo. O período De/Até deve filtrar os títulos realmente recebidos, usando
a data de liquidação e o valor líquido efetivamente recebido, e o detalhe deve
reproduzir exatamente os registros incluídos no total.

Auditoria do banco PostgreSQL isolado do protótipo em 21/11/2026: existiam 15.087
recebíveis Bling com status `PAID`, mas a tabela `receipts` tinha zero registros.
O código foi alterado para ler card e detalhes de `receipts`, porém a carga API
continua sem gravar recebimentos nessa tabela. A normalização dos títulos pagos
não persiste data de liquidação nem valor líquido recebido. O JSON RAW atual
desses títulos contém chaves de título como `valor`, `saldo`, `situacao` e
`vencimento`, mas não contém campo de liquidação nas linhas armazenadas. Logo,
status `PAID` sozinho não prova a data nem o valor líquido.

**Estado:** a regra anterior de Caixa e Bancos está supersedida; a leitura de tela
foi ligada a `receipts`, mas falta a extração e persistência API, além da prova de
correspondência com o relatório. Não usar vencimento, valor bruto, nem conciliação
bancária como estimativa do recebido.
**Contrato oficial verificado em 21/11/2026:** `GET /contas/receber` aceita
`tipoFiltroData=R` e situação `2` (recebido). A lista documentada contém situação,
vencimento, valor, contato e forma de pagamento, mas não documenta um campo de
valor líquido recebido ou data de liquidação na linha. O detalhe da conta liga
IDs de borderôs; o borderô tem data e itens com `valorPago`, `tarifa`, `juros`,
`desconto` e `acrescimo`, mas a documentação não explica a fórmula que faz esses
campos corresponderem ao “Recebido” líquido do relatório nem identifica a conta
receber em cada item de pagamento. A API documenta a busca, mas isso, sozinho,
não prova que já conseguimos reproduzir o relatório na tela. Fonte: [Referência
oficial da API Bling](https://developer.bling.com.br/referencia).

Próximas etapas: confirmar a autorização de leitura de Contas a Receber (a última
atualização observada registrou `BLING_API_SCOPE_INSUFFICIENT`); ler, em carga
separada, títulos pagos por data de recebimento; inspecionar respostas RAW
sanitizadas de contas e borderôs; confirmar com linhas reais do relatório como
data, líquido, taxas, ajustes e baixas parciais se associam; persistir cada baixa
em `receipts`; fazer o card e o detalhe usarem o mesmo conjunto De/Até; e fechar
a soma com o relatório antes da aprovação visual. Não presumir fórmula nem
mostrar total inventado enquanto essa correspondência não estiver provada.

## Correção de origem do card — 21/11/2026

A T03 não deve derivar “TOTAL RECEBIDO” dos movimentos conciliados. O código
local transmite a métrica de disponibilidade e linhas de `receipts`, mantendo
`receipts_month` e Caixa e Bancos inalterados para os indicadores de tesouraria.
Quando houver dados, `Amount` deve corresponder à coluna “Recebido” e
`ReceiptDate` à “Liquidação”; De/Até filtra a liquidação. Card e modal somam as
mesmas linhas e o modal mostra data, cliente, documento, forma e líquido recebido.
Isso ainda não produz o valor real: a carga automática não preenche `receipts`,
e a correspondência com a API e o relatório continua sem validação.

Validação automatizada desta correção: testes direcionados Go de dashboard,
integração Bling e fronteira Wails; teste da T03 com uma entrada bancária de
R$ 999,99 e um recebimento reportado de R$ 125,00, comprovando que o card e o
detalhe usam R$ 125,00 da Contas a Receber; typecheck frontend.

Limite atual: a auditoria local encontrou zero linhas em `receipts`. O importador
existente entende o campo “Recebido” do relatório, mas a sincronização API diária
ainda não alimenta essa tabela. Portanto, esta entrega não corrige a ausência do
valor real no card. Mostrar zero, bruto ou saldo bancário no lugar do recebido
desconhecido seria incorreto. A homologação financeira continua pendente.

## Conferência visual do relatório “Recebidas” — 21/11/2026

Na sessão autenticada do Bling, o filtro **Contas a Receber → Recebidas** foi
aplicado para o intervalo exibido de 01/10/2026 a 31/12/2026. A listagem retornou
2.670 títulos e mostrou as colunas **Liquidação**, **Valor taxa**, **Valor**,
**Líquido** e **Situação**. O painel lateral informou valor total de R$ 706.272,12
e taxas totais de R$ 14.049,71. As linhas exibidas confirmaram valores líquidos
próprios por recebimento (por exemplo, em uma linha: bruto R$ 210,33, taxa
R$ 7,27 e líquido R$ 203,06); não se usou esse exemplo para estimar o total.

Esta observação confirma que há recebimentos reais no relatório do Bling e que
a tela de origem apresenta data de liquidação e valor líquido por linha. Ela não
homologa o total do card Majucau: a API conectada ao aplicativo ainda falha na
leitura desse recurso por falta de escopo e o banco local ainda não contém linhas
normalizadas em `receipts`. O card fica sem valor por essa lacuna de ingestão;
não porque o relatório do Bling esteja vazio. A reconexão autorizada com leitura
de Contas a Receber continua sendo o próximo passo para a carga automática.

**Pré-requisito da reconexão:** a documentação oficial do Bling informa que os
escopos de dados acessíveis são definidos na lista de escopos do aplicativo
integrador e que o token resultante registra os escopos autorizados. Portanto,
repetir apenas o botão de atualização não concede essa permissão: o responsável
pelo aplicativo precisa habilitar leitura do recurso financeiro Contas a Receber
na configuração do app e, em seguida, a usuária precisa autorizar a conexão do
Majucau novamente. O fluxo OAuth do Majucau não envia um `scope` diferente no
link de autorização; o Bling usa o escopo já cadastrado no aplicativo. Fonte:
[Cadastro e escopos de aplicativos Bling](https://developer.bling.com.br/aplicativos).

## Correção do intervalo de atraso — 22/11/2026

A responsável confirmou que “Em atraso” deve obedecer ao intervalo `De` e `Até`. O card e a janela de detalhes agora usam apenas títulos ainda abertos/parcialmente pagos com vencimento dentro do intervalo e anterior à data atual; o card e o detalhe somam a mesma lista. A definição do saldo restante foi confirmada posteriormente e passou a vir de `open_balance`. Testes direcionados da T03 passaram dentro dos 50 testes de interface executados.

Regra monetária confirmada pela responsável em 22/11: “Em atraso” usa o saldo restante informado pela origem (`open_balance`) se existir algum título parcialmente pago. A responsável esclareceu que **não há títulos pagos parcialmente na lista atual**; por isso, esse tratamento condicional não muda os valores atuais. A API transmite o saldo restante para a T03 para que uma eventual ocorrência futura não seja confundida com o valor líquido original. Se uma futura linha parcial não trouxer esse campo, o card fica indisponível em vez de substituir o saldo ausente pelo líquido original.
