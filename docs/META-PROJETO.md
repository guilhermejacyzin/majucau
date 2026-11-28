# Meta do Majucau

## Estado mais recente — 28/11/2026

Leia primeiro a [passagem operacional de 28/11](evidence/PROJECT-STATE-HANDOFF-2026-11-28.md);
ela supersede a passagem de 23/11 para o estado corrente e corrige um
diagnóstico incompleto. A tela DRE vazia observada em 23/11 foi aberta pelo
executável diretamente. O fluxo suportado é `scripts/start-prototype.ps1`,
que prepara worker, conexão temporária e PostgreSQL isolado. Hoje foram
confirmados os arquivos locais do PostgreSQL 18, a credencial DPAPI e o
cofre; a instância isolada estava parada, sem worker ativo. A DSN não estar
definida no ambiente global é esperado, pois o inicializador a injeta apenas
nos processos que abre. O snapshot financeiro não foi consultado e o
protótipo não foi aberto por esse fluxo nesta verificação; ainda não é
possível afirmar que os dados esperados aparecem ou que a base está vazia.

A cópia correta ainda precisa ser aberta e conferida antes de excluir qualquer
executável. T03 Recebido continua sem homologação após a última tentativa
registrada de API retornar HTTP 403 em Borderôs e Contas Financeiras. Os
relatos de datas fora do período em T03/T04 ainda precisam ser reproduzidos
na instância conectada. A DRE não tem valores reais homologados. Nenhuma
dessas telas foi validada nesta atualização documental.

A responsável também relata que T03/T04 continuam mostrando resultados de
datas fora do período do painel e dados antigos. O código contém filtro
inclusivo De/Até por vencimento e detalhes derivados das mesmas linhas, mas
essa reclamação ainda precisa ser reproduzida na instância que ela vê. T03
Recebido permanece sem valor confirmado: a última leitura falhou com HTTP 403
em Borderôs e Contas Financeiras. Não tratar indisponível como zero nem usar
saldo bancário como substituto.

A documentação atualizada não declara T03, T04 ou DRE homologadas. Próximas
ações: identificar o binário e worker compatíveis com o banco de dados
esperado; confirmar a existência/identidade do snapshot; reproduzir os
intervalos incorretos em T03/T04; resolver a autorização para Recebidos; depois
concluir a DRE conforme o manual e apresentar a memória de cálculo. O registro
detalhado, com evidências e ordem de trabalho, está no documento de passagem.

## Ordem e situação da T06 → T03 — 22/11/2026

A responsável determinou concluir a DRE antes de voltar ao card **TOTAL RECEBIDO**
da T03 e confirmou que não há títulos pagos parcialmente. A execução completa
mais recente no worker terminou parcialmente: 10.363 títulos de Contas a Pagar
foram lidos, mas 76 permanecem sem categoria (`BLING_CATEGORY_INCOMPLETE`); o
recurso Contas contábeis foi recusado por falta de escopo (`BLING_API_SCOPE_INSUFFICIENT`).
A nova extração de Contas a Receber não aconteceu porque a atualização manual
reutilizou uma correlação e pulou a fonte já publicada. O código foi corrigido
para cada atualização manual gerar uma correlação nova e a retomada agendada
ignorar tentativas antigas quando já começou uma atualização integral mais
recente. `go build ./...` passou; o worker e a janela do protótipo ainda não
foram reconstruídos/reabertos com essa versão.

A T06 não tem snapshot calculado com dados reais. O CMV/CMP ainda depende da
posição e custo por SKU em 09/01/2026 e da reconciliação do estoque; categorias
e cobertura dos relatórios também precisam fechar antes de calcular. O card de
recebidos da T03 ainda não tem valor homologado. **Atualização de implementação
em 22/11/2026:** o normalizador foi alterado para buscar pela API os borderôs
dos títulos recebidos e gravar o líquido no ledger `receipts`; o dashboard pode
selecionar essa origem. Isso ainda não está homologado: só há testes unitários
com payload sintético, falta comparar com o relatório de 01/11–18/11, e a
integração PostgreSQL não pôde ser executada neste checkout. O protótipo também
precisa ser reconstruído e aberto depois de publicar o código. Não tratar os
zeros por falta de carga como totais verdadeiros, nem encerrar T06. Evidência detalhada:
[`DRE-SOURCE-READINESS-2026-11-22.md`](evidence/DRE-SOURCE-READINESS-2026-11-22.md).

Atualização de implementação em 22/11: a memória do pacote agora tem um método
específico para persistir o waterfall do manual (`ExecuteReference`), evitando
gravar por esse caminho a DRE contábil genérica. A compilação e os testes focados
Go passaram; a integração PostgreSQL foi ignorada por falta de
`MAJUCAU_TEST_DATABASE_URL`. O método ainda não está chamado pelo worker e não
substitui o importador de fatos, a gravação de origem/contribuições ou a
execução DRE real. A janela em execução continua sem essa versão até rebuild e
reabertura controlada.

### T03 — Contas a Receber: detalhes ligados aos cards — 15/11/2026

**Regra revisada em 21/11/2026:** o card “TOTAL RECEBIDO” da T03 usa somente
recebimentos efetivos de Contas a Receber, pela data de liquidação e pelo valor
líquido “Recebido” do relatório. De/Até filtra o card e o detalhe, que precisam
somar e listar as mesmas linhas. Caixa e Bancos continua sendo a origem do saldo,
nunca do card recebido. O código da tela agora lê `receipts`, abastecida pelo
importador do relatório de recebimentos do Bling, e não `cash_movement_rows`.
Auditoria local anterior encontrou 15.087 títulos `PAID`, mas nenhuma linha em
`receipts`; status pago, valor bruto e vencimento não bastam para reconstruir a
data nem o líquido. Portanto, a tela fica sem valor confirmado quando não há
importação normalizada do relatório. A ligação visual e o cálculo sobre o
relatório estão implementados; a carga automática de recebimentos por API e a
conferência contra um relatório real continuam pendentes antes da homologação.

Por solicitação da responsável, a T03 foi iniciada antes da homologação final da
T02. A tabela de recebíveis saiu da página principal e é aberta pelo card
“TOTAL A RECEBER”; o card “EM ATRASO” abre a mesma lista filtrada pela data-base.
“TOTAL RECEBIDO” substituiu a conciliação; a regra antiga usava os movimentos
conciliados de Caixa e Bancos para compor o total mensal, com os mesmos critérios
do detalhe. Essa regra foi posteriormente revisada em 21/11/2026 e não vale mais;
veja a decisão registrada acima.
Uma implementação anterior usava a lista de IDs conciliados de Caixa e Bancos
no card “TOTAL RECEBIDO”; essa regra foi revogada em 21/11/2026. A lista de
recebimentos já não deve ser derivada dessa conciliação. Para detalhes da
auditoria e do estado atual, consulte
[`evidence/T03-RECEIVABLE-DETAILS-2026-11-15.md`](evidence/T03-RECEIVABLE-DETAILS-2026-11-15.md).

O gráfico foi definido para mostrar a distribuição do valor líquido por forma
de recebimento: PIX, boleto, cartão e não identificados. O backend calcula os
totais sobre os recebíveis completos deduplicados; os cards PIX, Boletos e
Cartão usam as mesmas métricas. O gráfico não soma valores na tela e permanece
neutro quando a origem não fornece dados atuais. Ambíguos e Chargebacks foram
removidos da tela conforme a solicitação; permanecem apenas as categorias
financeiras usadas no gráfico e nos cards de forma de recebimento.

“TOTAL RECEBIDO” deve acompanhar o período De/Até escolhido na T03 e somar o
líquido recebido pela data de liquidação; o detalhe deve listar as mesmas linhas.
O código consulta `receipts`, porém a carga API ainda não preenche essa tabela,
e a última tentativa de sincronização foi bloqueada por falta de escopo. Assim,
o valor continua sem aparecer e a funcionalidade não está concluída nem aprovada.
Não trocar por total bruto, saldo bancário ou conciliação. O histórico e os
próximos passos estão registrados em
[`evidence/T03-RECEIVABLE-DETAILS-2026-11-15.md`](evidence/T03-RECEIVABLE-DETAILS-2026-11-15.md).

### Correção de renovação OAuth em detalhes de Contas a Pagar — 09/11/2026

A investigação da carga real identificou que o adapter renovava o token nas
listas do Bling, mas não nas leituras de detalhe de título. Quando o token
expirou durante a preparação de Contas a Pagar, a carga falhou em 67/104 páginas
sem publicar. Corrigi o caminho de detalhe para renovar com o callback protegido
e repetir o GET uma vez; acrescentei testes para renovação bem-sucedida e falha
segura. Depois, uma leitura manual revelou que o worker cancelava `bling.sync`
em 10 segundos, embora o aplicativo permitisse 2 minutos. Alinhei os prazos da
leitura filtrada e do refresh completo em até duas horas nos dois lados do IPC.
O verificador completo passou após essas alterações. Ainda falta reconstruir e
reabrir o protótipo com a última correção, executar a carga real completa e
validar os totais da T02 antes de pedir aprovação ou iniciar T03.

Evidência: [`T02-PAYABLE-DETAIL-401-REFRESH-2026-11-09.md`](evidence/T02-PAYABLE-DETAIL-401-REFRESH-2026-11-09.md).

### Correção da receita líquida zerada na T02 — 09/11/2026, 02:33 BRT

Conferi o protótipo real na T02 e identifiquei por que a receita aparecia como
R$ 0,00: a leitura mais recente de Contas a Receber foi salva, mas a atualização
completa expirou durante Contas a Pagar antes de salvar as formas de pagamento.
O cálculo exigia taxas da mesma execução e transformava ausência de taxa em
zero. Na janela 22–28/11, a lista do Bling tem 146 títulos, R$ 45.482,22 brutos;
com a última configuração de taxas válida, o líquido calculado é R$ 43.790,66,
exatamente o total líquido mostrado no relatório enviado pela responsável.

Corrigi a seleção para usar a tabela de taxas oficial mais recente que terminou
com sucesso, vinculada à mesma conta Bling, mesmo que pertença à execução
anterior. Também movi a atualização rápida de taxas e identidades de contas para
antes da hidratação longa de Contas a Pagar. A fórmula financeira e as telas
aprovadas não mudaram. Testes focados de dashboard/PostgreSQL, integração Bling
e worker passaram. Às 02:36 reconstruí e abri o protótipo atualizado; a T02
mostra R$ 43.790,66 de entradas líquidas e -R$ 25.275,71 de saídas para
22–28/11, iguais aos relatórios enviados. A última carga de Contas a Pagar não
terminou: o lote novo foi `FAILED`/`RAW_ONLY` às 02:14, e a tela preserva o
último lote normalizado. Outras semanas e uma carga completa ainda precisam de
conferência. T02 segue aberta para aprovação; T03 aguarda.

Evidência: [`T02-RECEIVABLE-NET-VALUE-ROOT-CAUSE-2026-11-09.md`](evidence/T02-RECEIVABLE-NET-VALUE-ROOT-CAUSE-2026-11-09.md).

### Estado real da T02 — carga completa interrompida pelo limite antigo — 09/11/2026, 02:18 BRT

Abri o aplicativo nativo Majucau e conferi a tela real pela árvore de
acessibilidade. Ela está na T01 — Visão Executiva. A sincronização exibida é de
09/11 às 01:58. O saldo mostrado é R$ 62.548,33, mas A Receber aparece como
R$ 0,00, A Pagar como -R$ 688.071,73 com indicação “Parcial”, e as semanas do
gráfico mostram receitas zeradas e saldos “—”. Esses resultados não estão
homologados e não devem ser tratados como corretos.

A leitura oficial anterior terminou sem publicar a carga completa às 02:14:12.
Contas a Receber terminou com 15.155 registros e o endpoint de movimentos
conciliados com 3.162. Contas a Pagar leu 104 páginas (10.301 registros), mas
a preparação dos detalhes alcançou apenas a página 19 de 104 às 02:13:31. O
processo expirou no limite de 30 minutos; a publicação completa e atômica não
ocorreu. A leitura geral de Caixa ficou `PARTIAL` por
`BLING_CASH_MOVEMENT_STATUS_MISSING`, uma pendência separada.

**Correção registrada em 15/11:** essa pendência foi causada pela interpretação
incorreta de `situacao` como prova de conciliação. No contrato oficial, `R`
significa registro ativo; conciliação é outro filtro. O normalizador agora envia
`situacao=R` explicitamente e usa `situacaoConciliacao=1` para registrar IDs
conciliados. Campo `situacao` ausente no payload não deve, por si só, marcar a
carga como parcial. Consulte a evidência T03 de 15/11.

O commit `9384758` já está no GitHub e eleva para duas horas o prazo da chamada
completa compartilhado entre aplicativo e worker. O processo que ainda está
aberto usa a versão antiga. Também corrigi localmente a classificação da causa:
cancelamento e prazo excedido durante a preparação não devem ser registrados
como erro de normalização. O teste focado de integração Bling passou. Essa
correção de código ainda precisa de commit/push e da build nova.

Próxima ação: encerrar ordenadamente a instância antiga, reconstruir aplicativo
e worker, reabrir o protótipo e executar uma única carga completa. Depois,
conferir os valores das semanas com Contas a Receber pelo líquido, Contas a
Pagar e saldo conciliado do Itaú. A T02 não está homologada; T03 aguarda sua
aprovação visual e numérica.

Evidência: [`T02-FULL-REFRESH-TIMEOUT-2026-11-09.md`](evidence/T02-FULL-REFRESH-TIMEOUT-2026-11-09.md).

### Correção T02 — deslocamento de um dia no fluxo — 09/11/2026

Identifiquei e corrigi a causa concreta que fazia o fluxo começar no dia
anterior. A leitura já recebia a data comercial de São Paulo normalizada como
meia-noite UTC e a convertia novamente para São Paulo; isso mudava a data para
21h do dia anterior. Agora a T02 preserva a data comercial já calculada. Um
teste PostgreSQL reproduz a data de negócio e confirma que a primeira linha do
fluxo começa em 19/10, sem incluir 18/10. A checagem também confirma a mesma
origem para as faixas de 30 e 60 dias.

No mesmo trabalho, apliquei a migration 000024 e os privilégios no banco
isolado do protótipo; a verificação de privilégios passou. Ajustei o teste de
integração para refletir os dados que ele próprio configura: a forma de
pagamento selecionada nessa etapa tem taxa zero, portanto não deve descontar
taxa de outro título do cenário. Os testes do pacote e o teste PostgreSQL
passaram.

**Estado de conferência:** abri a T02 no protótipo local. Tabela e gráfico
apresentam as mesmas nove semanas, de 09/11/2026 a 08/01/2027. O último dado
salvo exibido é de 09/11/2026 às 00:11; ainda não foi executada uma nova
sincronização real nesta conferência. O saldo-base aprovado continua sendo
R$ 62.548,33 em 06/11; a API só pode atualizá-lo com movimentos do Itaú que
apareçam em uma execução normalizada de conciliação. A revisão visual da
responsável ainda está pendente; a T02 não está homologada e a T03 não começou.

Evidência: [`T02-BUSINESS-DATE-SHIFT-2026-11-09.md`](evidence/T02-BUSINESS-DATE-SHIFT-2026-11-09.md).

### Estado atualizado — comando “Atualizar” ligado à carga oficial — 08/11/2026

A ação do cabeçalho agora solicita uma sincronização completa e somente de
leitura do Bling pelo worker. Ela não apenas relê o snapshot local: a nova
requisição tem identificador próprio, aguarda com o mesmo bloqueio da rotina
diária, executa as mesmas fontes oficiais e, ao concluir, manda a interface
reler o snapshot. O botão indica andamento, evita repetição simultânea e mostra
aviso verdadeiro quando alguma etapa falha. O caminho respeita os dados
sensíveis no worker e não muda desenho nem regra financeira.

Foram incluídos testes no app/IPC/worker e na interface. A auditoria também
corrigiu o limite IPC do worker: dez minutos somente para `bling.refresh`,
mantendo dez segundos nos demais métodos. `scripts/verify.ps1` passou após essa
correção, incluindo os 75 testes de interface e o build de produção. Isso
confirma a implementação, não a sincronização com a conta
real: ainda é preciso executar Atualizar no protótipo e comparar as telas Bling
na mesma semana. Portanto, os números reais ainda não estão homologados.
BK-062 continua em conferência (30% estimado) e o projeto segue em 12,3%
estimado. Em 09/11/2026, a janela nativa real foi reaberta. Ela mostra a T01
com dados e última sincronização às 23:58 de 08/11, ainda sem comprovar uma
carga nova. Uma execução oficial de leitura está em andamento; não há novo
resultado validado ainda. A página local antiga do navegador recusava conexão,
mas o app nativo abriu pelo roteiro oficial. T03 só começa após aprovação de
T02. Evidência:
[`T02-UPDATE-ACTION-IMPLEMENTATION-2026-11-08.md`](evidence/T02-UPDATE-ACTION-IMPLEMENTATION-2026-11-08.md).

### Regra vigente T02 — títulos das telas de origem — 08/11/2026

Gisele determinou que a T02 use os mesmos títulos e datas de vencimento das
telas Contas a Receber e Contas a Pagar. A receita usa o líquido da lista do
Bling, calculado com as taxas oficiais da forma de pagamento sincronizadas na
mesma execução. A T02 não soma novamente o arquivo externo Nuvem Pago porque
esses recebimentos já aparecem na lista do Bling. Despesas usam os saldos em
aberto de Contas a Pagar; ambas as séries incluem todas as contas financeiras e
não filtram pelo banco associado. O saldo atual e a abertura semanal usam
somente o último saldo conciliado do Itaú. Não usar o relatório preparado
“Fluxo de Caixa”, prazo/float, nem o rótulo “Parcial”.

A auditoria de código corrigiu duas causas da receita incorreta: deduplicar
linhas Bling contra a cópia externa Nuvem Pago e somar o bruto sem taxas. Os
testes Go completos e o build dos comandos passaram. O teste PostgreSQL real
não rodou por falta de `MAJUCAU_TEST_DATABASE_URL`, e a comparação dos 146
títulos (R$ 43.790,66 líquidos) com a semana 22/11–28/11 ainda não foi feita no
protótipo atualizado. Portanto, a correção de código está pronta para
conferência; T02 não está homologada. BK-062 segue em 30% até a comparação real.
Registro: [`T02-RECEIVABLE-PAYABLE-SOURCES-2026-11-08.md`](evidence/T02-RECEIVABLE-PAYABLE-SOURCES-2026-11-08.md).
### Auditoria da diferença nas despesas semanais da T02 — 08/11/2026

Abri a T02 do protótipo web: ela está sem snapshot e não mostra dados. Na janela
Wails, confirmei que 22/11–28/11 mostra -R$ 27.012,27; -R$ 101.721,05 pertence
à faixa seguinte, 29/11–05/12. O relatório salvo do Bling para 08/11–30/11
mostra 29–30/11 como período parcial; os R$ 1.068,87 nessa faixa são receitas,
não despesas. Uma captura anterior tem a semana completa em -R$ 57.445,14, mas
usa duas contas financeiras e não serve como comparação final sem confirmar
filtros idênticos.

A auditoria está documentada em
[`T02-OUTFLOW-MISMATCH-AUDIT-2026-11-08.md`](evidence/T02-OUTFLOW-MISMATCH-AUDIT-2026-11-08.md).
O código soma movimentos de caixa e títulos em aberto sem uma identidade
comum para deduplicar entre fontes; isso é um risco, não a causa comprovada
desta diferença. Não alterei valores nem regras financeiras. Falta comparar
29/11–05/12 com os mesmos filtros e decompor cada parcela por origem antes de
corrigir. T02 segue em validação; gráfico visual aprovado. BK-062 permanece em
30% (70% restante) e o projeto em 12,3% (87,7% restante).

### Correção do eixo inferior do gráfico — 08/11/2026

A análise corrigiu uma interpretação anterior: o gráfico é semanal e cada
ponto representa uma faixa, não um dia. Deve haver um rótulo de intervalo em
uma linha por ponto. A faixa inicial pode ser parcial conforme a data de início
escolhida; as seguintes seguem domingo a sábado. Em séries curtas, o rótulo usa
datas completas; em séries densas, abrevia para DD/MM–DD/MM, mantendo o período
completo no detalhe/tooltip. O rótulo foi reposicionado para não ser cortado na
base. Naquele registro, a conferência visual ainda pendia; Gisele depois conferiu e aprovou o gráfico em 08/11/2026. Continuam pendentes a validação dos dados e do saldo. BK-062 segue em 30% concluído, 70% restante; projeto 12,3% concluído, 87,7% restante.
T03 só começa após aprovação da T02.

Gisele esclareceu que o exemplo também exige um marcador vertical no ponto
selecionado pelo ponteiro. A T02 agora mostra essa linha de referência da
parte superior à inferior da área do gráfico, alinhada com as séries, enquanto
mantém o tooltip rotulado (Despesas, Receitas, Saldo). Testes focados passaram;
a responsável confirmou “Ok, deu certo!” em 08/11/2026. Esse aceite cobre o
comportamento visual semanal e a linha vertical; não homologa os valores nem o
saldo. BK-062 continua em 30% concluído (70% restante), e o projeto em 12,3%
concluído (87,7% restante). T03 aguarda o fim da T02.

### Saldo atual e menor saldo Itaú — 08/11/2026

Estado real em 08/11/2026: a auditoria encontrou que `situacao=R` significa
“registrado”, não “conciliado”. O código local agora inclui uma consulta
separada com o filtro oficial `situacaoConciliacao=1`, grava os IDs conciliados
por execução e só deve avançar o saldo usando a base aprovada do Itaú e esses
movimentos. A migration 000024, os privilégios e a leitura do dashboard estão
no checkout, mas ainda não foram aplicados/validados numa carga real. A captura
mais recente também mostrou que os rótulos de data do gráfico continuavam
cortados mesmo após a primeira quebra de linha. Agora o dia inicial e final
são elementos SVG separados, centralizados em linhas distintas, enquanto a
faixa completa continua acessível. Os testes verificam as duas linhas e a
margem inferior do SVG em T01 e T02.
O filtro continua começando em 08/11. A suíte frontend passou com
73 testes, o lint/build do frontend e os testes Go focados também passaram.
A captura da janela Wails expirou, embora o aplicativo estivesse aberto; por
isso, a confirmação visual final do eixo na T02 ainda depende de inspeção na
tela. Depois da captura enviada, compilei e iniciei outra versão Wails com os
rótulos em duas linhas. A prévia local no navegador também está na T02, mas não
recebe o snapshot do banco local e, por isso, aparece sem dados. A pasta intermediária
`frontend/dist/` foi preservada porque a proteção do ambiente bloqueou a remoção;
ela está registrada em `docs/evidence/GENERATED-OUTPUT-RETENTION-2026-11-08.md`.
A migration 000024 ainda
não foi aplicada e a sincronização real não
foi validada. Portanto, não declarar T02 concluída nem que todos os valores
estão homologados. BK-062 permanece em 30% (70% restante) e o projeto em 12,3%
(87,7% restante). Depois da revisão/aprovação
da T02, a próxima tarefa será T03 — Contas a Receber. Evidência:
[`T02-LAST-ITAU-BALANCE-API-2026-11-08.md`](evidence/T02-LAST-ITAU-BALANCE-API-2026-11-08.md).

### Correção visual e saldo semanal da T02 — 08/11/2026

Na T02, retirei o link “Ver fluxo completo” do gráfico e, do quadro Semana
Crítica, os itens riscados “Posição de caixa da semana: SEM DADOS” e “Ver
detalhes”. O gráfico voltou à altura maior usada antes da redução (235 px de
área de desenho; painel com altura mínima de 400 px). O alerta existente da
T02 ficou compacto e vermelho; demais alertas não foram alterados.

A tabela não exibe mais a linha “Ajuste de saldo”. O saldo semanal é calculado
com precisão decimal como saldo inicial + receitas − despesas; o saldo final
de cada semana inicia a seguinte. Se faltar saldo inicial confirmado, o saldo
permanece indisponível em vez de estimado. No gráfico, receitas são azuis,
despesas vermelhas e saldo laranja; resultados negativos recebem destaque
vermelho, inclusive no eixo e na legenda flutuante. O saldo atual continua
separado e usa somente Caixa e Bancos → Itaú.

O eixo do gráfico ganhou margem inferior adicional: o SVG passou de 185 para
210 unidades de altura. Como as datas ainda se cortavam na horizontal, cada
data foi dividida em dois elementos SVG curtos (início e fim), com a faixa
completa na descrição acessível. Testes de interface verificam ambas as linhas
em T02 e T01. A janela Wails não pôde ser capturada nesta sessão; a
inspeção visual final na T02 permanece pendente. A migration da nova leitura
de conciliação também ainda não está aplicada. Não declarar a tarefa aprovada
até validar a tela T02 e a primeira sincronização real.
BK-062 permanece 30% concluída (70% restante); o backlog geral permanece em
12,3% concluído (87,7% restante), pois esta correção não conclui a validação
de equivalência dos dados da API com o relatório real. Evidência:
[`T02-FLOW-GRAPH-ALERT-2026-11-08.md`](evidence/T02-FLOW-GRAPH-ALERT-2026-11-08.md).

## Modo de execução e aprovação vigente

O projeto avança uma tarefa por vez. Antes de iniciar, informo qual tarefa farei
e o que será conferido. Ao concluir, valido, atualizo a documentação/backlog,
registro e publico a entrega, abro a tela correspondente no protótipo e paro
para Gisele visualizar e aprovar. Se houver correção, continuo na mesma tarefa.
Só depois da aprovação inicio a próxima automaticamente. Dúvidas que possam
mudar regra financeira, fonte, permissão ou tela aprovada são perguntadas antes
de executar a parte dependente. Essa regra permanece vigente até Gisele alterá-la.
O procedimento completo está em
[`META-CICLO-APROVACAO.md`](META-CICLO-APROVACAO.md).

### T02 — tabela semanal compacta e correção das datas — 08/11/2026

A tela T02 foi reorganizada para apresentar o Fluxo de Caixa em tabela e gráfico
semanal. A semana crítica aparece abaixo dos dois. Reduzi os textos, cartões,
espaços e altura dos painéis somente nessa tela. A seleção de datas começa no
dia atual de
Brasília e vai até a data disponível; a tabela e a semana crítica acompanham
o período escolhido. Tabela, gráfico e semana crítica acompanham as datas
escolhidas. A tabela mantém entradas e saídas, acrescenta variação semanal
percentual e deixa saldo inicial, ajustes e acumulado como “—” enquanto a fonte
oficial desses saldos não estiver comprovada. Valores negativos aparecem em
vermelho, sem mudar os valores calculados.

A comparação com a imagem do relatório encontrou e corrigiu uma duplicidade de
R$ 25.000,00: um título vencido antes do período estava sendo somado de novo,
embora a saída já estivesse no saldo inicial do relatório. Movimentos realizados
mantêm a data real; a janela anterior é usada somente para previsões de
recebimento; movimentos e contas a pagar começam na data escolhida. O protótipo
foi reiniciado pelo roteiro normal e a tela T02 foi conferida no navegador.
Essa verificação preliminar foi superada pela captura posterior que mostrou o
eixo inferior cortado; a conferência final do ajuste atual continua pendente.

Na seleção atual de 08/11 a 30/11, despesas e os quatro períodos de receitas
batem com a imagem do Bling, exceto receitas de 22–28/11: R$ 34.205,21 na API
contra R$ 34.205,22 no relatório (R$ 0,01 de diferença). A soma de despesas
08–30/11 bate em -R$ 205.817,20; a soma de receitas fica R$ 0,01 abaixo. O dia
07/11 não pode mais ser reconsultado pela tela, pois o filtro aprovado começa
na data atual de Brasília. Não inventei ajuste para fechar o centavo.

A previsão permanece “Parcial”: a API pública não fornece a configuração de
float salva para a conta Itaú, nem confirma sua aplicação geral à projeção.
A ajuda do Bling explica float no retorno de boletos, mas não confirma a
quantidade configurada no Itaú. Portanto, o dia observado na comparação não é
tratado como configuração oficial.

O filtro de período serve para comparar a T02 com o relatório em mesmas datas.
Quando a tabela tiver os mesmos resultados, a T01 deve reutilizar esses valores
do snapshot da T02. Isso evita uma segunda consulta ou fórmula independente e
mantém o resumo executivo consistente com a tela detalhada. Não significa que
a T01 copie a interface do Bling ou some dados por conta própria.

**Conferência ainda em andamento:** a tabela e o ajuste do filtro de período
estão visíveis na T02 para aprovação. O centavo de diferença nas receitas
22–28/11 e os valores oficiais de saldo inicial, ajustes e acumulado ainda
precisam de confirmação; a configuração de float também não foi comprovada.
BK-062 permanece em 30% (70% restante) e o projeto em 12,3% (87,7% restante).
Evidência: [`T02-BLING-WEEKLY-REPORT-AND-ITAU-BALANCE-2026-11-07.md`](evidence/T02-BLING-WEEKLY-REPORT-AND-ITAU-BALANCE-2026-11-07.md).

### T02 — gráfico semanal e origem do saldo Itaú — 07/11/2026

**Regra aprovada:** o resultado de entradas, saídas e saldo semanal da T02 deve
seguir o relatório Fluxo de Caixa do Bling e suas opções; no indicador de saldo
bancário, a única conta é o Itaú. Não somar Mercado Pago nem supor transferência
de recebimentos da Nuvem para o Itaú. Esta regra substitui instruções antigas
que incluíam Mercado Pago no saldo da T02. A T01 continua reutilizando o mesmo
resultado da T02.

Gisele confirmou que há dois saldos diferentes: (1) saldo bancário atual,
restrito ao Itaú; (2) saldo acumulado representado na linha do gráfico do
relatório Fluxo de Caixa. A tabela de referência demonstra a fórmula
`saldo inicial + receitas + despesas (negativas) + ajuste de saldo`, e o saldo
inicial de cada nova semana é o acumulado da semana anterior. Conferi a
continuidade e a conta na tabela visual enviada, sem copiar valores financeiros
da empresa para a documentação. Não se deve chamar a linha do gráfico de saldo
Itaú nem reutilizá-la como saldo bancário atual.

A documentação oficial consultada não oferece uma rota de API que retorne esse
relatório já pronto; o caminho aprovado continua sendo reproduzir seus dados
com as APIs oficiais e conferir os mesmos períodos/opções. O material de
referência enviado mostra o relatório agrupado por semana, com saldo inicial,
receitas, despesas, ajuste e saldo acumulado, e o gráfico com pontos por semana.
Não foi possível confirmar um saldo de abertura do Itaú no contrato público da
API. Portanto, a análise é **positiva quanto à viabilidade do gráfico e da
variação semanal**, mas **ainda não confirma saldo Itaú real nem equivalência
completa do relatório**.

No código, o gráfico aprovado agora mostra escala em reais, pontos por semana e
detalhes ao passar o mouse: entradas, saídas e variação percentual contra a
semana anterior; também está preparado para mostrar o saldo acumulado do
relatório e sua variação em reais quando a origem validada fornecer esse valor. O rótulo da linha foi
corrigido para “Saldo acumulado”, deixando o saldo bancário Itaú como indicador
separado. O backend ainda não envia `closing_balance`, então a linha acumulada
não deve ser considerada concluída ou homologada.

A consulta do fluxo foi ajustada para exigir somente a conta Itaú identificada
na referência mais recente do relatório. Antes, o código exigia Itaú e Mercado
Pago simultaneamente, o que podia deixar o resultado indisponível mesmo quando
o relatório estava configurado com uma conta. Esse filtro corresponde ao
relatório desta referência; a linha acumulada ainda depende de saldo inicial e
ajustes validados. O card bancário de Itaú continua sendo um indicador separado.

**Verificações locais:** `go test ./internal/dashboard -count=1`, TypeScript e
26 testes frontend focados passaram. Acesso à página do Bling pelo navegador
do Codex continua bloqueado pela preferência salva da sessão, apesar da
autorização visual informada; não houve tentativa de contorno. Análise apoiada
na referência API oficial e nas imagens do relatório fornecidas. Evidência:
[`T02-BLING-WEEKLY-REPORT-AND-ITAU-BALANCE-2026-11-07.md`](evidence/T02-BLING-WEEKLY-REPORT-AND-ITAU-BALANCE-2026-11-07.md).

BK-062 permanece em **30%** (70% restante), pois falta ligar e validar o saldo
acumulado do relatório e o saldo bancário Itaú, e comparar a carga completa
com o relatório. O projeto permanece em
**12,3%** (87,7% restante); a mudança deste gráfico não conclui a T02 nem o
projeto.

### T02 — ponto de parada e próximos passos — 03/11/2026

Pare a investigação a pedido da responsável. O estado atual do protótipo e do
PostgreSQL isolado foi consultado somente para leitura; não alterei código,
dados, telas ou regras financeiras. O último commit já enviado antes desta
conferência era `7dda9a3` e a branch estava sincronizada com o GitHub.

Na última carga normalizada de `caixas`, o Bling retornou 31.032 movimentos,
de 01/01/2026 a 30/10/2026, em estado **Parcial**. Há 9 contas financeiras
distintas associadas e nenhuma linha sem ID de conta. O campo normalizado
`origin_type` está vazio nos 31.032 movimentos. Na cópia RAW, 29.333 registros
tinham `origem`, mas esse objeto continha somente a chave `id`; a chave `tipo`
não veio. Não consultamos nem registramos nomes de clientes, valores ou IDs
financeiros. Isso indica uma diferença entre o contrato publicado e a forma
recebida nesta carga; a correção precisa respeitar o dado real, sem classificar
por aproximação.

A responsável autorizou consulta somente de leitura às Contas Financeiras e
autorizou consultar o histórico completo para validar saldos. Essas permissões
ainda precisam ser aplicadas no aplicativo Bling e o Majucau precisa ser
autorizado novamente. Não foi possível aplicar a permissão nesta execução. A
fonte pública consultada não apresenta saldo monetário atual; portanto, nenhum
saldo de Itaú ou Mercado Pago deve ser calculado ou exibido como confirmado sem
histórico de abertura reconciliado.

**Próximos passos, nesta ordem:**

1. aplicar somente a permissão de leitura de Contas Financeiras e reautorizar o
   Majucau no Bling;
2. sincronizar o catálogo para identificar Itaú e Mercado Pago e consultar o
   histórico completo aprovado;
3. validar se o histórico inclui a abertura/ajustes necessários e reconciliar
   o resultado por conta com o relatório Fluxo de Caixa do Bling;
4. investigar por que `origem.tipo` não veio na carga RAW e ajustar o
   normalizador somente quando a forma real estiver comprovada;
5. atualizar T02 e T01 com os resultados validados, mantendo avisos de parcial
   quando houver dados faltantes.

BK-062 continua em **30%** (70% restante) e o projeto em **12,3%** (87,7%
restante); esta auditoria identifica causas, mas não conclui integração nem
homologação. Evidência sanitizada:
[`T02-BLING-SALDO-SCHEMA-2026-11-03.md`](evidence/T02-BLING-SALDO-SCHEMA-2026-11-03.md).

### T02 — auditoria do contrato de movimentos e origem — 03/11/2026

Conferi o OpenAPI oficial atual da API Bling. `GET /caixas` fornece a origem do
lançamento (`origem.id` e `origem.tipo`); os tipos documentados distinguem
movimentos de caixa, contas a receber/pagar, borderôs e estoque. A listagem
também traz conta financeira, situação, valor, direção e data. Já o detalhe
`GET /caixas/{idCaixa}` inclui `saldo` como indicador `S`/`N` de ajuste depois
do lançamento — não como valor monetário. O catálogo financeiro identifica a
conta, mas não contém saldo em dinheiro. Fonte: [Referência oficial da API
Bling](https://developer.bling.com.br/referencia).

No banco local, 31.032 movimentos de 01/01/2026 a 30/10/2026 estão sem
`origin_type`, apesar de o contrato prever essa informação. O normalizador lê
`origem.tipo`; portanto, isso pode significar que a API omitiu o campo nesses
registros, ou que a forma real do dado precisa de uma amostra RAW para
diagnóstico. Não vou tratar ausência como tipo conhecido nem reclassificar os
lançamentos por aproximação. Essa lacuna afeta a conferência das entradas,
saídas e ajustes do relatório do Bling.

O Majucau continua reproduzindo as entradas e saídas a partir dos movimentos,
contas a receber/pagar e condições das formas de pagamento, pela API oficial;
não há uma rota pública documentada que entregue o relatório pronto. O resultado
da T02 permanece **Parcial** até reconciliar a janela e as opções com o mesmo
relatório do Bling. O saldo atual, menor saldo e semana crítica dependem também
de uma abertura/float comprovados. Não alterei tela aprovada, regra financeira
ou permissão de conta. A autorização de leitura de Contas Financeiras foi dada,
mas o escopo ainda não foi aplicado no app do Bling nem o Majucau reautorizado.

Revalidei o OpenAPI que a referência oficial publica hoje. A lista de contas
financeiras contém somente ID, descrição, tipo e alias de integração; a lista
de caixas contém os lançamentos, e o campo `saldo` do detalhe é apenas um
indicador `S`/`N` de ajuste. A permissão de leitura já aprovada ajuda a
identificar Itaú e Mercado Pago, mas não entrega os valores atuais em reais. O
navegador do Codex também recusou abrir o Bling por uma permissão salva; não
contornei o bloqueio. Evidência detalhada: [contrato de saldo T02](evidence/T02-BLING-SALDO-SCHEMA-2026-11-03.md).

**Próximo passo único da T02:** restaurar o acesso autorizado ao site no
navegador do Codex; depois, aplicar a permissão de leitura aprovada e
reautorizar o Majucau para confirmar as identidades das contas. Em seguida,
inspecionar uma amostra RAW sem expor dados pessoais, reconciliar cada faixa
com o mesmo período/opções do relatório e localizar uma fonte comprovada para
o saldo de abertura. BK-062 permanece em **30%** (70% restante); o projeto
permanece em **12,3%** (87,7% restante). Evidência:
[`T02-BLING-SALDO-SCHEMA-2026-11-03.md`](evidence/T02-BLING-SALDO-SCHEMA-2026-11-03.md).

Também corrigi a governança do pacote: a planilha de backlog mostrava BK-062
em 25%, embora o JSON e a documentação já estivessem em 30%. A célula G68 foi
atualizada para 30%; os totais calculados da planilha foram recalculados. O
verificador do pacote tinha uma referência antiga de 11,9%; alinhei-a ao
percentual atual de 12,3%. Nenhuma regra financeira ou tela foi alterada.

### T02 — worker e protótipo atualizados — 03/11/2026, 08:06 BRT

Encontrei o motivo de o quadro “Semana Crítica” ainda não aparecer: o worker
ativo era anterior ao commit que o adicionou ao snapshot. Compilei e abri a
versão atual do protótipo em uma pasta isolada, atualizei o worker e confirmei
que a nova janela abriu normalmente. O worker voltou a consultar o PostgreSQL
Majucau isolado, com estado de saúde `OK`.

Leitura do snapshot local, sem nomes de clientes: entradas de 30 dias
**R$ 69.994,12 — Parcial**; saídas **-R$ 262.136,32 — Parcial**; 61 dias em 9
semanas. A semana com maior saída é 15–21/11/2026, com entradas R$ 37.383,21 e
saídas -R$ 152.735,18. A última sincronização do Bling continua em 05:25 BRT;
atualizar o executável não executou nova sincronização. Os valores ainda não
estão homologados contra o relatório completo. Evidência:
[`T02-RUNTIME-REFRESH-2026-11-03.md`](evidence/T02-RUNTIME-REFRESH-2026-11-03.md).

T02 continua em 30% e o projeto em 12,3%; o refresh do executável não conclui a
tarefa. Ainda falta comparar o relatório completo, aplicar o escopo de leitura
de Contas Financeiras e reautorizar o Majucau. A responsável autorizou o escopo
somente leitura, mas a alteração no cadastro do Bling não foi executada: a
interface disponível para controle não permite mudar permissões de contas
online. A etapa requer que a responsável habilite a leitura de Contas
Financeiras no cadastro do aplicativo, salve e depois autorize novamente o
Majucau. Não houve mudança de tela aprovada ou regra financeira.

O commit `de536bd` está no GitHub. A CI completa `41625219772` terminou com
sucesso: passaram a verificação de backlog, os testes e validações Windows, a
compilação do app/worker/instalador e as verificações PostgreSQL, incluindo
criação e restauração de backup. Os commits documentais `2900a9c` e `a07a703`
passaram nas checagens de mensagem e backlog; por conterem apenas
documentação, os trabalhos de produto foram pulados. Evidência:
[`T02-RUNTIME-REFRESH-2026-11-03.md`](evidence/T02-RUNTIME-REFRESH-2026-11-03.md).

### T02 — contrato oficial de saldo conferido — 03/11/2026, 07:51 BRT

Conferi diretamente o OpenAPI publicado do Bling. A listagem `GET /caixas`
traz lançamentos e dados da conta, sem um campo de saldo. O detalhe
`GET /caixas/{idCaixa}` tem `saldo` como indicador `S`/`N` de ajuste após o
lançamento, não como valor monetário. O cadastro `GET /contas-contabeis` traz
identidade/configuração, também sem saldo atual ou inicial. Assim, habilitar a
permissão aprovada permite identificar as contas Itaú e Mercado Pago, mas o
valor atual ainda depende de provar uma composição com saldo de abertura ou
localizar uma fonte oficial adicional. A leitura agregada da tabela local
encontrou 31.032 movimentos (01/01/2026–30/10/2026), todos sem `origin_type`;
isso não comprova ausência de ajustes no Bling, mas o histórico local não os
identifica por esse campo. Atualizei a evidência para distinguir a listagem do
detalhe e evitar tratar o indicador `saldo` como dinheiro. Fonte:
[Referência oficial da API Bling](https://developer.bling.com.br/referencia).

### T02 — auditoria do saldo por banco — 03/11/2026, 07:50 BRT

Encontrei uma lacuna concreta no caminho do saldo: o resumo do painel envia
`cash_balance` como indisponível e não envia `bank_balances`, apesar de esses
campos já existirem no contrato. A carga diária de movimentos usa o intervalo
desde 01/01/2026; a soma desse período seria apenas uma variação líquida, não o
saldo atual do Itaú e do Mercado Pago sem um saldo de abertura comprovado.
Consultei a referência oficial da API e o registro da implementação. Não alterei
valores nem regras financeiras para preencher a lacuna. A permissão aprovada de
Contas Financeiras deve permitir identificar as contas, mas não fornece, por si
só, o saldo inicial/atual. Evidência:
[`T02-BLING-SALDO-SCHEMA-2026-11-03.md`](evidence/T02-BLING-SALDO-SCHEMA-2026-11-03.md).

### T02 — permissão e CI conferidas — 03/11/2026, 07:44 BRT

A responsável autorizou habilitar **somente leitura** para Contas Financeiras.
Essa permissão ainda não foi aplicada na configuração do aplicativo Bling; por
isso, a API segue sem acesso às contas e a T02 continua parcialmente alimentada.
O guia oficial do Bling informa que uma alteração de escopos só vale depois de
salvar o aplicativo e revoga automaticamente as autorizações dos usuários; em
seguida, o Majucau precisa ser autorizado novamente. Referência:
[Aplicativos e escopos OAuth do Bling](https://developer.bling.com.br/aplicativos).

Atualizei a evidência técnica para corrigir o estado da CI: o commit `1d01742`
falhou porque os campos obrigatórios foram colocados no título multilinha, e o
corpo ficou vazio. O commit `762f809`, com título curto e campos no corpo,
passou na verificação de mensagem e no validador do backlog. Como esse commit
alterou somente documentação, os jobs Windows e PostgreSQL foram pulados; isso
não é uma validação de produto. BK-062 segue em 30% (70% restante), e a meta do
projeto em 12,3% (87,7% restante). Próximo: habilitar o escopo somente leitura,
autorizar o Majucau e conferir a próxima sincronização das 09:30. A T02 não
está homologada.

### T02 — quadro Semana Crítica ligado aos dados semanais — 03/11/2026, 07:30 BRT

Corrigi uma falha visível na T02: o gráfico semanal recebia dados da API, mas
o quadro “Semana Crítica” permanecia todo em traços. Agora ele apresenta o
período de maior saída semanal e as entradas/saídas dessa mesma semana a partir
da composição do relatório Bling. Valores incompletos seguem com aviso “Parcial”.
O quadro não calcula saldo, reserva mínima ou posição de caixa sem uma fonte
confirmada. O desenho e as regras financeiras não mudaram. A T01 segue usando a
mesma composição.

Passaram `go test ./internal/dashboard -count=1`, TypeScript, ESLint, os 70
testes frontend e o build Vite. Também passaram a build desktop Wails e a
compilação Windows do worker e do instalador auxiliar, todos em cópias isoladas
dentro de `artifacts/verification`. Ainda faltam ativar a permissão somente de
leitura de Contas Financeiras no Bling, abrir a nova versão com o serviço real,
executar a carga diária das 09:30 e comparar o resultado completo. A permissão
não foi alterada: o controle do navegador não conseguiu confirmar a página do
cadastro ativa. BK-062 permanece em 30% / 70% restante; a média do projeto
permanece em 12,3% / 87,7% restante. Evidência:
[`T02-CRITICAL-WEEK-DISPLAY-2026-11-03.md`](evidence/T02-CRITICAL-WEEK-DISPLAY-2026-11-03.md).

### T02 — teste real da conexão Bling — 03/11/2026, 07:17 BRT

Regra reafirmada: a T02 deve mostrar o resultado do relatório **Fluxo de Caixa
do Bling**, reproduzido com dados obtidos diretamente pela API oficial. Os
totais simples das telas T03/T04 não substituem esse resultado. A tela T01 deve
reutilizar o mesmo resultado da T02.

O worker executou o teste de conexão pela API oficial e recebeu uma linha de
`GET /contas/receber` (`pagina=1`, `limite=1`). Isso confirma que a autorização
salva permite uma leitura real, mas não é a sincronização diária completa nem
confirma os valores da T02. Às 07:17, o protótipo ainda mostrava a última carga
de 05:25; a atualização diária das 09:30 ainda era futura. A T02 continua
parcial até a publicação da carga completa e comparação com o relatório. Não
houve alteração de regra financeira ou tela. Evidência:
[`T02-BLING-API-CONNECTION-TEST-2026-11-03.md`](evidence/T02-BLING-API-CONNECTION-TEST-2026-11-03.md).

## Meta ativa no Codex — atualização de 03/11/2026

- **Objetivo:** entregar um protótipo funcional e homologável até **30/11/2026**.
- **Escopo:** concluir T02–T04 e T06–T17; a T01 deve reunir os resultados dessas telas já aprovadas.
- **Exceção confirmada:** T05 (Conciliação) permanece removida do projeto.
- **Regras de proteção:** preservar telas aprovadas e regras financeiras; concluir cada etapa com implementação, verificações, documentação e evidência antes de marcá-la pronta; enviar commits pequenos ao GitHub.
- **Andamento registrado:** a média estimada do backlog é 12,3% concluída / 87,7% restante (126 tarefas ativas; 7 concluídas, 23 em andamento e 96 não iniciadas). BK-058 e BK-059 — Contas a Pagar — estão cada uma em 5% pela correção parcial do sinal de saída; BK-062 — Fluxo de Caixa — está em 30%: os dados parciais da API oficial atravessam worker, Wails e chegam aos cards e ao gráfico semanal aprovados da T02. Após corrigir o formato da mensagem, a CI 41607450718 passou nas verificações de backlog, Windows e PostgreSQL. Ainda faltam comparar com o relatório Bling no mesmo período, completar saldo de abertura/float e homologar. A integração e o protótipo continuam sem homologação.
- **Onde encontrar:** esta meta aparece no painel **Metas/Goals** do chat e fica registrada neste arquivo (`docs/META-PROJETO.md`).

### T02 — agrupamento no formato semanal do relatório — 03/11/2026, 07:02 BRT

A série da API agora também chega agrupada por semana, no mesmo corte do
relatório Fluxo de Caixa do Bling. Os totais são decimais exatos, preservam
entrada positiva e saída negativa e ficam **Parciais** enquanto houver lacunas.
T01 e T02 consomem o mesmo snapshot. A nova versão Wails abriu no protótipo e
carregou o snapshot local; a última sincronização disponível é 05:25 BRT, antes
da execução diária das 09:30. O gráfico da T01 foi confirmado na árvore de
acessibilidade; a T02 usa o mesmo componente de gráfico. Não foi calculado
saldo projetado sem saldo inicial/float comprovado.

Verificações: `go test ./internal/dashboard ./ -count=1`, `npm run typecheck`,
70 testes frontend, `npm run build` e build pela CLI Wails passaram. O teste e
a build da interface foram realizados em cópia isolada, porque a pasta de
dependências já aberta pelo protótipo não pôde ser substituída.

BK-062 passa a **30%** (70% restante); a média estimada do backlog passa a
**12,3%** (87,7% restante; 126 tarefas ativas). Ainda falta concluir a
comparação do mesmo relatório: há diferença de R$ 0,01 em uma semana, a
primeira faixa começa em 02/11 e a carga disponível começa em 03/11, e o saldo
inicial/float não está comprovado. A série continua Parcial. Evidência:
[`T02-BLING-REPORT-WEEKLY-SERIES-2026-11-03.md`](evidence/T02-BLING-REPORT-WEEKLY-SERIES-2026-11-03.md).

### T02 — contrato público do saldo por conta — 03/11/2026

Conferi o esquema OpenAPI oficial atual. `GET /caixas` retorna lançamentos; o
campo `saldo` é somente a marca `S`/`N` de ajuste após o lançamento. A lista e o
detalhe de `GET /contas-contabeis` retornam identidade/configuração da conta,
sem saldo inicial nem saldo atual. A Central de Ajuda confirma que o saldo
inicial é definido no cadastro e que o controle de movimentações bancárias no
Bling é interno, sem integração bancária automática.

Isso confirma por que os cards de saldo continuam sem valor comprovado. Não
alterei o desenho nem inventei posição bancária. Próxima verificação: procurar
nos lançamentos da API um registro explícito de saldo inicial ou ajuste que
permita reconstruir as contas aprovadas, sem mudar o início CAPEX de
01/01/2026. BK-062 permanece em 25% e o projeto em 12,2% até a comparação e a
homologação. Evidência: `docs/evidence/T02-BLING-SALDO-SCHEMA-2026-11-03.md`.

### T02 — correção de título cancelado e comparação com o relatório — 03/11/2026, 06:30 BRT

Corrigi um valor excedente confirmado: a API do Bling grava o status cancelado como código `5`, enquanto os filtros de projeção só reconheciam palavras como `CANCELLED`. Um título de **R$ 1.794,15** era somado como saída. Agora esse código é excluído do fluxo e dos totais de contas a pagar por período. A regressão PostgreSQL reproduz esse título e confirma que ele não entra na série nem no total aberto de 90 dias.

Depois de recompilar e reiniciar o worker do protótipo, a T02 aberta passou a mostrar **Entradas 30 dias: R$ 69.994,12 (Parcial)** e **Saídas 30 dias: -R$ 262.136,32 (Parcial)**. A saída diminuiu exatamente **R$ 1.794,15**; a tela continua sem saldo atual e sem menor saldo/semana crítica, pois o saldo de abertura não está comprovado. A T01 continua usando o snapshot comum e não recebeu fórmula paralela.

Comparação com a captura aprovada do relatório do Bling: as cinco faixas de saídas disponíveis (08/11 a 09/12) agora conferem exatamente. Quatro das cinco faixas de entradas conferem; em 15–21/11 há diferença de **R$ 0,01**. A primeira faixa 02–07/11 ainda não pode ser comparada integralmente porque a sincronização disponível começa em 03/11. O saldo inicial do relatório, **R$ 74.463,36**, também não pode ser reconstruído com segurança pelo histórico parcial disponível. Portanto, a equivalência permanece incompleta e os números continuam marcados como **Parcial**.

**Progresso mantido:** BK-062 permanece em **25%** (75% restante); a média estimada do projeto permanece em **12,2%** (87,8% restante). Foram executados `go test ./internal/dashboard -count=1` com PostgreSQL local e `go vet ./internal/dashboard`; ambos passaram. Evidência: `docs/evidence/T02-CASH-FLOW-STATUS5-2026-11-03.md`.

### T02 — valores da API do Bling exibidos na tela — atualização 06:07 BRT

A leitura do serviço local entrega valores reais da última carga do Bling para
a T02: Entradas 30 dias **R$ 69.994,12 (Parcial)** e Saídas 30 dias
**-R$ 263.930,47 (Parcial)**; a série tem 61 datas. A T02 e o gráfico parcial
foram confirmados visualmente no protótipo atualizado. A T01 reutiliza esse
mesmo snapshot. Não alterei telas aprovadas nem regras financeiras.

Corrigi a leitura do lote mais recente completo (antes a tela podia buscar o
horário de execução anterior), a identificação de Itaú/Mercado Pago pelos nomes
que vêm nos próprios movimentos quando o catálogo financeiro não está
autorizado, os status numéricos dos títulos a pagar e taxas com casas decimais
extras sem valor significativo. Movimentos que chegam sem `situacao` são
incluídos em estado Parcial, conforme a orientação registrada; códigos
desconhecidos continuam sem interpretação.

O defeito que mantinha os cards vazios estava no DTO Wails: o worker já enviava
`cash_flow`, mas o aplicativo desktop não encaminhava esse campo ao React.
Acrescentei o campo ao contrato Wails e ao mapeamento, com teste de regressão
para os totais e uma data da série. A janela antiga foi substituída pelo
executável Wails recompilado; no protótipo aberto, T02 mostra os dois valores
Parciais e o gráfico mostra a série do Bling.

**Progresso:** BK-062 passa a 25% (75% restante); o projeto permanece em 12,2%
(87,8% restante), conforme o critério já registrado. Os valores estão visíveis
na tela e no serviço, mas a série ainda não foi comparada ao relatório Bling
com a mesma janela e opções, não reproduz o saldo inicial/float, e portanto não
comprova equivalência nem conclusão. Evidência:
`docs/evidence/T02-FLOW-SNAPSHOT-2026-11-03.md`.

### T02 — primeira ligação do fluxo de caixa ao snapshot — 03/11/2026

O snapshot agora compõe uma série diária limitada a 61 datas (hoje até D+60)
usando apenas os lotes normalizados do Bling da mesma execução: movimentos em
Caixas, títulos a receber e a pagar, contas selecionadas Itaú/Mercado Pago e
termos conhecidos das formas de pagamento. A T02 liga os totais das próximas
30 datas aos dois cards aprovados e desenha as séries diárias de entradas e
saídas no gráfico existente. A T01 consome o mesmo campo do snapshot.

Os valores permanecem **Parciais**: a composição ainda não foi comparada com um
relatório atualizado da conta real, dias úteis/feriados e float não estão
comprovados, e a API documentada não fornece saldo inicial por conta. Por isso
não preenchemos saldo atual, menor saldo, saldo projetado nem semana crítica
por inferência. `go test ./internal/...`, `go vet` dos pacotes alterados,
`git diff --check`, build TypeScript/Vite, lint e 70 testes frontend passaram.
A CI 41587012467 passou pelo teste de integração PostgreSQL, pelos testes de
código, pela build desktop e pelo smoke Windows.
Não foi iniciada sincronização nem alterado o executável Wails que está aberto.

BK-062 avança de 15% para 20%; a estimativa geral se mantém em 12,2% concluída
e 87,8% restante, por arredondamento da média de 126 tarefas. Próximo passo:
aplicar a build ao protótipo e comparar a série
com o Fluxo de Caixa do Bling usando as contas e opções aprovadas. Evidência:
`docs/evidence/T02-FLOW-SNAPSHOT-2026-11-03.md`.

### T02 — persistência das condições das formas de pagamento — 03/11/2026

As condições das formas de pagamento agora são salvas numa tabela tipada,
vinculadas ao lote diário e à evidência RAW. A sincronização só marca essa fonte
como completa após normalizar os dados; isso evita descartar taxa, prazo,
destino e configuração de dias úteis que influenciam o relatório de Fluxo de
Caixa. Os campos ausentes continuam marcados como desconhecidos. Os testes Go
direcionados passaram. BK-062 avança de 13% para 15%; a média do projeto mantém
12,2% concluídos e 87,8% restantes após arredondamento. A série de caixa ainda
não é composta nem aparece na T02; saldo inicial, dias úteis/feriados,
comparação com o relatório atualizado e ligação visual continuam pendentes.
Evidência: `docs/evidence/T02-PAYMENT-METHOD-NORMALIZATION-2026-11-03.md`.

### T02 — leitura de contas financeiras pela API oficial — 03/11/2026

Incluí na atualização diária a consulta paginada `GET /contas-contabeis`, para
obter do Bling a identidade das contas financeiras selecionadas. A resposta é
guardada somente como dado bruto de origem, com a mesma proteção e retomada por
página das demais leituras. Se essa fonte falhar, as outras fontes ainda são
tentadas, mas a execução do dia permanece incompleta para nova tentativa.

Os testes do conector, domínio financeiro e SQLC passaram localmente. Isso ainda
não põe valores na T02: os dados de conta não são saldo, e a composição da série
continua sem uma fonte comprovada para abertura/float. Também falta ligar contas,
formas de pagamento e títulos à série, comparar os períodos com o relatório real
do Bling e disponibilizar os resultados no snapshot da tela, mantendo o saldo
bancário separado. Por isso BK-062 segue em 13% (87% restante); o projeto fica
em 12,1% concluído (87,9% restante). A CI e a atualização do protótipo ainda
precisam concluir.

Evidência: `docs/evidence/T02-PAYMENT-METHOD-SOURCE-2026-11-03.md`.

### T02 — ligação entre ID e nome da conta — 03/11/2026

Avanço local: a resposta de contas do Bling agora é validada e guardada de
forma tipada (ID + descrição), ligada à resposta original. A atualização diária
passa a exigir que essa fonte esteja normalizada; receber só a resposta bruta
não basta para encerrar o processo. Isso prepara a seleção das contas Itaú e
Mercado Pago usada no relatório Fluxo de Caixa. Não é saldo e ainda não alimenta
a série ou a tela 02.

Verificações locais: testes Go do conector Bling e do cálculo financeiro,
`go vet`, geração SQLC, limites Go, checksum da migration e `git diff --check`
passaram. O teste que exige PostgreSQL foi incluído, mas não rodou aqui porque
`MAJUCAU_TEST_DATABASE_URL` não está configurada. Esta migration ainda não foi
aplicada ao protótipo e esta alteração ainda precisa ser publicada e validada na
CI. BK-062 segue em 15%; o projeto segue em 12,2% concluído / 87,8% restante,
pois ainda não há série composta e visível.

### T02 — agrupamento semanal do fluxo — 03/11/2026

Foi implementado um conversor da projeção diária para os períodos de domingo a
sábado do relatório do Bling, incluindo semanas parciais no início/fim do
intervalo, saídas negativas e validação da conta diária e continuidade do
saldo. Os testes unitários e `go vet` passaram. BK-062 avança de 10% para 12%;
o projeto permanece em 12,1% concluído / 87,9% restante pela média arredondada
do backlog. A T02 continua sem série real no snapshot e sem valores no gráfico:
falta alimentar a composição com dados oficiais, resolver o saldo inicial e
validar com o relatório real. Nenhuma tela ou regra financeira foi alterada.

### T02 — destino de forma de pagamento — 03/11/2026

A API oficial documenta destinos 1 (Contas a Receber/Pagar), 2 (Ficha
Financeira) e 3 (Caixa e Bancos). O parser agora mantém o destino tipado. A
projeção futura só aceita destino conhecido 1; os outros dois destinos e
configuração ausente não são presumidos. Os testes focados e `go vet` passaram;
a CI do commit anterior concluiu verde. BK-062 avança de 12% para 13%; o projeto
continua 12,1% / 87,9%. Ainda falta ligar essa regra aos títulos, compor e
conferir o resultado real do relatório, obter o saldo inicial oficial e integrar
os dados à T02 sem alterar seu desenho. Evidência:
`docs/evidence/T02-PAYMENT-METHOD-SOURCE-2026-11-03.md`.

### T02 — rechecagem em execução — 03/11/2026

Na janela atual do protótipo, a Visão Executiva recebeu dados de Contas a
Receber e Contas a Pagar do Bling, ambos indicados como parciais. O saldo
bancário permaneceu indisponível e o gráfico do fluxo continuou sem série
confirmada. Isso comprova que há dados Bling chegando a outras métricas, mas
não comprova a composição do relatório Fluxo de Caixa. A T02 precisa apresentar
esse mesmo resultado, reproduzido pelas APIs oficiais e conferido contra o
relatório com as opções aprovadas; não deve substituir o resultado por totais
simples de receber/pagar. Nenhuma tela ou regra financeira foi alterada.
Evidência: `docs/evidence/T02-PAYMENT-METHOD-SOURCE-2026-11-03.md`.

### Decisão de fonte da T02 — 03/11/2026

A responsável confirmou que a T02 deve reproduzir o mesmo resultado do relatório
“Fluxo de Caixa” do Bling usando somente APIs oficiais. A API consultada não tem
um endpoint documentado que devolva o relatório pronto. Na decisão inicial, a
T02 estava em 5%; em 03/11/2026, o cálculo base de taxa e prazo e a validação
automática da referência semanal foram implementados, e o percentual estimado
passou para 10%, ainda sem uma série composta via API para comparação nem ligação
com a tela. A API de contas financeiras lista nomes/IDs, mas não documenta
o saldo; a API de Caixas e Bancos retorna lançamentos. O saldo por banco permanece
um dado separado do saldo projetado e não será preenchido por estimativa.
Detalhes: `docs/evidence/T02-PAYMENT-METHOD-SOURCE-2026-11-03.md`.

### T02 — avanço no cálculo das formas de recebimento — 03/11/2026

O domínio agora calcula taxa líquida por parcela conforme o exemplo oficial do
Bling e calcula prazo corrido. Para prazo em dias úteis, exige calendário que
considere feriados, evitando declarar como equivalente uma contagem apenas de
segunda a sexta. Foi criado um normalizador técnico para taxa, valor fixo, prazo
e configuração de dias úteis a partir do detalhe RAW da forma de pagamento.
Campos ausentes continuam desconhecidos. Testes focados e `go vet` passaram.

Esse componente ainda não alimenta a T02 nem tem conexão com uma série real. A
comparação contra o relatório do Bling, o float bancário por conta, a origem do
saldo inicial projetado e a ligação de cards/gráfico seguem pendentes. Portanto
BK-062 avança de 5% para **8%**; a T02 ainda não está pronta para homologação e
a média geral arredondada permanece em 12,1% concluída / 87,9% restante.
Evidência: `docs/evidence/T02-PAYMENT-METHOD-SOURCE-2026-11-03.md`.

### Rechecagem do painel conectado — 03/11/2026 (estado antes do cálculo de domínio)

Li a árvore de acessibilidade da janela Majucau em execução, sem copiar valores
financeiros para a documentação. A Visão Executiva mostrou resultados atuais de
Contas a Receber e Contas a Pagar, com a indicação de parcial no segundo. Isso
confirma que o Bling já está alimentando parte do protótipo. O saldo bancário e
a projeção de caixa continuaram indisponíveis.

A causa técnica da projeção vazia está no contrato do painel: `DashboardSnapshot`
não tem métricas para entradas/saídas projetadas, série diária, menor saldo ou
semana crítica. O gráfico `EmptyChart` é ainda um placeholder fixo. Portanto,
os dados de A Receber/A Pagar que aparecem na T01 não são automaticamente o
resultado do relatório Fluxo de Caixa. A T02 precisa receber o resultado do
relatório Bling (ou uma reprodução da API validada contra ele), e a T01 deve
reutilizar o mesmo resultado. A tela aprovada não foi alterada.

O Chrome não autorizou nesta sessão a leitura do conteúdo da aba do relatório
Bling. Não houve tentativa de contornar a política. A evidência já enviada pela
responsável continua sendo a referência visual. BK-062 permanece em 5% e o
projeto em 12,1%; esta constatação esclarece a causa, mas ainda não liga nem
homologa a projeção.

### Histórico — componentes de vencimento na T02 — 03/11/2026 (corrigido abaixo)

Preparei no worker duas métricas de vencimento para a T02, separadas das janelas
de 90 dias: títulos previstos a receber (com Nuvem Pago deduplicado pela regra
aprovada) e títulos previstos a pagar (com sinal negativo). A interface passou a
mostrar esses componentes nos cards existentes com a indicação **Parcial · A
receber/A pagar**. Eles não são apresentados como se fossem o relatório
completo do Fluxo de Caixa.

Os testes Go focados, `go vet`, os 19 testes direcionados do frontend,
`tsc --noEmit` e `vite build` passaram em ambiente isolado. A consulta de
integração PostgreSQL não foi executada localmente porque
`MAJUCAU_TEST_DATABASE_URL` não está configurada. A mudança ainda não foi
aplicada ao executável Wails nem comparada com o relatório real; a T02 continua
incompleta e BK-062 permanece em 5%, assim como o progresso geral segue em
12,1% concluído / 87,9% restante. A ligação desses valores aos cards foi
retirada na revisão posterior porque vencimentos não substituem o relatório.
Faltam a fonte automática do relatório, a série do gráfico, o saldo oficial por
banco, semana crítica, menores saldos 30/60 e comparação completa com a fonte
aprovada. Evidência: `docs/evidence/T02-30-DAY-SOURCE-CARDS-2026-11-03.md`.

### Correção da fonte dos cards T02 — 03/11/2026

Na revisão do código, encontrei que a interface ainda ligava “Entradas 30 dias”
ao total de vencimentos a receber e “Saídas 30 dias” ao total de vencimentos a
pagar. Essa ligação não cumpre a regra aprovada: os dois cards devem refletir o
relatório Fluxo de Caixa do Bling, e Caixas e Bancos fornece somente os saldos
por instituição. Retirei essa associação da interface; enquanto o resultado
oficial do relatório não estiver disponível, esses cards permanecem sem valor,
em vez de exibir totais de outras telas como substitutos. Os indicadores de
Contas a Receber/Pagar continuam disponíveis em suas telas próprias.

A referência pública da API consultada não documenta um endpoint do relatório
Fluxo de Caixa. A captura não é uma fonte contínua nem informa toda a série
diária. A T02 continua em 5% e a média geral permanece em 12,1% concluída / 87,9%
restante. Evidência: `docs/evidence/T02-30-DAY-SOURCE-CARDS-2026-11-03.md`.

### Contrato público de saldo bancário — 02/11/2026

Na especificação OpenAPI atual, `GET /caixas` lista lançamentos; o campo
`saldo` é uma marcação `S`/`N` de ajuste após o lançamento, não o saldo
bancário. `GET /contas-contabeis` lista contas por ID, descrição, tipo e alias,
sem valor de saldo. Também não encontrei rota documentada para o relatório
Fluxo de Caixa. Assim, a API consultada não fornece ainda uma fonte confirmada
para o saldo bancário atual nem para o relatório. Não vou calcular o saldo
somando movimentos parciais nem preencher a T02 com vencimentos. Próxima
investigação: identificar fontes oficiais para os dois resultados e validá-las
contra o Bling. Evidência: `docs/evidence/BLING-CASH-FLOW-REPORT-READING-2026-11-02.md`.

### Investigação de fonte automática do relatório — 03/11/2026

Conferi também a página oficial do Bling MCP. Ela descreve consultas feitas por
assistentes e montagem de panoramas financeiros sob demanda, mas não oferece na
documentação um contrato de dados ou agendamento para o worker do Majucau. Como
também cita ferramentas de criação/atualização, não será usado como origem
financeira canônica de produção. A T02 continua seguindo a regra aprovada: o
resultado vem do relatório Fluxo de Caixa; somente os saldos por conta vêm de
Caixas e Bancos. Ainda falta demonstrar uma ingestão oficial que reproduza o
relatório e comparar o resultado com a referência antes de liberar os valores.
Detalhes: `docs/evidence/BLING-CASH-FLOW-REPORT-READING-2026-11-02.md`.

### Correção de fontes do fluxo e avisos da Visão Executiva — 02/11/2026

A responsável esclareceu que o resultado da T02 vem do relatório **Fluxo de
Caixa** do Bling; somente os saldos por banco vêm de **Caixas e Bancos**.
Corrigi a interface para não preencher “Entradas 30 dias”/“Saídas 30 dias” com
os totais de Contas a Receber/Pagar. Também retirei da T01 os avisos
“Obrigações vencidas aguardando fonte Bling” e “Recebimentos em atraso
aguardando conciliação”, solicitados como desnecessários. Não alterei o desenho
dos cards nem as regras financeiras.

A captura do relatório foi transcrita como evidência: 02/11–09/12/2026, duas
contas, float e prazo de recebimento ativados, receitas de R$ 76.600,30,
despesas de -R$ 281.052,64 e saldo final projetado de -R$ 129.988,98. Ela só
mostra valores semanais, não a série diária para alimentar janelas móveis. A
referência pública da API consultada não lista um recurso de relatório de Fluxo
de Caixa; portanto, a ligação automática desse resultado ainda não está
concluída. Não inseri os números da imagem como valores permanentes. Evidência:
`docs/evidence/BLING-CASH-FLOW-REPORT-READING-2026-11-02.md`.

O percentual geral permanece em **12,1% concluído / 87,9% restante**; essa
correção visual e de ligação não conclui BK-062 nem valida o fluxo real. Próximo
passo: implementar a ingestão autorizada do resultado do relatório, ligar a T02
e fazer a T01 consumir os mesmos dados; comparar a série com o Bling antes de
marcar a tarefa concluída.

### Atualização de avisos das telas Estoque, Produção e Compras — 02/11/2026

Atendendo às capturas mais recentes, retirei da T09 os cards “Envelhecendo” e
“Validade” e o alerta “Lotes com validade próxima”. Na T10, retirei “Lotes com
perda acima do esperado” e “Separar plano realizado e obrigatório”. A T02
também não mostra mais “Saídas previstas sem categoria”, “Recebimentos em
atraso” e “Conciliação pendente”; permanece o aviso de saldo abaixo da reserva.
Os cards, o restante dos avisos e as regras financeiras não foram alterados.

Na T11 — Compras, mantive os quatro avisos para a responsável decidir depois de
entender. Eles não são erros reais: são mensagens-modelo com “Sem dados
confirmados”. Significados simples e dados necessários estão no registro de
conteúdo das telas. Para que o texto possa ser lido, organizei os cartões em
uma coluna dentro da área de alertas. As imagens aprovadas originais em
`docs/source/` foram preservadas como referência; não foram sobrescritas por
imagens de protótipo diferentes.

Os testes frontend e o build TypeScript/Vite passaram numa cópia isolada em
`artifacts/verification`. O executável Wails aberto não foi substituído ou
reiniciado ainda. O percentual geral continua 12,1%/87,9%; essas correções
visuais não concluem as telas nem a homologação.

### Atualização técnica — transação longa na sincronização Bling (02/11/2026, 20:39)

Confirmei que a carga antiga de Contas a Pagar permanecia aguardando o Bling dentro de uma transação PostgreSQL havia aproximadamente 42 minutos. O último lote publicado continuava com o código antigo `BLING_PAYABLE_OPEN_BALANCE_NEGATIVE`; isso é diferente do saldo bancário: Contas a Pagar deve mesmo ser negativa no fluxo de caixa.

Preparei a correção para buscar as páginas e detalhes fora da transação de publicação, guardar progresso em checkpoints limitados e publicar RAW, normalizados, snapshot, cursor e auditoria juntos ao final. Um teste de integração PostgreSQL verificou a ausência de transação aberta durante as chamadas, sinal negativo de saída, falha segura sem substituir o retrato anterior e remoção dos checkpoints após sucesso. As suítes focadas Go, `go vet` e os quatro conjuntos de integração PostgreSQL passaram em Windows e em um banco descartável local.

Esse código ainda não foi enviado ao GitHub nem aplicado ao worker antigo do protótipo; a sincronização real de Contas a Pagar ainda não terminou e a tela não foi validada com um lote novo. O backlog continua em 12,1% concluído / 87,9% restante; BK-058, BK-059 e BK-062 continuam em 5% cada. Próximo passo: registrar essa mudança em commit pequeno, enviar ao GitHub e aguardar CI; depois aplicar a nova versão ao protótipo, sem encerrar a sincronização antiga até resolver seu estado com segurança. Evidência: `docs/evidence/BLING-API-BOUNDED-READ-ATOMIC-PUBLISH-2026-11-02.md`.

### Atualização operacional — dados reais do Bling (02/11/2026, 20:13)

Esta atualização substitui a fotografia operacional mais antiga registrada abaixo. No PostgreSQL isolado, o Bling aparece conectado. `/caixas` terminou `SUCCESS`/`NORMALIZED` e trouxe 31.032 movimentos; 14.385 entradas e 16.647 saídas, distribuídas em nove contas, com datas de 01/01/2026 a 30/10/2026. Todos chegaram com `situacao` vazia. A usuária esclareceu que o fluxo de caixa do Bling é a fonte registrada das despesas; ajustei os indicadores mensais existentes para considerar as linhas `R` e as que vieram sem situação, deixando a carga como `PARTIAL` para o painel mostrar o valor com aviso. Situações novas diferentes de `R` continuam fora dos totais até serem interpretadas. A interface não mudou; entradas ficam positivas e saídas negativas. Os testes locais e o teste da consulta em PostgreSQL isolado passaram, mas essa alteração ainda precisa de build, sincronização e conferência visual no protótipo.

Contas a Receber terminou `SUCCESS`/`RAW_ONLY` (14.901 registros lidos), então ainda não alimenta a tabela da tela. O último lote publicado de Contas a Pagar ainda é uma falha antiga `BLING_PAYABLE_OPEN_BALANCE_NEGATIVE`; o código foi corrigido para normalizar saldos devedores como saídas negativas e os testes focados passaram. Na rechecagem das 20:29, a tentativa mais recente estava em uma transação PostgreSQL aberta havia cerca de 30 minutos, sem publicação confirmada. A causa identificada é que a leitura dos detalhes Bling ocorre dentro da transação; o próximo ajuste precisa mover essas chamadas para staging seguro em blocos e manter a publicação final atômica. Não declarar a correção comprovada na conta até o lote terminar. A T01 continua sem a nova build e precisa ser conferida depois da atualização. O worker informou `GOOGLE_DRIVE_FOLDERS_NOT_CONFIGURED`, e não há saldo atual oficial separado por banco. Não houve alteração de tela ou das regras de sinal aprovadas. Percentuais permanecem 12,1% concluído / 87,9% restante; BK-058, BK-059 e BK-062 em 5% cada. Sem previsão confiável de término antes da carga de pagar concluir, das fontes serem normalizadas e dos dados aparecerem e serem conferidos nas telas. Consulte [status simples](./STATUS-ATUAL-2026-11-02.md) e [auditoria detalhada](./evidence/BLING-DATA-PROJECTION-AUDIT-2026-11-02.md).

### Fotografia operacional inicial — 02/11/2026, 19:29

Na primeira inspeção, a carga ainda não havia terminado: Contas a Receber estava em dados brutos, Contas a Pagar estava processando e `/caixas` ainda não tinha sido publicado. Essa fotografia foi atualizada acima após consultar os lotes reais no banco.

## O que queremos entregar

Concluir o backlog aprovado do Majucau e entregar primeiro um protótipo que possa ser testado e homologado. Depois da homologação, seguir para a finalização e entrada em produção previstas no próprio backlog.

## Regras que devem ser preservadas

- Não alterar telas já aprovadas.
- Não alterar regras financeiras ou de negócio aprovadas.
- Se houver dúvida sobre um requisito, dado ou interpretação, parar essa parte do trabalho e perguntar antes de implementar.
- Nunca alterar telas aprovadas nem regras financeiras ou de negócio sem autorização explícita.
- Registrar cada avanço, teste, pendência e próximo passo no projeto e enviar as atualizações ao GitHub.

## Andamento registrado

- **Sinal de saída em Contas a Pagar — 02/11/2026:** Gisele esclareceu que conta a pagar representa saída e deve aparecer negativa nos resultados financeiros. Removi a rejeição de `saldo` negativo na normalização; também converto para negativo os saldos que o Bling envia positivos, mantenho o sinal quando já vem negativo, permito esse valor no banco e incluí as saídas nos totais, vencimentos e linhas existentes de T04/T01. A interface/desenho não foi alterada. `scripts/verify.ps1` passou localmente; como não havia DSN de teste configurado, preparei PostgreSQL 18 descartável e executei a suíte de integração afetada. Ela encontrou uma expectativa antiga (`+150.2500`) no teste; atualizei para `-150.2500` e as quatro suítes de integração PostgreSQL passaram. A CI inicial `41533971213` detectou essa expectativa antiga; a nova CI [#41535352924](https://github.com/guilhermejacyzin/majucau/actions/runs/41535352924) passou em Windows e PostgreSQL. O protótipo ainda precisa receber a migration, sincronizar o Bling e ter os números conferidos. BK-058/BK-059 estão em 5% cada; projeto estimado em 12,1% concluído (87,9% restante). Evidências: `docs/evidence/BLING-PAYABLE-OUTFLOW-SIGN-2026-11-02.md` e `docs/evidence/PAYABLE-OUTFLOW-POSTGRES-TEST-FIX-2026-11-02.md`.
- **Fluxo de Caixa Bling — 02/11/2026:** a carga agora normaliza movimentos de `/caixas`, separa entrada de saída e faz o pagamento realizado aparecer negativo nos indicadores mensais existentes. A tentativa de Caixa/Bancos não é mais pulada por falha em Contas a Pagar. Os testes Go focados e os checksums passaram. Neste registro inicial, a integração PostgreSQL local ainda não tinha sido executada e a nova migration precisava chegar ao protótipo. BK-062 está em 5% (95% restante). Após a correção do sinal de Contas a Pagar, a média geral foi atualizada para 12,1% (87,9% restante). Próximo passo: CI no push, carregar as migrations, reiniciar e comparar os valores reais com o Bling. Evidência: `docs/evidence/BLING-CASH-MOVEMENTS-NORMALIZATION-2026-11-02.md`.

- **Correção do smoke de serviço Windows — 02/11/2026:** a CI [#41355117965](https://github.com/guilhermejacyzin/majucau/actions/runs/41355117965) confirmou que o worker já estava `Running`, mas o helper retornava erro porque a consulta ao Windows ultrapassava o prazo no instante da resposta. Ajustei a espera para aceitar o estado correto quando confirmado e acrescentei teste de regressão. `go test ./internal/installer` e `git diff --check` passaram localmente; nova CI necessária para concluir a validação no runner. Nenhuma tela ou regra financeira mudou. Progresso do projeto permanece 12,0% (88,0% restante); evidência: `docs/evidence/WINDOWS-WORKER-STATE-DEADLINE-2026-11-02.md`.
- **Diagnóstico claro da permissão Bling — 01/11/2026:** corrigi o tratamento do HTTP 403 recebido ao consultar detalhe de categoria. O Majucau agora informa o nome exato da permissão de leitura necessária (`Categorias — Receitas e Despesas`) e orienta refazer a autorização, sem mostrar a resposta interna do provedor. Os testes focados do adapter e worker e `git diff --check` passaram localmente. Essa mudança não altera o cadastro Bling, não conclui OAuth e não comprova conexão real. BK-041 permanece em 80% (20% restante); projeto em 12,0% (88,0% restante). Próximo passo: salvar o escopo de leitura no aplicativo Bling, concluir a autorização pelo Majucau e repetir o teste real. Evidência: `docs/evidence/BLING-CATEGORY-SCOPE-DIAGNOSTIC-2026-11-01.md`.
- **Governança do repositório — 01/11/2026:** adicionei `.github/CODEOWNERS` para solicitar revisão do proprietário do repositório em todas as mudanças e expliquei em `CONTRIBUTING.md` que isso não ativa proteção de branch nem exige aprovação/CI. A conta conectada tem permissão de escrita, sem administração; não foi possível ativar essas regras. BK-025 avançou de 70% para 80%. Backlog atual: 126 tarefas ativas (7 concluídas, 20 em andamento, 99 não iniciadas), 12,0% concluído e 88,0% restante. Atualizei a planilha oficial; preservei suas fórmulas e conferi visualmente o resumo e BK-025.

- **Estado atualizado da credencial Bling — 01/11/2026:** confirmei somente que o arquivo protegido das credenciais existe no cofre local; não li seu conteúdo. A última captura do Majucau mostra a autorização interrompida (`BLING_NOT_CONNECTED`), e uma chamada de API registrada separadamente retornou HTTP 403 ao consultar categorias. A situação correta é: o segredo não precisa ser salvo de novo; a autorização/permissão e a sincronização ainda precisam ser confirmadas no fluxo do próprio Majucau. Nenhuma permissão externa, tela ou regra foi alterada. Evidência: `docs/evidence/BLING-AUTHORIZATION-STATE-2026-11-01.md`. BK-041 continua em 80%; projeto em 11,9% concluído / 88,1% restante.
- **Correção dos verificadores locais do Windows — 01/11/2026:** corrigi a análise do template `go list` no Windows PowerShell 5.1 e a leitura das mensagens em português do verificador NSIS (BOM UTF-8). `scripts/verify.ps1` passou com testes Go, limites de arquitetura, vet, govulncheck, migrations, SQLC, scan de secrets, NSIS, lint, typecheck, 61 testes frontend, build e `npm audit` sem vulnerabilidades. O bundle `frontend/dist` não pôde ser movido pelo Windows e ficou registrado para limpeza manual sem interromper processos ativos. BK-025 permanece em 70%; projeto em 11,9% / 88,1%. Evidência: `docs/evidence/WINDOWS-LOCAL-VERIFICATION-2026-11-01.md`.
- **Navegação T16/T17 e Integrações — 01/11/2026:** corrigi o encaminhamento incorreto de Parâmetros e Usuários para Integrações; removi da tela de Integrações a configuração direta da Nuvemshop, conforme a decisão registrada; e mantive sem valores os dados de T16/T17 que ainda não têm fonte. `scripts/verify.ps1` passou com 60 testes de frontend, verificações Go, lint, typecheck, build e auditoria de dependências. T16/T17 não estão concluídas, o percentual permanece 11,9% / 88,1%, e a homologação real do Bling segue pendente. Evidência: `docs/evidence/T16-T17-ROUTING-AND-INTEGRATIONS-UI-2026-11-01.md`.
- **Correção do verificador local do backlog — 01/11/2026:** encontrei uma falha reproduzível no Windows PowerShell 5.1: a leitura do JSON estruturado tratava a lista inteira de tarefas como um único registro e recusava o backlog real. Corrigi a leitura no script de governança, sem alterar o produto. O teste de regressão e a conferência do backlog passaram tanto no Windows PowerShell 5.1.19041.6456 quanto no PowerShell 7.6.5: 126 tarefas ativas, 7 concluídas, 20 em andamento e 99 não iniciadas; 11,9% concluído e 88,1% restante. A CI [#41334076496](https://github.com/guilhermejacyzin/majucau/actions/runs/41334076496) passou nos quatro trabalhos, incluindo Windows e PostgreSQL. Esta manutenção não marca nenhuma tarefa do produto como concluída. Evidência: `docs/evidence/BACKLOG-PS51-ROOT-ARRAY-2026-11-01.md`.
- **Navegação da T01 para as telas de detalhe — 01/11/2026:** os botões e links existentes “Ver detalhes” agora abrem os módulos correspondentes (caixa, receber, pagar, DRE, estoque, produção e compras). Mantive posição, texto, desenho, cards e cálculos; não acrescentei busca externa. A T01 e os detalhes continuam usando os dados fornecidos pelo snapshot Majucau. 57 testes em 6 arquivos, lint e typecheck passaram localmente; a CI [#41274539700](https://github.com/guilhermejacyzin/majucau/actions/runs/41274539700) passou nos quatro jobs, inclusive Windows e PostgreSQL. A captura da janela expirou, então o clique manual no protótipo não foi confirmado. Evidência: `docs/evidence/EXECUTIVE-DETAIL-DATA-FLOW-2026-10-25.md`. BK-102 permanece em 1%; esta mudança cobre só a navegação, e a estimativa do projeto continua 11,9% concluído / 88,1% restante.
- **Indicação de dado parcial na T01 — 01/11/2026:** Gisele aprovou mostrar o valor parcial com o aviso “Parcial”. A interface agora acrescenta “Parcial” à linha de apoio que já existe nos cards ligados ao snapshot; mantém o mesmo valor e não adiciona elementos nem altera espaço/desenho. Valores confirmados permanecem iguais. A suíte local passou com 58 testes em 6 arquivos, além de lint e typecheck; a CI [#41279100812](https://github.com/guilhermejacyzin/majucau/actions/runs/41279100812) passou nos quatro trabalhos, incluindo Windows e PostgreSQL. Evidência: `docs/evidence/EXECUTIVE-DETAIL-DATA-FLOW-2026-10-25.md`.
- **Retirada T05 — confirmação de Gisele, 01/11/2026:** perguntada se ainda localizava a página ou referência de Conciliação, Gisele respondeu “Não localizei nada”. A página independente, navegação T05 e alerta residual já haviam sido removidos e publicados; o card aprovado de Contas a Receber permanece.
- **Auditoria de dados da T01 — 01/11/2026:** o painel e a tela de Contas a Receber compartilham o mesmo total; o mesmo vale para Contas a Pagar. Saldo por banco, menor saldo 30/60 dias, gráfico, distribuição, vendas, margem, estoque, produção e compras ainda não são entregues pelo snapshot. Sem dados, a tela mantém “—”; não há consulta direta ao Bling ao clicar. Não foi possível confirmar saldos de Itaú ou Mercado Pago porque ainda não existe saldo por conta no contrato. A tela ainda não gera aviso dinâmico de fonte faltante. O caso de valor parcial foi resolvido conforme aprovação de Gisele: agora recebe o rótulo “Parcial” na linha de apoio existente. Evidência: `docs/evidence/EXECUTIVE-DETAIL-DATA-FLOW-2026-10-25.md`. O progresso geral permanece 11,9% concluído / 88,1% restante.
- **Atualização do protótipo T01 — 01/11/2026:** confirmei que a página e o botão T05 já não existiam; a Visão Executiva ainda exibia um alerta legado que parecia manter a tela de Conciliação. Removi somente esse alerta. Mantive os demais cards da Visão Executiva, o card aprovado de Contas a Receber e todas as regras internas. O protótipo atualizou por hot reload; 46 testes, lint e typecheck passaram. A CI [#41270518884](https://github.com/guilhermejacyzin/majucau/actions/runs/41270518884) passou nos quatro jobs e o commit `e2bdb90` foi enviado ao GitHub. O progresso do projeto permanece em 11,9% concluído (88,1% restante), pois essa remoção de referência visual não conclui uma tarefa de dados do backlog.
- 127 tarefas registradas; uma (BK-055/T05) está fora de escopo. Das 126 ativas, 7 estão concluídas, 20 em andamento e 99 não iniciadas.
- Progresso estimado atualizado: **11,9% concluído; 88,1% restante**. Essa média serve para acompanhamento do backlog e não prova que o sistema esteja pronto para homologação ou produção.
- Resumo em linguagem simples, com o que está pronto, validado e pendente em 31/10/2026: [STATUS-ATUAL-2026-10-31.md](./STATUS-ATUAL-2026-10-31.md).
- Registro integral do processo, com o estado real do protótipo, decisões aprovadas, evidências, tarefas pendentes e ordem segura de retomada: [PROCESSO-REAL-PROJETO-MAJUCAU-2026-10-31.docx](../artifacts/planejamento/outputs/PROCESSO-REAL-PROJETO-MAJUCAU-2026-10-31.docx).
- **Pré-checagem da conexão real do Bling — 31/10/2026:** conferi o cofre usado pelo protótipo sem ler seu conteúdo; o arquivo protegido `bling_credentials_v1.dpapi` não existe. O protótipo não estava aberto, então iniciei `scripts/start-prototype.ps1`: o banco isolado PostgreSQL 18 iniciou na porta 55438, o worker local iniciou e a janela Wails abriu no painel sem dados confirmados. Não houve OAuth, teste da API nem leitura de dados financeiros reais. A política do navegador também negou a leitura da página Bling; não tentei contornar. A janela está aberta para a responsável entrar em Integrações e salvar o Client Secret diretamente no campo protegido. **BK-041 está 80% concluída (20% restante); o projeto está estimado em 11,8% concluído (88,2% restante).** Nenhuma tela aprovada ou regra financeira mudou. Evidência: `docs/evidence/BLING-CONNECTION-PRECHECK-2026-10-31.md`.
- **CAPEX acumulado — início confirmado e estado da integração — 26/10/2026:** Gisele confirmou que o card começa em **01/01/2026 (inclusive)**. Padronizei essa data na política da DRE, na decomposição funcional e no contrato de evidências; a implementação diária do Bling já usa essa data como início do filtro de `/caixas`. A rotina guarda movimentos como RAW, mas ainda não os classifica como CAPEX nem preenche os cards. Tentei conferir a sessão Bling autorizada no Chrome; a proteção do navegador recusou a leitura da página e proibiu contornar o bloqueio por outra superfície. O PDF e o print existentes não ligam categoria, data e valor em cada linha; por isso, os cards continuam sem valor confirmado. Nenhuma tela ou regra financeira foi alterada. BK-007 continua em 20% (80% restante); projeto em 11,8% (88,2% restante). Próximo passo: usar uma exportação sanitizada linha a linha com categoria, data de pagamento/liquidação e valor, e depois conciliar os totais antes de exibir valores.
- **Dados de Contas a Pagar do Bling ligados ao painel — 26/10/2026:** concluí a primeira conversão da carga diária completa da API para registros organizados. A obrigação, o fornecedor e a categoria mantêm suas respostas RAW e lineage; as telas Visão Executiva e Contas a Pagar usam o mesmo retrato completo. A publicação, o cursor e o sucesso são atômicos: uma referência inválida preserva o retrato anterior. Testes Go (`go test ./...`), `go vet ./...`, limites de arquitetura, verificação de migrations, busca de segredos e conferência do backlog passaram localmente. A CI [#40310803417](https://github.com/guilhermejacyzin/majucau/actions/runs/40310803417) passou nos quatro jobs, inclusive PostgreSQL e Windows. A CI usa dados de teste; não houve OAuth nem consulta à conta Bling real. Recebíveis, pagamentos realizados, caixa, CAPEX e demais módulos continuam pendentes. BK-041 permanece em 80% até comprovar autenticação, leitura e homologação reais; projeto em 11,8% concluído (88,2% restante). A data inicial aprovada para CAPEX acumulado continua 01/01/2026. Nenhuma tela ou regra financeira foi alterada. Evidência: `docs/evidence/BLING-PAYABLE-API-NORMALIZATION-2026-10-26.md`.
- **Proteção da janela da calculadora — 26/10/2026:** corrigi o cálculo para exigir a data D0 explicitamente, validar que há 61 dias consecutivos, que D0 está marcado como provisório e D+1–D+60 como projetados, que cada saldo fecha com entradas, saídas e ajustes, e que o fechamento de cada dia vira a abertura do seguinte. A sugestão de reserva também confere D0. A fórmula D-003-A/D-003-C, a reserva mínima, as telas e os valores não mudaram. O teste focal e `scripts/verify.ps1` passaram localmente. A CI [#40310803417](https://github.com/guilhermejacyzin/majucau/actions/runs/40310803417) passou nos quatro jobs, inclusive verificação PostgreSQL e Windows; os dados são de teste e não houve uso de dados reais. BK-006 permanece em 30%, pois ainda faltam ligar a regra às fontes aprovadas e provar entradas reproduzíveis; projeto em 11,8% (88,2% restante). Evidência: `docs/evidence/APPLICATION-D0-PROJECTION-VALIDATION-2026-10-26.md`.
- **Cálculo dos cards EBIT e EBITDA — 26/10/2026:** implementei a conta separada das linhas da DRE conforme o exemplo aprovado: EBIT usa o resultado operacional após depreciação/amortização; EBITDA soma de volta a despesa reconhecida no período. A função usa moeda exata, rejeita depreciação positiva e mantém os dois valores indisponíveis quando falta resultado ou depreciação comprovados. O exemplo de R$ 120.000 de EBIT com R$ 30.000 de depreciação produz R$ 150.000 de EBITDA. `scripts/verify.ps1` passou; nenhuma tela nem regra foi redesenhada. BK-007 permanece em 20% porque ainda faltam validação contábil da empresa, mapeamento de contas/fontes e conciliação com dados reais; os cards continuam sem valor real. Regra registrada em `docs/DRE-ACCOUNTING-POLICY-v1.md`.
- **Verificação da ponte OAuth do Bling — 26/10/2026:** o conector Sites confirma que “Majucau Bling Bridge” está publicada na versão 16 e no endereço cadastrado no aplicativo Bling. Abri a fonte exata da versão 16, commit `fdce727d8f3d868b5bea418d52208039054e7cf8`, em `artifacts/cache/sites/majucau-bling-bridge`. O código encaminha o retorno OAuth ao endereço local fixo `127.0.0.1:43821`; os 28 testes, a compilação e a validação do pacote passaram. A auditoria de dependências de produção não encontrou vulnerabilidades; a auditoria completa apontou quatro alertas moderados somente no conjunto de ferramentas de desenvolvimento (`drizzle-kit`/`esbuild`), sem atualizar ou rebaixar versões automaticamente. O código do Majucau já usa o endereço atual `https://api.bling.com.br/Api/v3`, portanto não encontrei necessidade de alterar o host. A verificação segura do cofre continua mostrando ausência do arquivo DPAPI do Client Secret; nenhum segredo foi lido. Não houve autorização OAuth, chamada real ou sincronização. O worker aberto continua sendo a versão anterior à correção de erro e precisa reiniciar pelo ciclo normal do protótipo. Próximos passos desta mesma tarefa: reiniciar o protótipo, salvar o Client Secret diretamente na tela do Majucau e concluir OAuth, teste e sincronização. BK-041 continua em 80% (20% restante); o projeto permanece em 11,8% (88,2% restante). Nenhuma tela ou regra financeira mudou.
- **Erro de sincronização Bling mais claro — 26/10/2026:** confirmei no código que a falta do Client Secret retornava `BLING_SECRET_REQUIRED`, mas a sincronização diária a convertia em `BLING_SYNC_FAILED`. Corrigi o código e a mensagem em português; o código também aparece no erro da sincronização manual. `go test -count=1 ./cmd/worker ./internal/integrations/bling` passou, e a CI [#40266621491](https://github.com/guilhermejacyzin/majucau/actions/runs/40266621491) passou nos quatro jobs. A alteração foi enviada no commit `2e974a7`. A conferência atual do processo ativo confirmou que o worker está em modo de desenvolvimento, usando `artifacts/retained/postgresql-dev/credentials/worker-vault`; essa pasta contém somente os marcadores `.entropy` e `.scope`, sem `bling_credentials_v1.dpapi`. O segredo não foi lido e nenhuma chamada real ao Bling aconteceu. O worker ativo foi iniciado antes da correção, então ainda precisa ser reiniciado pelo ciclo normal do protótipo para carregar o código novo. Nenhuma tela ou regra financeira foi alterada. BK-041 permanece em 80% (20% restante), e o backlog geral em 11,8% (88,2% restante). Próxima dependência: encerrar e reabrir o protótipo para atualizar o worker, salvar o Client Secret na tela do Majucau e confirmar `secret_configured:true`; depois concluir OAuth e testar a conexão real.
- **Correção da atualização compartilhada — 26/10/2026:** após sincronização Bling bem-sucedida ou importação total/parcial de recebimentos do Bling e do Nuvem Pago, a aplicação agora busca novamente o mesmo snapshot usado pela Visão Executiva e pelas telas de detalhe, sem exigir que a pessoa saia de Integrações. Operação falha não provoca atualização; erro na consulta nova mantém o último snapshot válido. A alteração foi somente de comportamento, sem mudar desenho aprovado nem regra financeira. Verificação: 26 testes de `App.test.tsx`, `npm run build` e `npm run lint` passaram. Limite confirmado: a API do Bling ainda guarda respostas em `RAW_ONLY`; esta correção não transforma nem apresenta esse conteúdo como dado financeiro. BK-040 (contrato/cobertura real) e OAuth real da BK-041 continuam necessários para completar o ciclo de dados. Esta correção está concluída (0% restante); o progresso geral do backlog permanece 11,8% (88,2% restante).
- **Revisão do JWT e do cofre Bling — 26/10/2026:** comparei o código com o [guia oficial de migração JWT do Bling](https://developer.bling.com.br/migracao-jwt). O conector já envia `enable-jwt: 1` na troca e renovação de token e nas requisições autenticadas; `go test ./internal/integrations/bling ./cmd/worker` passou. A verificação local do worker ativo encontrou apenas os metadados técnicos `.entropy` e `.scope` no cofre; falta o arquivo cifrado `bling_credentials_v1.dpapi`. O código `BlingCredentialService.Load` informa `secret_configured:false` quando essa credencial não existe. Portanto, esta instância ainda não consegue completar OAuth; a causa confirmada é configuração local ausente, não a migração JWT. Nenhum segredo foi lido. Não houve chamada real ao Bling. Próximo passo: salvar o Client Secret do aplicativo na tela do Majucau, confirmar o estado `secret_configured:true`, conectar e autorizar; depois validar a cobertura real antes de liberar dados financeiros. O navegador continuou negando acesso à aba do Bling pela política de origem, sem tentativa de contorno.
- **Mapa confirmado no backlog v2:** BK-039 — execução de trabalhos em segundo plano, 50%; BK-040 — validar cobertura real dos dados do Bling, 0%; BK-041 — adaptador/autenticação/leitura do Bling, 80%; BK-042 — leitura das três estruturas do Drive, 70%. A configuração de Client Secret e OAuth é BK-041, não BK-039.
- **Esclarecimento de execução — 25/10/2026:** as CI [#40248166091](https://github.com/guilhermejacyzin/majucau/actions/runs/40248166091) e [#40249171034](https://github.com/guilhermejacyzin/majucau/actions/runs/40249171034) terminaram com resultado geral “sucesso”, mas, por serem mudanças apenas documentais, só executaram `detect-changes` e `verify-backlog`; PostgreSQL e Windows foram pulados. A CI completa #40245975900, registrada abaixo, passou nos quatro trabalhos. Nenhuma dessas execuções chamou a API real do Bling. O protótipo local está aberto, mas o worker informa `NOT_CONFIGURED` e `secret_configured:false`; ainda não houve OAuth nem sincronização real. Para executar essa etapa, o Client Secret precisa ser salvo na tela do Majucau e a conexão autorizada.
- **Revalidação da primeira tarefa crítica — 25/10/2026:** o worker ativo respondeu à consulta somente leitura com `CLIENT_ID_SAVED=false`, `REDIRECT_URI_SAVED=false` e `SECRET_CONFIGURED=false`; portanto, esta instância ainda não recebeu um salvamento completo do Bling. Os testes locais direcionados passaram: Go (`internal/integrations/bling` e `cmd/worker`) e interface (30 testes de `App.test.tsx`/`bootstrap.test.ts`). Isso verifica o caminho local e os estados da tela, mas não substitui OAuth nem chamada real. Não encontrei falha reproduzível de código no caminho de salvamento; BK-041 continua aguardando a configuração no protótipo. Evidência: `docs/evidence/PROTOTYPE-RESUME-2026-10-25.md`.
- **CI de 25/10/2026:** o job PostgreSQL do commit `351d167` passou, incluindo a persistência de retry. O primeiro job Windows falhou no smoke de remoção do serviço; acrescentei códigos sanitizados. A execução completa [CI #40245975900](https://github.com/guilhermejacyzin/majucau/actions/runs/40245975900) passou nos quatro jobs. A falha anterior não se repetiu e não teve causa determinística confirmada. O backlog v2 mantém BK-039 (trabalhos em segundo plano) em 50%; a autenticação e leitura do Bling pertencem à BK-041 (80%), e a leitura do Drive à BK-042 (70%). BK-040 (validar cobertura real do Bling) continua em 0%. A homologação real das fontes ainda falta. Nenhuma tela aprovada ou regra financeira foi alterada.
- **Retomada em 25/10/2026:** iniciei novamente o protótipo pelo roteiro oficial. PostgreSQL isolado, worker e interface estão ativos. A leitura segura do estado do worker por Named Pipe retornou Bling `NOT_CONFIGURED` e `secret_configured:false`; o arquivo DPAPI do Client Secret não existe. Nenhum segredo foi lido; não houve OAuth, chamada real à API nem sincronização. A revisão do caminho de salvamento não encontrou defeito de código comprovado; a credencial ainda não foi configurada. No backlog v2, BK-041 (adapter de leitura Bling) está em 80%, BK-040 (cobertura de dados Bling) em 0%, BK-042 (leitura Drive) em 70% e BK-039 (execução em segundo plano) em 50%. Próximo passo da BK-041: a usuária salva o Client Secret dentro do Majucau, conecta e autoriza; depois validamos teste, paginação e integração dos dados. Nenhuma tela aprovada ou regra financeira mudou. Evidência: `docs/evidence/PROTOTYPE-RESUME-2026-10-25.md`.
- **Atualização técnica em 25/10/2026:** corrigi a gravação da quantidade de tentativas HTTP repetidas nos lotes de sincronização de Bling e Drive. A contagem só aumenta quando uma nova tentativa realmente é enviada; falhas e sucessos persistem o número no banco. Atualizei o Go para 1.26.10 e corrigi versões vulneráveis de Vite/Vitest no frontend. Os testes locais de retry, Bling e Drive passaram; a CI #40245161243 aprovou PostgreSQL e a CI #40245975900 passou por completo. BK-039 permanece em 50% no escopo de trabalhos em segundo plano; a autenticação Bling está em BK-041 (80%) e a leitura Drive em BK-042 (70%). Ainda faltam credenciais e homologação reais. Nenhuma tela aprovada ou regra financeira mudou. Evidências: `docs/evidence/RETRY-COUNT-AND-DEPENDENCIES-2026-10-25.md` e `docs/evidence/WINDOWS-WORKER-SERVICE-LIFECYCLE-2026-10-19.md`.
- **Ponto de parada em 19/10/2026 às 09:00 (Brasília):** reabri `scripts/start-prototype.ps1` no ambiente isolado do Majucau. PostgreSQL 18 limitado a `127.0.0.1:55438`; worker e interface iniciados. O Bling permanecia `NOT_CONFIGURED` (`secret_configured:false`), sem OAuth nem sincronização. A revisão de código não encontrou defeito no envio e salvamento protegido do segredo; o bloqueio era a configuração ainda não concluída. Esse fluxo e a paginação real pertencem a BK-041; BK-039 é a execução dos trabalhos agendados e segue parcial. O Client Secret deve ser salvo na tela do Majucau, nunca enviado no chat. Depois, verificar OAuth, teste, paginação e sincronização. A rotina diária e serviço persistente permanecem relacionados a BK-039; Drive e cobertura de dados seguem BK-042/BK-040. Evidência: `docs/evidence/PROTOTYPE-BLING-HANDOFF-2026-10-19.md`.
- Corrigi o horário dos arquivos do Drive: quando o worker inicia depois das 09:30, ele agora espera a próxima execução diária em vez de coletar imediatamente. Isso garante que um arquivo recebido após o horário combinado só seja processado às 09:30 do dia seguinte. A agenda do Bling permanece independente. Testes locais e a CI completa #39214216651 passaram; nenhuma tela ou regra financeira foi alterada. Evidência: `docs/evidence/DRIVE-NEXT-DAY-SCHEDULE-2026-10-19.md`.
- Corrigi a configuração do Bling: os campos Client ID e endereço de retorno agora aparecem preenchidos com os dados públicos do aplicativo já fornecidos pela usuária quando ainda não há valores salvos. Eles continuam editáveis e só são gravados ao clicar em “Salvar configuração”; valores já salvos continuam prevalecendo. O Client Secret não é preenchido, não é revelado e deve ser informado no Majucau, onde o worker o protege. Nenhuma tela aprovada ou regra financeira foi alterada. A compilação completa do app, worker, auxiliar, instalador e pacote portátil passou; 33 testes frontend, os testes Go e as verificações locais também passaram. A usuária precisa instalar/abrir o novo pacote, salvar o Client Secret do aplicativo no Majucau e autorizar a conexão. Não houve conexão real ao Bling. Evidência e hashes: `docs/evidence/BLING-INSTALLER-UPDATED-2026-10-18.md`.
- Próxima entrega em andamento: confirmar a CI PostgreSQL da validação do Drive e, depois, validar a integração real do Drive e do Bling. O caminho estrutural agora cobre as três fontes aprovadas, mas nenhum arquivo real foi importado.
- Nesta atualização, o Majucau passou a guardar páginas confirmadas do Bling e retomá-las depois de uma interrupção. A publicação do novo retrato acontece inteira ou não acontece. A CI do GitHub passou para o commit `951d4a6`.
- Nesta execução, corrigi uma suposição insegura: página vazia sem explicação do Bling não comprova que a lista terminou. O sistema agora falha com segurança, preserva os dados válidos anteriores e não avança o cursor. Os testes locais, `go vet`, teste PostgreSQL, verificação do backlog e CI Windows passaram no commit `aff28d3` ([CI #39173420786](https://github.com/guilhermejacyzin/majucau/actions/runs/39173420786)).
- No Drive, a listagem agora tem checkpoint persistente de cada página, versões de metadados e publicação atômica do inventário completo. Se a execução falhar, o retrato anterior permanece e a leitura pode continuar do último marcador confirmado. Depois de incluir os modelos SQLC, a CI completa passou no commit `ef83bed` nos quatro jobs Windows, PostgreSQL, backlog e detecção de mudanças. BK-042 está em 52%; não houve homologação real.
- Em 18/10, a leitura do Drive passou a percorrer subpastas dentro das mesmas três raízes aprovadas. O progresso de cada pasta e página fica salvo; se houver interrupção, o worker retoma e só publica o inventário completo. O staging privado está ligado ao importador de CSV de recebimentos futuros, que mantém arquivos atrasados como pendentes. O teste local completo passou; o teste de retomada com PostgreSQL foi acrescentado à CI. A pasta real é `Meu Drive/MAJUCAU_INTELLIGENCE_INPUT`; os IDs foram identificados, mas não foram gravados no Git nem configurados localmente. A identidade técnica/credencial ainda não foi provisionada, e o CSV disponível no Drive estava desatualizado; não houve download nem importação de valores reais. BK-042: 68% estimado; projeto: 11,7% estimado pela média das 127 tarefas. Isso não representa homologação nem prontidão de produção.
- A conferência da regra JWT do Bling confirmou que o código envia `enable-jwt: 1` ao trocar e renovar tokens e em todas as consultas autenticadas. Isso confirma compatibilidade do código, mas não a autorização da conta real.
- Em 19/10, preparei um caminho seguro para configurar a leitura do Drive sem alterar telas: a chave técnica e os três IDs são gravados juntos no cofre DPAPI; o pedido vem por Named Pipe com SID Windows autenticado; e a alteração gera auditoria sanitizada no PostgreSQL. A agenda das 09:30 continua ativa e relê a configuração protegida. As suítes focadas e `scripts/verify.ps1` passaram localmente, inclusive 33 testes de interface, build, `go vet`, `govulncheck`, scan de secrets e `npm audit`; a CI #680 passou nos quatro jobs: backlog, detecção de mudanças, PostgreSQL e Windows; a migration, as permissões e a correção dos caminhos locais foram validadas. A conta humana confirmada continua sendo `financeiro@majucau.com.br`; nenhuma credencial técnica foi criada nem configurada. Evidência: `docs/evidence/GOOGLE-DRIVE-CREDENTIAL-PROVISION-2026-10-19.md`.
- Nesta execução, o caminho de recebimentos futuros passou a validar TSV em fluxo dentro do staging privado, aplicando os mesmos limites de campo, registro e quantidade de colunas, checando cancelamento e limpando os temporários. TSV válido ou inválido continua pendente e não produz fatos financeiros, porque o contrato ainda não foi aprovado. Acrescentei um teste regressivo confirmando que uma pasta de recebimentos vazia é registrada como fonte ausente/parcial, conforme a regra aprovada para arquivos externos indisponíveis às 09:30. `scripts/verify.ps1` passou por inteiro; a CI #682 também passou nos quatro jobs: detecção de mudanças, backlog, PostgreSQL e Windows. Nenhuma tela ou regra financeira mudou. Evidência: `docs/evidence/DRIVE-TSV-STREAMING-PENDING-2026-10-19.md`. BK-042 permanece em 70%; esta validação não comprova sincronização real.
- Na etapa anterior, o worker passou a validar JSON em fluxo dentro de `02_nuvem_pago/recebimentos_futuros`; não interpreta os campos e mantém todo arquivo pendente até existir contrato aprovado. O commit `40955cb` foi enviado ao GitHub e a verificação completa local passou. O resultado remoto da CI não ficou disponível para confirmação. Evidência: `docs/evidence/DRIVE-JSON-STREAMING-PENDING-2026-10-19.md`.
- Nesta etapa, o worker também reconhece e valida `.xls` em fluxo no mesmo caminho. O leitor limita o arquivo a 64 MiB, linhas/abas/células e 256 colunas antes de alocar a linha; planilhas válidas, inválidas e acima dos limites continuam pendentes, sem criar valores financeiros. Arquivos temporários são removidos. `scripts/verify.ps1` passou integralmente e o commit `deba395` foi enviado à branch `codex/majucau-artifact-consolidation`. Consultei a conexão do GitHub, mas ela não retornou status nem execução de workflow para esse SHA; a CI remota fica **não confirmada**. Evidência: `docs/evidence/DRIVE-XLS-STREAMING-PENDING-2026-10-19.md`. BK-043 permanece em 40% (60% restante), porque validar a estrutura não substitui aprovar os layouts e interpretar os dados. O projeto segue em 11,7% concluído e 88,3% restante.
- A revisão de segurança do leitor `.xlsx` corrigiu um limite que faltava: agora textos, atributos, comentários, CDATA e declarações XML têm teto individual de 1 MiB aplicado enquanto os bytes são lidos, antes de o decoder formar o token. Cinco casos acima do limite são recusados sem publicar linhas nem deixar temporários. `scripts/verify.ps1` e `scripts/verify-backlog.ps1` passaram; o `govulncheck` não encontrou vulnerabilidades alcançáveis e registrou uma vulnerabilidade em módulo requerido sem chamada alcançável. O commit `d777be5` foi enviado e a CI [#39204918731](https://github.com/guilhermejacyzin/majucau/actions/runs/39204918731) passou nos quatro trabalhos: detecção de mudanças, backlog, Windows e PostgreSQL. Nenhuma planilha real foi lida e nenhum valor financeiro foi importado. Evidência: `docs/evidence/DRIVE-XLSX-XML-TOKEN-LIMIT-2026-10-19.md`. BK-043 continua em 40% (60% restante), e a média do projeto continua em 11,7% (88,3% restante); esta proteção não altera as regras, telas ou contratos aprovados.
- Em 19/10, implementei o cálculo aritmético da DRE própria do Majucau para valores já classificados: linhas aprovadas, período obrigatório, decimal exato e totais dependentes indisponíveis quando falta qualquer entrada. Os testes cobrem um caso financeiro de referência, falta de CMV e overflow. `scripts/verify.ps1` passou por completo: testes Go, revisão arquitetural, `go vet`, segurança, instalador e frontend (33 testes). BK-066 passou de 0% para 5%; ainda faltam mapeamento contábil, lançamentos reais, conciliação e publicação dos resultados. Não alterei telas nem regras de negócio, não conectei fontes e não marquei os valores como confirmados. A média do backlog foi recalculada para 11,8% concluído e 88,2% restante. Evidência: `docs/evidence/DRE-CALCULATION-ENGINE-2026-10-19.md`.
- A meta persistida segue **ativa**. Em 19/10, abri o Drive no mesmo Chrome e confirmei que a sessão está conectada como `financeiro@majucau.com.br`; a pasta `MAJUCAU_INTELLIGENCE_INPUT` aparece. Naquela primeira conferência, não abri nem alterei documentos. A conta humana de consulta é separada da identidade técnica somente leitura que o worker ainda precisa.
- Nesta continuação, conferi em modo somente leitura as estruturas das três fontes no Drive. O Excel de `01_perdas_operacionais` contém dados pessoais e anotações operacionais, mas não valor financeiro direto por ocorrência; passa pela validação estrutural em fluxo, sem interpretação financeira. O CSV de `03_nuvem_envio/Frete` também continua sem contrato/importador financeiro aprovado. Os arquivos visíveis tinham data de modificação de 11/09/2026, portanto permanecem pendentes como dados desatualizados. Nenhum valor, nome, telefone ou linha real foi copiado para o Git, nem dado financeiro foi importado. Evidência: `docs/evidence/GOOGLE-DRIVE-READONLY-SCHEMA-INSPECTION-2026-10-19.md`. Projeto permanece em 11,8% estimado; não houve mudança em telas ou regras financeiras.
- Corrigi uma brecha na configuração do Drive: o worker deixou de aceitar IDs de pasta vindos de variáveis do Windows. Agora a leitura só pode ser habilitada pelo pacote protegido que grava juntos a chave de serviço e os três IDs aprovados. O teste regressivo confirma que definir variáveis antigas não habilita o acesso. Isso não alterou telas nem regras financeiras; a validação real da conta de serviço continua pendente. Evidência: `docs/evidence/GOOGLE-DRIVE-PROTECTED-FOLDER-CONFIG-2026-10-19.md`.
- Corrigi a recuperação da rotina diária do Drive: quando o worker começa depois das 09:30, ele recupera a execução prevista daquele dia, na mesma identidade idempotente. Arquivos modificados depois do corte continuam pendentes até a próxima execução das 09:30. Os testes do worker e do agendador passaram. A tarefa BK-039 permanece em 50% porque o worker ainda não é instalado como serviço persistente, e a credencial real do Drive, as permissões, a leitura real e a homologação ainda faltam. Evidência: `docs/evidence/DAILY-GOOGLE-DRIVE-CATCH-UP-2026-10-19.md`.
- Em 19/10, confirmei no Chrome do perfil financeiro que a conta conectada é `financeiro@majucau.com.br` e que a pasta de entrada é `Meu Drive/MAJUCAU_INTELLIGENCE_INPUT`, com as três pastas esperadas. O protótipo continua usando DPAPI do usuário atual; o worker iniciado como serviço agora seleciona DPAPI no escopo da máquina e valida um marcador de escopo, mantendo ACL restrita. A verificação completa local passou: suíte Go, `go vet`, segurança, instalador e interface (33 testes). O serviço ainda não está instalado, e o provisionamento da pasta, credencial do PostgreSQL, identidade técnica do Google e sincronização real continuam pendentes. BK-039 fica em 50%; a média do projeto não muda. Evidência: `docs/evidence/DPAPI-SERVICE-SCOPE-2026-10-19.md`.
- A primeira CI da correção do Drive executou no run #39220194655: backlog passou; o verificador de mudanças rejeitou somente o formato dos percentuais no corpo do commit. Sem reescrever o histórico remoto, conforme `CONTRIBUTING.md`, enviei um commit corretivo separado. Sua CI documental passou no run #39220333458. Depois acrescentei um teste do limite exato das 09:30 e a CI completa passou no run #39220729936, com verificações Go, Windows, instalador, bundle portátil, PostgreSQL e governança. A conta real do Drive e a API real do Bling ainda não foram homologadas.
- Regra aprovada para a rotina das 09:30: processar cada fonte disponível e marcar como pendentes os dados da fonte que não chegou. Uma pasta vazia não substitui os dados anteriores nem é tratada como atualização confirmada; o sistema registra a fonte como ausente/parcial.
- Em 19/10, conectei `01_perdas_operacionais` e `03_nuvem_envio` à validação estrutural em fluxo, além do caminho já existente de recebimentos futuros. CSV, TSV, JSON, XLS e XLSX passam um arquivo por vez por staging privado e limites; os registros de status são guardados no PostgreSQL com contagens apenas, sem nomes nem conteúdo dos arquivos. As fontes de perdas e frete continuam pendentes e não alimentam a DRE, pois ainda não há contrato aprovado. `scripts/verify.ps1` passou localmente. O teste que grava e repete o estado no PostgreSQL foi adicionado, mas não pôde ser executado localmente porque esta máquina não tem `MAJUCAU_TEST_DATABASE_URL`; sua confirmação depende da CI após o push. Evidência: `docs/evidence/DRIVE-ALL-SOURCE-STRUCTURAL-STREAMING-2026-10-19.md`.
- As telas aprovadas e as regras financeiras permaneceram inalteradas.
- Nesta etapa, liguei o instalador NSIS ao ciclo do serviço Windows do worker: uma cópia versionada é registrada como `NT SERVICE\MajucauWorker`, com SID restrito, início automático atrasado, cofre/logs protegidos e remoção segura que preserva dados. Corrigi também a configuração de identidade do Named Pipe para usar uma chave de registro com permissões mínimas, em vez de uma variável de ambiente não documentada. A verificação completa local passou, incluindo os 33 testes de interface; o teste privilegiado do serviço está no CI e ainda aguarda execução. Não instalei serviço nem alterei dados deste computador. BK-039 continua em 50%; o projeto permanece em 11,8% estimado (88,2% restante). Evidência: `docs/evidence/WINDOWS-WORKER-SERVICE-LIFECYCLE-2026-10-19.md`.
- A primeira execução do smoke privilegiado no GitHub, [CI #39231983131](https://github.com/guilhermejacyzin/majucau/actions/runs/39231983131), falhou ao registrar/iniciar o serviço; backlog, mensagem do commit e PostgreSQL passaram. O instalador respondia com erro genérico, então ainda não sabemos qual etapa do Windows falhou. Acrescentei códigos de erro estáveis e diagnóstico sanitizado do Service Control Manager; os testes focados e `scripts/verify.ps1` passaram localmente. Vou usar a próxima CI para identificar e corrigir a causa antes de considerar essa etapa concluída. BK-039 continua em 50% e o projeto em 11,8% estimado (88,2% restante). Nenhuma tela ou regra financeira foi alterada.
- A segunda execução, [CI #39233455017](https://github.com/guilhermejacyzin/majucau/actions/runs/39233455017), também falhou antes de confirmar o serviço e reportou `WORKER_SERVICE_CONFIG_INVALID`; os outros trabalhos passaram e a tentativa temporária foi removida. Os eventos do Windows não identificaram a fase. Agora o código devolve um identificador estável para cada passo de preparação/registro, sem expor dados locais, para localizar e corrigir a falha na próxima CI. Após essa alteração, `scripts/verify.ps1` e `scripts/verify-backlog.ps1` passaram localmente. A etapa continua aberta: BK-039 em 50%; projeto em 11,8% estimado (88,2% restante). Nenhuma tela ou regra financeira foi alterada.
- A terceira execução, [CI #39234596899](https://github.com/guilhermejacyzin/majucau/actions/runs/39234596899), identificou `WORKER_SERVICE_PATH_VALIDATION`. O instalador passava um caminho válido com espaços em `C:\Program Files`, mas o código o analisava como uma linha de comando do serviço, exigindo aspas antes da hora. Separei as duas validações: caminhos de arquivo aceitam espaços, e o caminho do executável é citado tanto na criação quanto na atualização do serviço. A verificação completa local passou com teste regressivo para esse caso. Agora aguardo o novo smoke Windows para confirmar o ciclo inteiro. BK-039 continua em 50%; projeto em 11,8% estimado (88,2% restante). Nenhuma tela ou regra financeira foi alterada.
- A quarta execução, [CI #39235534818](https://github.com/guilhermejacyzin/majucau/actions/runs/39235534818), passou da validação do caminho, mas encontrou aspas duplicadas no executável registrado: a biblioteca Windows já cita o parâmetro de `CreateService`. Removi as aspas manuais só nesse ponto e mantive a citação explícita na atualização da configuração do serviço. O smoke ainda precisa confirmar o restante do ciclo. BK-039 continua em 50%; projeto em 11,8% estimado (88,2% restante). Nenhuma tela ou regra financeira foi alterada.
- A quinta execução, [CI #39236674784](https://github.com/guilhermejacyzin/majucau/actions/runs/39236674784), confirmou que o serviço registrou e iniciou. O smoke parou porque cobrava a existência da subpasta DPAPI `Vault`, que só é criada quando há banco configurado; a CI de serviço não tem esse banco, corretamente. Agora o instalador prepara a pasta vazia `WorkerSecrets\Vault` com ACL restrita, sem criar credenciais, e o smoke verifica sua permissão. A verificação completa local passou; aguardo a CI confirmar o restante do ciclo. BK-039 continua em 50%; projeto em 11,8% estimado (88,2% restante). Nenhuma tela ou regra financeira foi alterada.
- A sexta execução, [CI #39237629665](https://github.com/guilhermejacyzin/majucau/actions/runs/39237629665), chegou à conferência de permissões do Registro com o serviço instalado e iniciado. O teste PowerShell falhou porque o tipo .NET `RegistryRights` não está disponível nesse runner. Substituí a referência ao tipo pelos valores de máscara `KEY_READ` e `KEY_ALL_ACCESS`, iguais aos esperados pelo código Go; a etapa continua aberta até a nova CI passar no ciclo todo. BK-039 continua em 50%; projeto em 11,8% estimado (88,2% restante). Nenhuma tela ou regra financeira foi alterada.
- A sétima execução, [CI #39238763587](https://github.com/guilhermejacyzin/majucau/actions/runs/39238763587), passou nos quatro trabalhos, inclusive o smoke Windows de registrar, iniciar e remover o serviço. Também conferiu conta/SID restrito, início automático atrasado, ACLs de pastas e registro e preservação dos dados. O cofre vazio é preparado pelo instalador com permissões mínimas; nenhuma credencial foi criada. Esta etapa do serviço foi concluída com êxito e está documentada em `docs/evidence/WINDOWS-WORKER-SERVICE-LIFECYCLE-2026-10-19.md`. BK-039 permanece em 50%; ainda faltam VM limpa com reinicialização, configuração segura do PostgreSQL e homologação real do Drive e do Bling. O projeto permanece em 11,8% estimado (88,2% restante). Nenhuma tela ou regra financeira foi alterada.
- Em 19/10, reconstruí e abri o protótipo atual. `scripts/build-windows.ps1 -Installer` passou nas verificações Go, segurança, migrations/SQLC, lint, TypeScript, 33 testes de interface, build Wails e geração do instalador/pacote portátil. Os arquivos consolidados e hashes estão em `artifacts/windows/` e `docs/evidence/BLING-INSTALLER-UPDATED-2026-10-18.md`. A tela já tem os valores públicos do Bling como padrão quando não há configuração salva; o Client Secret não tem valor padrão. Ainda não houve OAuth, chamada real ou sincronização: é necessário salvar o segredo diretamente no Majucau e autorizar a conta. A janela de confirmação do Google Cloud também aguarda confirmação de identidade pela usuária; nenhuma conta técnica ou permissão foi criada.

- **Retomada e diagnóstico — 25/10/2026:** a consulta atual do Goals e a leitura do thread mostram a meta `active`, sem pausa ou conclusão. O controle de janela do Chrome falhou durante uma inspeção anterior do Drive, encerrando aquela tentativa de leitura; não há evidência de que tenha alterado a meta. A API disponível mostra somente o estado atual, sem histórico de transições; por isso a causa e o autor de uma pausa antiga não podem ser comprovados. Corrigi uma instrução desatualizada sobre XLS/XLSX: os leitores estruturais em fluxo existem nas três raízes, mas não convertem valores em dados financeiros. Testes dos leitores e do worker passaram; o backlog v2 confirmou 127 tarefas (7 concluídas, 20 em andamento, 100 não iniciadas; 11,8% estimado). O protótipo está ativo. BK-039 é a execução em segundo plano (50%); BK-041 é o Bling (80%); BK-040 valida cobertura Bling (0%); BK-042 é Drive (70%). Não houve OAuth nem sincronização real. Evidência: `docs/evidence/PROTOTYPE-RESUME-2026-10-25.md`.

- **Checagem do cofre Bling — 25/10/2026:** o protótipo está ativo; a consulta somente leitura ao worker retornou `NOT_CONFIGURED` e `secret_configured:false`, e o arquivo esperado não existe. A ACL concede controle total ao usuário, SYSTEM e Administradores. Nenhum segredo foi lido. A revisão do formulário, IPC e serviço DPAPI não encontrou erro de código confirmado; o Client Secret ainda não foi salvo nesta instância. Isso mantém BK-041 (Bling, 80%) pendente de configuração/OAuth real; BK-039 (rotinas em segundo plano, 50%) não é a tarefa de login. Próxima ação: salvar o segredo na tela, conectar e autorizar, depois testar a API e a paginação.

## O que ainda falta para homologar o protótipo

1. Autorizar e validar a conexão real do Bling e confirmar como a lista informa que chegou à última página.
2. Provisionar a identidade técnica de leitura com acesso somente às três raízes e executar a primeira sincronização real. CSV pode seguir o contrato já implementado; TSV, JSON, XLS e XLSX são validados de forma estrutural em fluxo no caminho de recebimentos futuros e permanecem pendentes até seus contratos serem aprovados e homologados.
3. Rodar o protótipo com dados de homologação, conferir os resultados e registrar qualquer divergência antes de produção.

Além desses pontos, há outras tarefas do backlog para concluir a operação, segurança, instalação e produção. Ainda não há prazo total confiável: a estimativa depende de validações externas e de tarefas que ainda não começaram.

## Próximo passo

Próximo passo da BK-041: salvar no Majucau o Client Secret do aplicativo Bling, conectar e autorizar a conta, testar e sincronizar para conferir a paginação real. A usuária deve digitar o segredo na própria tela, sem enviá-lo no chat. Depois, iniciar BK-040 para validar cobertura dos dados reais e continuar BK-042 para Drive; BK-039 permanece na frente de execução em segundo plano e está em 50%. Para o Drive, a identidade técnica precisa de acesso somente de leitura às três pastas autorizadas. Também faltam validar reinicialização em VM limpa e configurar PostgreSQL seguro. A CI de instalação já passou; o projeto permanece em 11,8% estimado (88,2% restante).

## Estado da meta e interrupções — 19/10/2026

- A consulta persistida do Codex (`get_goal`) confirma que a meta continua **ativa**, sem orçamento máximo configurado. Não foi chamada nenhuma ação para pausar ou concluir a meta nesta continuação.
- O histórico recente mostra encerramentos normais de turnos do chat, não encerramento da meta. Também registra esperas por CI e interrupções anteriores do Chrome quando o controle não conseguiu confirmar a URL da página. A sessão financeira do Drive foi aberta corretamente; a tentativa seguinte ao Google Cloud Console abriu uma confirmação de identidade e permanece pendente.
- O histórico antigo menciona que uma meta anterior ficou pausada e depois foi recriada, mas não contém o evento nem o agente/ação que provocou a pausa. O estado atual do Goals expõe apenas o estado vigente, não o histórico de transições. Portanto, a causa exata daquela pausa antiga **não pode ser comprovada** pelos registros disponíveis; não será inventada.
- O backlog foi contado novamente: 127 tarefas, 7 concluídas, 20 em andamento e 100 não iniciadas. BK-039 segue em 50%; o projeto permanece estimado em 11,8% concluído e 88,2% restante.
- Em 19/10, confirmei no Chrome a conta `financeiro@majucau.com.br` e as três estruturas de pastas. Os IDs estão no arquivo local ignorado `artifacts/retained/google-drive-folder-ids.json`, registrado no inventário local. A validação encontrou três escopos distintos; nenhum ID, segredo ou arquivo financeiro foi adicionado ao Git.
- Em 19/10, iniciei o protótipo atual contra o PostgreSQL 18.3 isolado do Majucau (`127.0.0.1:55438`): worker e banco responderam OK, e a rotina diária de Bling/Drive ficou armada para 09:30. A autenticação real do Bling (BK-041) continuava `NOT_CONFIGURED`; não houve OAuth nem sincronização real. O horário da verificação era 08:34, antes do primeiro disparo diário. O serviço PostgreSQL da porta 5432 não foi usado. O protótipo foi deixado aberto para a responsável salvar o Client Secret diretamente na tela e autorizar a conexão. BK-039 refere-se ao trabalho em segundo plano e continua em 50%; o projeto segue em 11,8% estimados. Evidência: `docs/evidence/PROTOTYPE-DAILY-WORKER-RUNTIME-2026-10-19.md`.
- Em 19/10 às 08:43, identifiquei duas janelas Majucau: a antiga foi fechada normalmente e o protótipo atual permaneceu aberto. O teste focal da interface passou (1 teste) e confirmou que o Client Secret ainda precisa ser informado; não houve conexão real ao Bling. A captura anterior com campo mascarado não prova que havia segredo salvo. Nenhuma tela aprovada foi alterada.
- Em 19/10 às 08:47, a suíte front-end passou (33 testes/3 arquivos) e `go test ./internal/integrations/bling ./cmd/worker` passou; isso valida a interface e o tratamento local da configuração ausente, não uma conexão real. O protótipo continua ativo, com o segredo do Bling ainda não configurado.
- Em 19/10 às 08:50, passaram `go test ./internal/integrations/googledrive ./cmd/worker`. São testes locais do leitor Drive e worker; a conta real e a identidade técnica ainda não foram usadas.
- Confirmei agora no mesmo Chrome do financeiro que o Drive está conectado como `financeiro@majucau.com.br` e que a pasta de entrada é `Meu Drive/MAJUCAU_INTELLIGENCE_INPUT`, com as três pastas esperadas. Em `01_perdas_operacionais`, `02_nuvem_pago/Recebimentos_futuros` e `03_nuvem_envio/Frete` havia arquivos modificados em 11/09/2026. Consultei somente nomes, pastas e datas; nenhum arquivo foi aberto, baixado, alterado ou importado. A conta humana do Drive está acessível, mas a identidade técnica do worker continua pendente (BK-042). A autenticação do Bling ainda depende do Client Secret e OAuth (BK-041). BK-039 continua em 50% no escopo de execução em segundo plano; projeto em 11,8% estimado (88,2% restante). Nenhuma tela ou regra financeira foi alterada. Evidência: `docs/evidence/GOOGLE-DRIVE-CREDENTIAL-PROVISION-2026-10-19.md`.

## Retomada de CAPEX e validação do Bling — 26/10/2026

- Revisei visualmente o relatório geral de Contas a Pagar (período 01/01/2026 a 30/09/2026): ele lista vencimento, liquidação, situação e valor pago, mas não a categoria por lançamento. O print anterior mostra CAPEX agrupado com subcategorias, sem ligar essas categorias às datas individuais. Portanto, o PDF sozinho não permite calcular com segurança o CAPEX pago no mês.
- Consultei a referência pública atual da API Bling: `GET /caixas` lista data, valor, débito/crédito e situação; o detalhe da movimentação contém a categoria e o cadastro permite percorrer a hierarquia. A referência informa que datas omitidas usam o mês atual; a sincronização existente chama essa rota sem datas. Assim, ela não cobriria o histórico do card acumulado. A tela e os valores financeiros não foram alterados.
- Corrigi o adapter para rejeitar datas de caixa inválidas e períodos invertidos antes de qualquer chamada HTTP. A usuária aprovou 01/01/2026 como início do CAPEX acumulado. A carga diária agora envia `dataInicial=2026-01-01` e `dataFinal` igual à data agendada em Brasília para `GET /caixas`; isso evita que a API use o mês atual como padrão. Testes cobrem a faixa enviada e a conversão do horário agendado. Isso prepara a consulta histórica, mas não prova que toda a paginação terminou nem publica dados financeiros.
- A checagem segura do cofre local ainda mostra apenas os arquivos de escopo/entropia, sem o arquivo DPAPI do Client Secret. Nenhum segredo foi lido. Logo, não houve login, OAuth ou sincronização real; o controle de navegador desta sessão também não permite automatizar a autenticação.
- Ainda faltam resolver a paginação segura de `GET /caixas`, obter o Client Secret no cofre e concluir OAuth, persistir movimentos e suas categorias com idempotência, e conciliar os totais reais antes de preencher os cards. A consulta histórica também precisa ser homologada na conta Bling.
- A BK-067 permanece em 25%; a correção de validação fortalece o adapter, mas não conclui a classificação, persistência, período histórico ou conciliação. O projeto permanece estimado em 11,8% concluído e 88,2% restante. Nenhuma tela aprovada ou regra financeira foi alterada.

### Atualização — documentação de paginação e acesso — 26/10/2026

- A documentação geral oficial do Bling diz que listas GET usam `pagina` e `limite` (100 por padrão). O adapter de `/caixas` envia esse limite, mas só considera página curta/vazia como terminal se a resposta confirmar o limite aplicado ou trouxer metadados suficientes; sem essa confirmação, a carga permanece incompleta.
- A documentação de limites da API informa que filtros com intervalo maior que um ano retornam erro 400. A faixa aprovada de 01/01/2026 até a data de hoje ainda está dentro desse limite; antes da virada do limite, será necessário dividir a leitura histórica em períodos sem lacunas e manter a publicação atômica.
- Tentei ler a aba Chrome já aberta em “Caixas e bancos”. O controle de navegador recusou o acesso ao domínio por uma permissão salva/política, mesmo com “Sempre permitir” aparecendo nas configurações. Não tentei contornar esse bloqueio nem cliquei em autenticação.
- A conferência de nomes de arquivos do cofre mostrou somente `.entropy` e `.scope`, sem `bling_credentials_v1.dpapi`; o segredo não foi lido. Assim, a conexão real continua sem comprovação.
- Próximo passo: restabelecer acesso autorizado do navegador ou validar via resposta/exportação sanitizada; salvar o Client Secret no Majucau sem enviá-lo pelo chat; então concluir OAuth, confirmar que `/caixas` aceita o limite e detectar o fim real da lista; depois persistir e conciliar movimentos antes de liberar os cards.

### Implementação local do limite de página de `/caixas` — 26/10/2026

- A consulta de movimentos envia `limite=100`. A resposta só é tratada como página final quando o Bling confirma o tamanho aplicado ou fornece metadados suficientes; uma página vazia sem esses dados continua ambígua e não pode substituir o retrato anterior.
- Testes locais em `internal/integrations/bling` e `go vet` passaram. Não houve chamada real porque o controle do Chrome recusou acesso à origem e o cofre segue sem o arquivo DPAPI do Client Secret.
- A etapa avançou em confiabilidade local, mas a integração real e a normalização permanecem pendentes; percentuais não mudaram.

### Atualização das telas após carga em segundo plano — 26/10/2026

- Se o worker finalizar uma carga enquanto a pessoa permanece numa tela aberta, o frontend agora relê o snapshot local a cada 60 segundos. Uma chamada em andamento impede sobreposição; fechar a aplicação limpa o timer.
- Isso atualiza somente dados já persistidos no PostgreSQL. Não dispara chamadas ao Bling ou ao Drive, nem altera o desenho ou as regras financeiras. A tela pode levar até um minuto para refletir uma carga concluída.
- `frontend/src/App.test.tsx` passou com 27 testes; `npm run typecheck` e ESLint direcionado passaram. Não houve revisão visual do protótipo ativo. As respostas Bling seguem RAW-only e ainda não preenchem as tabelas operacionais.
- BK-102 permanece em 1% e o percentual geral não muda: ainda faltam integração real, conversão RAW, reconciliação e aceites das demais telas. Evidência: `docs/evidence/EXECUTIVE-DETAIL-DATA-FLOW-2026-10-25.md`.

### Integração diária de Contas a Pagar — resultado da CI — 26/10/2026

- A API do Bling agora transforma as contas a pagar da carga diária completa em registros tipados com valores decimais exatos, datas, situação, fornecedor, categoria e vínculos RAW. A Visão Executiva e T4 leem o mesmo snapshot completo; a publicação é transacional e preserva o snapshot anterior em falha.
- A CI #40273517345 passou nos quatro jobs, incluindo migrations e permissões em PostgreSQL descartável, teste de integração da carga e preservação do snapshot, suíte Windows, frontend e builds do aplicativo, worker e instalador. O teste local PostgreSQL foi pulado por falta de uma URL de banco dedicada; não alterei o banco ativo do protótipo.
- A CI utiliza respostas de teste. Isso comprova o código e o banco, não a autenticação nem os dados reais da conta Bling; portanto, a sincronização real e a homologação continuam pendentes. BK-041 fica em 80% (20% restante) e a estimativa do projeto permanece em 11,8% concluído (88,2% restante).
- Nenhuma tela aprovada ou regra financeira mudou. A regra aprovada do CAPEX acumulado continua começando em 01/01/2026 e o CAPEX permanece fora do lucro da DRE.
- Evidência: `docs/evidence/BLING-PAYABLE-API-NORMALIZATION-2026-10-26.md`; [CI #40273517345](https://github.com/guilhermejacyzin/majucau/actions/runs/40273517345).

### Cards de vencimento em 90 dias na T01 — 02/11/2026

A responsável confirmou que os cards existentes **A RECEBER** e **A PAGAR** devem mostrar os títulos com vencimento nos próximos 90 dias. A janela começa hoje e termina antes da data de hoje + 90 dias. O card existente **MENOR SALDO 30 / 60 DIAS** permanece como está; não foram criadas faixas nem cards novos. A pagar continua como saída negativa.

O snapshot e a ligação da T01 agora usam métricas específicas de vencimento em 90 dias, em vez dos totais gerais. O SQL calcula soma e quantidade. A validação confirma a métrica de Contas a Pagar. Contas a Receber continua sem número confirmado enquanto os registros recebidos da API estiverem apenas em RAW e não forem normalizados na fonte consultada pelo painel.

`go test ./internal/dashboard` e o build TypeScript/Vite isolado passaram. O valor visto na captura da prévia antiga `127.0.0.1:4179` não deve ser interpretado como total de 90 dias. A prévia é estática; o app conectado está em `http://localhost:34115/`. A atualização do app conectado depende de reiniciar o worker com o código novo e depois completar a normalização de Contas a Receber.

O backlog permanece em **12,1% concluído / 87,9% restante**. Esse ajuste não conclui homologação real nem o projeto.

### Conferência do protótipo conectado após reinício — 02/11/2026

O worker foi recompilado e o app Wails foi reaberto com o contrato de 90 dias. A leitura sanitizada do snapshot ativo confirmou **418 contas a pagar** na janela, estado **Parcial**. Não registrei o valor financeiro em arquivo. Contas a Receber continua **Indisponível**, com zero linhas normalizadas para consulta; não mostrei zero como se fosse saldo confirmado. A prévia 4179 foi recompilada, mas continua estática e não representa os dados desse worker.

Próximo passo: concluir o normalizador de Contas a Receber e reconciliar suas linhas com o Bling; depois fazer a conferência visual no app Wails. O projeto permanece em 12,1% concluído / 87,9% restante.

### Preparação da normalização de Contas a Receber e deduplicação — 02/11/2026

Implementei localmente o caminho diário para converter Contas a Receber do Bling de RAW em fatos tipados com contato e linhagem, incluindo página de detalhe para validar saldo aberto. O worker faz as chamadas externas fora da transação de publicação; o lote final e o snapshot são publicados juntos. A migration 000018 acrescenta o snapshot de recebíveis e um escritor de contato controlado; atualizei os grants e a checagem de privilégios. A consulta do painel filtra o último snapshot válido e aplica a regra aprovada de duplicidade entre Bling e Nuvem Pago: nome normalizado + valor bruto exato, ignorando a data; repetições dentro de uma fonte são preservadas. Se não houver importação diária concluída da Nuvem, o resultado combinado aparece como Parcial.

Gisele informou que atualizou o arquivo de recebimentos futuros na pasta do Drive. O worker tentou recuperar a execução diária das 09:30 em 02/11, mas falhou antes de ler qualquer arquivo (`GOOGLE_DRIVE_FOLDERS_NOT_CONFIGURED`, 0 pastas/arquivos lidos). Os IDs estão em um manifesto local, mas o worker só os aceita no mesmo pacote protegido por DPAPI que contém a chave da conta técnica Google; essa credencial ainda não foi provisionada. O arquivo atualizado não foi importado. Próximo passo: provisionar a conta técnica com acesso somente de leitura às três pastas aprovadas, executar novamente a sincronização, validar os valores reais em T03 e conferir a consolidação idêntica em T01. Não alterei o desenho aprovado nem regras financeiras. O progresso geral permanece em **12,1% concluído / 87,9% restante** até a validação real. Consulte [evidência e próximos passos](./evidence/BLING-RECEIVABLE-NORMALIZATION-2026-11-02.md).

### Correção do pulo de Contas a Receber — 02/11/2026

Uma consulta somente de leitura ao banco isolado confirmou 15 cargas Bling de Contas a Receber em `RAW_ONLY`, nenhum fato normalizado e a tabela de snapshot da migration 000018 ainda ausente. O critério de carga diária exigia estágio `NORMALIZED` para Contas a Pagar e Caixa, mas não para Contas a Receber; por isso o worker tratava a carga incompleta como concluída e a pulava. Corrigi esse requisito para as três fontes, acrescentei regressão PostgreSQL e registrei o checksum da migration 000018. Os testes Go dos módulos Bling/dashboard/worker e `scripts/verify-migrations.ps1` passaram. A integração PostgreSQL local continua sem execução; a tentativa de criar base descartável foi bloqueada pela revisão automática e nenhum banco foi alterado. A CI deve confirmar a regressão após o push. Ainda falta aplicar a migration ao protótipo e recuperar a carga; o recebível Bling ficará parcial até a importação Nuvem, que depende da credencial técnica segura do Drive. Progresso geral permanece em **12,1% / 87,9% restante**. Ver [evidência detalhada](./evidence/BLING-RECEIVABLE-NORMALIZATION-2026-11-02.md).
### Retomada sequencial da pasta 02 — 02/11/2026

Antes de avançar para a pasta 03, foi concluída a validação da importação de recebimentos futuros da pasta 02. A cópia local do CSV foi validada e importada no banco isolado do protótipo; T03 e T01 agora refletem o mesmo resultado **Parcial**. A migration 000018 e os privilégios foram aplicados/verificados no banco local. A igualdade do arquivo do Drive e da cópia local ainda não foi demonstrada por hash, pois o Drive bloqueou o download nesta sessão; a rotina automática diária do Drive também segue pendente de credencial técnica. Não alterei o desenho aprovado nem regra financeira e não iniciei a pasta 03.

O progresso geral do backlog permanece **12,1% concluído / 87,9% restante** até que os pesos e critérios oficiais das tarefas sejam reavaliados. Evidência atualizada: [status de 02/11](./STATUS-ATUAL-2026-11-02.md) e [normalização de recebíveis](./evidence/BLING-RECEIVABLE-NORMALIZATION-2026-11-02.md).

### Atualização T02 — fontes identificadas para a projeção — 03/11/2026

Conferi o OpenAPI oficial atual do Bling e completei a captura dos vínculos de
origem de cada título: forma de pagamento, conta financeira (`portador`) e, em
receber, conta contábil. Eles agora são guardados em colunas próprias com uma
migration nova. Isso permite relacionar os títulos às configurações de taxa,
prazo e destino que o relatório Fluxo de Caixa considera. Nenhum valor foi
calculado com esses campos, e a T02 ainda não mostra a série. Os testes focais,
`go vet`, limites de arquitetura e checksums passaram localmente; a CI do commit
anterior está vermelha somente no smoke de serviço Windows, que precisa ser
reexecutado. O percentual não muda: BK-062 5% / 95% restante e projeto 12,1% /
87,9% restante. Consulte [evidência técnica T02](./evidence/T02-PAYMENT-METHOD-SOURCE-2026-11-03.md).
### Atualização T02 — 03/11/2026

A T02 é a tela do relatório **Fluxo de Caixa**. A captura enviada é a referência
para reproduzir e conferir o resultado; o saldo bancário oficial permanece em
**Caixas e Bancos**. Correção da nota anterior: as métricas simples de
vencimento a pagar/receber em 30 dias **não são consumidas pelos cards da T02**,
porque não substituem o resultado consolidado do relatório Fluxo de Caixa. O
desenho dos cards não mudou. Isso não conclui a T02: faltam a série completa,
semana crítica, projeções de saldo e comparação integral com o relatório. O
backlog geral permanece 12,1% concluído / 87,9% restante até nova avaliação dos
critérios oficiais. Ver
[evidência T02](./evidence/T02-30-DAY-SOURCE-CARDS-2026-11-03.md).

Na conferência da ajuda oficial em 03/11, confirmei por que os totais de T03 e
T04 não podem ser ligados diretamente à T02: o relatório considera taxa,
prazo, dias úteis e destino da forma de pagamento, além do filtro de contas e
do float selecionado. O próximo passo é implementar essa composição usando os
contratos reais da API e provar que ela bate com o relatório de referência;
somente então alimentar a série da T02 e o consolidado da T01. O Bling não
documenta uma rota pública específica para ler o relatório. Não alterei telas
nem regra financeira. Detalhes e fontes estão em
[evidência do Fluxo de Caixa](./evidence/BLING-CASH-FLOW-REPORT-READING-2026-11-02.md).

Em seguida, foi adicionada uma leitura diária RAW das configurações detalhadas
das formas de pagamento (destino, taxa e prazo), independente das leituras de
Contas a Pagar, Contas a Receber e Caixas e Bancos. Essa preparação não calcula
projeções nem altera regra ou tela; serve para montar e conferir a composição
com o relatório Bling. Os testes Go passaram; CI PostgreSQL e conferência real
continuam pendentes. Ver [evidência da fonte](./evidence/T02-PAYMENT-METHOD-SOURCE-2026-11-03.md).

### Ajuste dos cards da T02 — 07/11/2026

Removi a ação “Ver detalhes” somente dos cards “Saldo atual”, “Entradas” e
“Saídas” da T02, conforme solicitação. Os cards Entradas e Saídas continuam
mostrando os totais de 30 e 60 dias; “Menor saldo 30 / 60 dias” permanece. O
relatório que deve fornecer a base desse indicador é Financeiro → Fluxo de
Caixa, no Bling. Como o relatório agrupa os resultados por semana, o card deve
selecionar o menor valor de saldo acumulado entre os períodos dentro de cada
janela, respeitando o saldo inicial, receitas, despesas, ajustes e as mesmas
opções/conta do relatório. Como a abertura e os fechamentos ainda não foram
conciliados por fonte oficial, o card continua “—”, sem estimativa. O saldo
bancário atual segue como dado separado de Caixas e Bancos.

O teste de interface passou (20 testes) e `npm run build` passou. A captura da
janela nativa falhou nesta execução, então ainda falta a conferência visual da
T02 pela responsável. BK-062 permanece em 30% (70% restante); o backlog geral
permanece em 12,3% concluído / 87,7% restante. Evidência:
[cards T02 30/60 dias](./evidence/T02-30-60-DAY-CARDS-2026-11-07.md).

### Correção da conferência visual T02 — 07/11/2026

Depois do registro acima, Gisele enviou uma captura da tela T02 aberta no
protótipo. A captura confirma a retirada de “Ver detalhes” dos cards Saldo
atual, Entradas e Saídas; os valores de Entradas e Saídas aparecem em 30 e 60
dias; o card Menor saldo permanece sem valor confirmado. Essa evidência
substitui a pendência de conferência visual registrada anteriormente. Ainda
aguardo a aprovação explícita da responsável para avançar para a próxima tarefa.

### T02 — saldo conciliado alimenta o gráfico semanal — 08/11/2026

Gisele confirmou que o card **Saldo atual** deve refletir o último saldo
conciliado do Itaú e que esse mesmo ponto deve compor o saldo acumulado do
gráfico. O checkpoint aprovado permanece somente no banco local, fora do
código e do Git. A projeção usa abertura + entradas + saídas negativas =
fechamento; o fechamento de cada semana abre a seguinte. O mesmo saldo
conciliado do card é a abertura da primeira semana; movimentos anteriores ao
período não são somados só no gráfico. Essa ponte foi removida após ser
identificada como causa da divergência. A migration 000023 está aplicada ao
banco isolado; a nova migration 000024 ainda não foi aplicada. Falta reconstruir o worker, sincronizar, comparar com Caixa e Bancos no
mesmo período/filtros. O gráfico já foi conferido e aprovado; a homologação numérica permanece pendente. BK-062 continua em 30% (70%
restante) e o backlog geral em 12,3% (87,7% restante). Evidência:
[`T02-LAST-ITAU-BALANCE-API-2026-11-08.md`](./evidence/T02-LAST-ITAU-BALANCE-API-2026-11-08.md).

### Correção da regra e auditoria do saldo diário — 21/11/2026

Gisele esclareceu que o card não deve somar movimentos para obter o saldo:
deve consultar o saldo do dia conciliado mais recente já registrado. A leitura
do card foi alterada para selecionar somente o checkpoint mais recente até a
data escolhida; a soma de movimentos foi removida e o teste de integração
confirma que novos movimentos não alteram o valor do card. A projeção semanal
continua usando sua fórmula aprovada de saldo inicial + receitas líquidas −
despesas.

A base local consultada ainda contém apenas o checkpoint de 06/11/2026. O saldo
inicial mostrado na captura recente não corresponde a esse registro e sua
origem não foi identificada; portanto, não é um saldo conciliado confirmado.
Na especificação OpenAPI oficial, `GET /caixas` lista lançamentos sem saldo
diário; o campo `saldo` de `GET /caixas/{idCaixa}` é apenas o indicador de ajuste
`S`/`N`. A rotina ainda não extrai o saldo final do relatório Caixa e Bancos.
Próximo passo: implementar a captura/importação do saldo diário do relatório,
armazenar cada data/conta com sua origem e fazer a T02 consultar o último
registro. Não declarar atualização automática nem homologação até comparar com
o Bling. Evidência: [T02 — consulta do último saldo diário](./evidence/T02-DAILY-BALANCE-LOOKUP-2026-11-21.md).

Gisele esclareceu que queria a cópia escrita da tabela semanal do relatório,
sem linhas extras de variação. A tabela foi reduzida às linhas de saldo inicial,
receitas, despesas e saldo acumulado, preservando a regra aprovada sem ajuste.
Os períodos das duas capturas diferiam (07/11–30/11 no relatório e
08/11–06/01 no protótipo); portanto, os totais exibidos não devem ser
comparados como se fossem a mesma consulta. A composição via API continua
Parcial até a comparação com iguais datas e filtros.

### Esclarecimento da origem do saldo e correção responsiva — 08/11/2026

Gisele apontou texto e números comprimidos quando o menu lateral ocupa parte
da janela. A adaptação foi alterada para responder à largura disponível na
página, não somente à largura total da janela; valores e títulos podem quebrar
linha, e a tabela conserva rolagem horizontal. A tela, os textos aprovados e as
regras financeiras não mudam. Os builds direcionados do frontend, worker e Wails
passaram. A versão Wails atual foi reconstruída e reaberta na T01; Gisele depois conferiu e aprovou o gráfico da T02. A sincronização e a validação do saldo permanecem pendentes.

Correção importante para auditoria: o saldo-base exibido no protótipo veio do
print enviado/aprovado por Gisele e foi guardado no banco PostgreSQL local
isolado. Ele não foi extraído automaticamente do extrato do Bling. Embora a
documentação oficial registre o filtro `situacaoConciliacao`, o código local
agora inclui a consulta paginada desse filtro e o retrato dos IDs conciliados.
A migration 000024 ainda não foi aplicada à base do protótipo e nenhuma carga
real com a nova consulta foi validada; por isso, não se afirma que o card já se
atualizou com o último saldo conciliado. O próximo passo é aplicar a migration,
executar a carga diária, comparar com Caixa e Bancos e conferir a T02. BK-062
segue em 30% e o projeto em 12,3%. Depois da aprovação da T02, a tarefa seguinte
é T03 — Contas a Receber. Evidência:
[`RESPONSIVE-LAYOUT-AND-BALANCE-SOURCE-2026-11-08.md`](./evidence/RESPONSIVE-LAYOUT-AND-BALANCE-SOURCE-2026-11-08.md).

### Auditoria da receita semanal da T02 — 08/11/2026

A revisão corrigiu o registro anterior: a série da T02 não deve usar o fallback
bruto nem cruzar seus títulos com o arquivo externo da Nuvem Pago. Gisele
determinou que as entradas sigam diretamente a lista de Contas a Receber do
Bling, que já inclui recebimentos pela forma Nuvem Pago. Foram encontradas duas
causas no código: a deduplicação externa podia retirar títulos da lista Bling; e
o cálculo da série usava o saldo em aberto sem descontar a taxa oficial da forma
de pagamento.

A T02 agora parte do snapshot Bling de Contas a Receber, sem somar/parear o
arquivo externo, calcula o líquido a partir das taxas oficiais sincronizadas na
mesma execução e mantém Contas a Pagar como origem das saídas. O card de saldo e
o ponto de abertura do gráfico continuam separados, baseados no último saldo
conciliado do Itaú. `go test ./... -count=1`, `go build ./cmd/...` e
`git diff --check` passaram. Os testes PostgreSQL reais foram ignorados porque
`MAJUCAU_TEST_DATABASE_URL` não está configurada.

A alteração de código está pronta para conferência. O protótipo foi reaberto
pelo roteiro oficial com o worker recompilado às 23:02 de 08/11, mas não houve
nova sincronização, e a captura visual automática falhou. A comparação real da
semana 22/11–28/11 (146 títulos, R$ 43.790,66 líquido na captura) não foi
concluída; não declarar a T02 homologada até bater a mesma janela e filtros no
protótipo. Ver [`STATUS-ATUAL-2026-11-08.md`](STATUS-ATUAL-2026-11-08.md) e
[`evidência T02`](evidence/T02-RECEIVABLE-PAYABLE-SOURCES-2026-11-08.md).

### T03 — revisão dos detalhes e origem conciliada — 15/11/2026

Na T03, a tabela de recebíveis permanece recolhida na página principal e abre
por “Ver detalhes”; os detalhes dos demais cards continuam disponíveis. Os
cards PIX, Boletos e Cartão recebem valores líquidos agregados no backend sobre
todos os títulos elegíveis, com a mesma deduplicação do total. O gráfico mostra
a composição por forma identificada e o valor não identificado; não usa a lista
limitada de detalhes para calcular totais. Os cards Ambíguos e Chargebacks não
são exibidos; PIX, Boletos e Cartão permanecem com seus próprios detalhes.

O registro histórico abaixo descreve o comportamento observado antes da revisão
de regra de 21/11: “TOTAL RECEBIDO” somava entradas conciliadas de Caixa e Bancos.
Essa fonte foi revogada pela responsável e não vale para a regra atual. Hoje o
card deve somar Contas a Receber liquidadas no período De/Até pelo líquido
“Recebido”, e o detalhe deve listar as mesmas baixas. A tela lê a tabela
`receipts`, mas a sincronização API ainda não a preenche; o valor permanece
ausente. A última leitura documentada falhou com
`BLING_API_SCOPE_INSUFFICIENT`. Portanto, nem a última sincronização nem os
valores recebidos estão homologados. Em 22/11, Gisele autorizou usar o campo
exato `Recebido` do relatório do Bling para o card. A conferência de
01/11/2026–18/11/2026 mostrou no relatório impresso 974 linhas e
R$ 267.001,76 recebidos; a lista filtrada mostrou 972 títulos e o mesmo valor,
com taxas de R$ 4.603,69. A diferença de duas linhas precisa ser explicada. O
valor ainda não foi importado no banco local, então o card continua sem base
confirmada; não inserir total agregado ou registros inventados para preencher
a tela. Ver a auditoria e os próximos passos em
[`evidence/T03-RECEIVABLE-DETAILS-2026-11-15.md`](evidence/T03-RECEIVABLE-DETAILS-2026-11-15.md).
Evidência:
[`T03 — detalhes de Contas a Receber`](evidence/T03-RECEIVABLE-DETAILS-2026-11-15.md).
O estado do recebimento e a contagem/período confirmados estão em
[`evidence/T03-RECEIVED-API-AND-RANGE-2026-11-22.md`](evidence/T03-RECEIVED-API-AND-RANGE-2026-11-22.md).

### DRE T06 — regra tributária e memória das fontes — 21/11/2026

Gisele confirmou a regra operacional para tributos: usar uma estimativa calculada
enquanto ainda não houver pagamento real da competência; assim que houver, o
real substitui a estimativa, sem somar os dois. O método temporário foi descrito
conforme o código de referência: taxa derivada de DAS pago pareado com receita
NF, estimativa proporcional para semanas fechadas/abertas conforme real ou
projeção disponível, parcelamentos fora da taxa-base e fallback de 8,5% somente
como último recurso visível. Essa regra está no G0 e na seção 6.2 do manual.

A consulta da memória DRE foi ampliada para retornar as contribuições de origem
registradas em `dre_line_sources` e seus documentos/valores. O detalhe pode
mostrar inclusão, exclusão, competência, categoria e contribuição por fonte. O
frontend continua aceitando execução anterior sem a lista de fontes; nesse caso
explica que a memória está incompleta. Nenhum cálculo fiscal, importador,
classificador ou writer de fontes foi conectado por esta revisão; não há número
real novo nem homologação. Migrations 000025–000027 ainda não estão aplicadas
na base local. BK-066 segue 5% e BK-067 segue 25%; não foi contado trabalho de
documentação como integração financeira. Próximos passos, comandos, limites e
critérios de aceite estão em
[`handoff detalhado DRE`](evidence/DRE-IMPLEMENTATION-AND-HANDOFF-2026-11-21.md).

`./scripts/verify.ps1` passou em 21/11: Go, vet, lint de migration, SQLC,
segredos, instalador, ESLint, TypeScript, 92 testes frontend, build e npm audit.
`govulncheck` não apontou chamadas alcançáveis; há um alerta em dependência sem
chamada alcançável. Não havia `MAJUCAU_TEST_DATABASE_URL`, então não houve teste
com PostgreSQL nem validação em execução dos novos grants/consulta de origem.
O verificador de backlog confirmou 126 tarefas, 7 concluídas, 23 em andamento e
96 não iniciadas: 12,3% global concluído e 87,7% restante. BK-066 permanece em
5% (95% restante) e BK-067 em 25% (75% restante), sem avanço de percentual por
documentação ou apresentação da memória.

### Revisão DRE — fidelidade da regra e consistência entre acessos — 21/11/2026

Gisele reforçou que a DRE deve reproduzir as mesmas regras da referência e que os
valores precisam ser iguais em todos os acessos. Consultei o repositório privado
conectado `FinanceiroMajucau/Majucau`, commit
`421651ff3ef8ff17b9ce02b7fbb02ff6072a5de3`, incluindo `08_6_tributario.py` e
`09_dashboard/metrics/dre.py`. A regra literal do DAS e os pontos de integração
estão em [`DRE-RULE-FIDELITY-AND-SHARED-SNAPSHOT-2026-11-21.md`](evidence/DRE-RULE-FIDELITY-AND-SHARED-SNAPSHOT-2026-11-21.md)
e no manual, seção 6.2.

O núcleo do DAS já foi implementado com decimal exato: pagamento em Caixa e
Bancos usa competência pelo mês da data de lançamento menos um; taxa histórica
exclui parcelamento; total pago inclui parcelas, substitui estimativa e é rateado
por receita semanal ou igualmente se não houver base; sem guia, a última taxa
válida ou fallback de 8,5% é aplicada à base semanal real/projetada conforme o
corte. A memória `ACTUAL/ESTIMATED/UNAVAILABLE` agora pertence ao mesmo snapshot
da linha tributária, com a migration 000028. Testes focados de `financial` e
`drememory` passaram.

Ainda não há extração/adaptador DRE que alimente todas as linhas com dados reais,
nem snapshot real, comparação com setembro ou tela T06 homologada. A migration
000028 ainda precisa ser aplicada e verificada em PostgreSQL. Portanto, a regra
foi portada para o núcleo, mas os valores na tela ainda não foram corrigidos nem
validados contra a referência. Para uma pessoa usar localmente, PostgreSQL fica
no PC da Gisele; Drive guarda arquivos/backup, não a pasta ativa do banco. Para
vários dispositivos, continua valendo o serviço e banco privados centrais do
ADR-002. Os percentuais BK-066/BK-067 não mudaram, pois o pipeline e a conciliação
continuam pendentes.

Na retomada de 21/11, revisei a fotografia local das fontes. Contas a Pagar ainda
tem uma carga concluída parcial e outra tentativa sem registros lidos; não há
recebimentos efetivos importados; as duas exportações de recebidos de setembro
diferem em duas linhas; ainda faltam NF de entrada, âncora de estoque de
2026-01-09 (9 de janeiro de 2026) e PGDAS 09/2026 na seleção examinada. A T06 segue sem execução
persistida para setembro. Não iniciei uma execução incompleta nem converti
lacunas em zero. A auditoria de prontidão e as ações verificáveis estão em
[`DRE-SOURCE-READINESS-2026-11-21.md`](evidence/DRE-SOURCE-READINESS-2026-11-21.md).

### Recorte de atraso confirmado e waterfall DRE iniciado — 22/11/2026

A responsável confirmou que “Em atraso” na T03 e na T04 deve obedecer ao
intervalo **De e Até** do painel. Corrigi os dois cards e detalhes para usar o
mesmo conjunto: título aberto, vencimento dentro do intervalo e vencimento
anterior a hoje. Vencimentos antes de De e depois de Até não entram. Os testes
de interface de T03 e T04 passaram, incluindo um caso com data atual fixa. A
regra e a evidência ficaram documentadas em seus arquivos de tela.

Comecei o waterfall do manual DRE §6.4 como cálculo puro independente do motor
contábil genérico. O cálculo percorre deduções, receita líquida, custos, margem
de contribuição, fixos, EBITDA gerencial, resultado líquido e CAPEX; propaga
ausência em vez de mostrar zero. Os testes de `internal/financial` e
`internal/drememory` passaram. Ainda não conectei esse motor às fontes nem ao
snapshot da T06; nenhum resultado sintético é apresentado como real.

Corrijo também uma referência ambígua que eu mesmo escrevi: setembro/2026 é a
competência de comparação escolhida pela responsável, mas a âncora de estoque
descrita no manual é **2026-01-09, 9 de janeiro de 2026**. Eu havia escrito
01/09 em uma atualização, dando a entender 1º de setembro; essa data estava
errada. As evidências da DRE foram corrigidas para ISO e por extenso. A busca
read-only desta etapa não encontrou a âncora no Drive conectado.

Evidências:
[`DRE-WATERFALL-CALCULATOR-2026-11-22.md`](evidence/DRE-WATERFALL-CALCULATOR-2026-11-22.md),
[`T03-RECEIVABLE-DETAILS-2026-11-15.md`](evidence/T03-RECEIVABLE-DETAILS-2026-11-15.md),
[`T04-PAYABLES-DATE-RANGE-DETAILS-2026-11-15.md`](evidence/T04-PAYABLES-DATE-RANGE-DETAILS-2026-11-15.md).

### Nova consulta de prontidão da DRE — 22/11/2026

Consultei em modo somente leitura o PostgreSQL local em uso pelo protótipo.
Confirmei uma carga `SUCCESS` de 15.650 recebíveis, dos quais 14.778 não têm
competência nem ID de categoria; a carga mais recente concluída de Contas a
Pagar segue `PARTIAL` (10.363 linhas; 76 sem categoria), e há uma tentativa
posterior parada em `RUNNING` com zero registros lidos. `receipts` permanece
vazia e `statement_snapshots` não contém execução DRE. A conexão Bling está
`CONNECTED`, mas isso sozinho não resolve os campos ausentes nem comprova a
cobertura dos relatórios. Registrei esses números e os limites em
[`DRE-SOURCE-READINESS-2026-11-22.md`](evidence/DRE-SOURCE-READINESS-2026-11-22.md).

Este registro de 21/11 foi supersedido pela decisão de 22/11 documentada
abaixo: atraso considera o intervalo De/Até. A âncora do CMV mencionada aqui é
2026-01-09 (9 de janeiro de 2026), conforme o manual; não é 1º de setembro.
O relatório local não prova essa âncora nem explica as 26 diferenças
quantitativas. A implementação DRE continua não homologada; não gravei cálculo
ou valor financeiro incompleto.

### Fonte oficial da DRE mensal e classificação do DAS — 21/11/2026

Na conferência do Drive, localizei `PADRAO_OFICIAL_DRE_MENSAL.md` e a matriz
`Majucau_DRE_Setembro_2026_revisada.html`, indicada pelo próprio padrão como
referência. A regra da DRE mensal e os valores publicados nessa matriz têm
precedência sobre painéis alternativos consultados para estudo de cálculo. O
caso de setembro foi registrado como regressão aritmética: receita bruta
R$ 432.799,67; deduções R$ 43.281,90; receita líquida R$ 389.517,77; CMV
R$ 101.591,89; lucro bruto R$ 287.925,88; despesas comerciais R$ 71.179,75;
despesas operacionais R$ 60.064,73; EBITDA gerencial R$ 156.681,40; resultado
financeiro líquido −R$ 953,59; resultado líquido gerencial R$ 155.727,81.

A conferência revelou uma classificação incorreta no primeiro encaixe do
resolvedor: DAS estava sendo conectado à linha `INCOME_TAXES`, embora o padrão
mensal o coloque em deduções da receita. Corrigi `CalculateDRE` para somar o DAS
uma única vez a `REVENUE_DEDUCTIONS`, preservando outros componentes da linha e
mantendo `INCOME_TAXES` independente. A memória do snapshot agora acompanha a
linha de deduções. Teste focado de regressão de setembro e teste de substituição
estimado/pago cobrem essa separação. Isso corrige o contrato aritmético, mas não
importa os relatórios reais nem prova conciliação financeira. O resolvedor de
estimativa permanece auxiliar e não pode reescrever a matriz realizada de
setembro. Evidência: [`DRE-RULE-FIDELITY-AND-SHARED-SNAPSHOT-2026-11-21.md`](evidence/DRE-RULE-FIDELITY-AND-SHARED-SNAPSHOT-2026-11-21.md).

### Auditoria da exportação do painel DRE — 21/11/2026

Conferi o PDF local baixado do painel em 15/11/2026 contra a matriz oficial
aprovada. O PDF mostra receita bruta de R$ 423.506,18, receita líquida de
R$ 376.190,11, EBITDA de R$ 117.027,63 e resultado líquido de R$ 114.345,79
na tabela; a matriz usa, respectivamente, R$ 432.799,67, R$ 389.517,77,
R$ 156.681,40 e R$ 155.727,81. O próprio cartão do PDF “Lucro Líquido
Preparado” mostra R$ 65.688,55, diferente da tabela. Não tive acesso ao banco
privado do painel, então o PDF serve somente como evidência de que a exportação
e a matriz são versões/resultados diferentes; não usei seus números para
substituir a base aprovada. Detalhei os valores, diferenças, hash e limites em
[`DRE-DASHBOARD-EXPORT-DISCREPANCY-2026-11-21.md`](evidence/DRE-DASHBOARD-EXPORT-DISCREPANCY-2026-11-21.md).

Essa auditoria não fecha a T06 nem aumenta o percentual do motor: ainda falta
reconciliar os registros originais, por lançamento, com a matriz de setembro e
validar um snapshot real. Não alterei arquivos financeiros de entrada. A
exportação examinada tem SHA-256
`E1BCA886BCF1794CD79A213D38235C9F91BCA915149D6AC323926111BAECBB61`.

### Mapa versionado das categorias da DRE — 21/11/2026

Transformei em configuração executável as 76 regras da seção 10 do manual
aprovado: categoria Bling → linha da DRE, origens permitidas e marcação de
categorias pai como subtotais. O carregador valida o mapa e impede que ID
desconhecido, não canônico ou sentinela entre silenciosamente. Os IDs −1 e −2
continuam reservados aos motores próprios de CMV e custo de envios. `go test
./internal/financial` passou; o teste compara ID, nome, linha, fontes e subtotal
de cada uma das 76 categorias ao manual aprovado. Este passo não usa o mapa para montar valores
reais: o catálogo Bling ainda precisa ser comparado, os detalhes de Receber e a
categoria/direção dos movimentos de Caixa ainda precisam chegar ao importador,
e as contribuições/snapshot DRE seguem sem ligação. O gate, a homologação e os
percentuais BK-066/BK-067 permanecem iguais. Detalhes em
[`DRE-IMPLEMENTATION-AND-HANDOFF-2026-11-21.md`](evidence/DRE-IMPLEMENTATION-AND-HANDOFF-2026-11-21.md).

### Retomada da auditoria de atraso e da DRE — 21/11/2026

Na T03 e na T04, confirmei que os cards “Em atraso” filtram apenas
`vencimento < De` e ignoram `Até`. Isso explica a exibição de títulos muito
antigos; a regra correta para o intervalo selecionado ainda precisa da decisão
da responsável, então nenhum valor foi alterado por suposição. A pergunta está
pendente e as evidências estão em `T03-RECEIVABLE-DETAILS-2026-11-15.md` e
`T04-PAYABLES-DATE-RANGE-DETAILS-2026-11-15.md`.

Na auditoria da DRE de setembro, o snapshot local contém 7 recebíveis com
competência 09/2026 frente a 1.474 títulos no relatório local de recebidos;
`receipts` segue sem registros. A cópia tem 271 títulos a pagar da competência,
5 sem categoria, e a última carga concluída de Pagar está parcial. O CSV de
estoque tem 120 linhas, 26 divergências na equação simples de quantidade e uma
linha sem descrição; não há custo histórico demonstrado para a âncora de
2026-01-09 (9 de janeiro de 2026). Esses dados não suportam uma DRE fechada. A busca no Drive não
localizou o arquivo da âncora/custo nem o detalhe que explica as divergências;
a usuária foi consultada enquanto a análise independente continua. Não gerei
snapshot incompleto, não usei zeros para esconder lacunas e não forcei os totais
da matriz oficial de setembro. Evidência atualizada em
[`DRE-SOURCE-READINESS-2026-11-21.md`](evidence/DRE-SOURCE-READINESS-2026-11-21.md).
### Atualização da correção T03/T04 e auditoria da DRE — 22/11/2026

A regra de atraso foi confirmada pela responsável: o card e o detalhe de T03 e T04 usam somente títulos em aberto/parcialmente pagos cujo vencimento esteja dentro do intervalo De–Até selecionado e anterior à data atual. Os cards e seus detalhes usam o mesmo conjunto filtrado; vencimentos anteriores ao início do intervalo deixam de aparecer. Os testes de interface direcionados passaram: 49 testes em `App.test.tsx` e `T03ReceivablesDetails.test.tsx`. `npm run lint` e `npm run build` também passaram.

Sobre o valor: a responsável confirmou que não há títulos pagos parcialmente. Portanto, nenhum cálculo de saldo restante parcial deve ser aplicado aos dados atuais. Essa confirmação não transforma recebimentos liquidados em zero: o card **TOTAL RECEBIDO** depende do relatório de liquidações, separado dos títulos em aberto.

Para a DRE, a autoridade de comparação já está registrada no manual: matriz oficial de setembro/2026 indicada por `PADRAO_OFICIAL_DRE_MENSAL.md`. A exportação detalhada que diverge não é uma alternativa equivalente. A auditoria local encontrou que a integração não coleta categoria/competência dos títulos pagos, não há valor líquido normalizado e o relatório de recebimentos efetivos não foi importado. A responsável confirmou que não há títulos pagos parcialmente. A sincronização foi corrigida para obter o detalhe dos títulos quitados, necessário para categoria e competência, sem exigir campo de saldo em aberto. A validação focada passou; os registros normalizados somente serão enriquecidos após a próxima sincronização completa. A prova detalhada e os limites do pacote local estão em `docs/evidence/DRE-SOURCE-READINESS-2026-11-22.md`. O motor aritmético permanece isolado e ainda não foi ligado a fontes reais nem homologado na T06.

Gisele reforçou a ordem: concluir a T06 antes de voltar ao card “TOTAL RECEBIDO” da T03. O card zerado não significa recebimento igual a zero; o banco ainda não recebeu o relatório de liquidações. Ela confirmou que não há títulos pagos parcialmente; nenhum cálculo de saldo restante parcial se aplica aos dados atuais. A DRE não pode ser declarada concluída sem a carga/classificação das fontes e sem a âncora de estoque/custo de 09/01/2026 exigida para o CMV. O seletor mensal já existe, mas não há snapshot real. Próximo passo independente: continuar a integração auditável; para fechar o CMV, localizar ou receber a âncora. Depois da conciliação e aprovação da T06, concluir o recebimento da T03 com valor e detalhe vindos da mesma carga do relatório. Evidência: [`DRE-SOURCE-READINESS-2026-11-22.md`](evidence/DRE-SOURCE-READINESS-2026-11-22.md).

### Reauditoria da âncora do CMV e atualização da T06 — 23/11/2026

Ao revisar novamente o manual, confirmei que a data da regra não está em aberto: ele define `2026-01-09` (9 de janeiro) como âncora. A string `07_06_2026` consta no nome do arquivo citado, e o HTML auxiliar da DRE rastreável mostra uma posição agregada em 01/09/2026 (1º de setembro); nenhum dos dois substitui a data explícita. A posição e o custo por SKU foram encontrados no relatório do Bling `Visão Financeira do Estoque`, com “Custo médio”, e estão descritos em `DRE-BLING-STOCK-ANCHOR-2026-01-09.md`. A responsável determinou deixar o SKU `97001` (“AMOSTRA 70% CACAU”) fora do cálculo enquanto questiona sua origem. O registro fica preservado para auditoria; sua exclusão temporária não é zero nem baixa. Assim, a âncora integral e o CMV continuam pendentes. O HTML informa R$ 160.454,96 de estoque agregado no início de setembro e R$ 166.427,04 no fim, e ressalva que a posição do ERP não comprova o CMV vendido. A comparação oficial continua sendo a matriz aprovada de setembro, não o HTML auxiliar.

Também conferi o CSV atual de Contas a Receber: 15.650 títulos, nenhum com estado `PARTIALLY_PAID` (14.773 pagos, 872 abertos e 5 cancelados). A responsável confirmou que não há título pago parcialmente; isso não significa recebimentos iguais a zero.

Na T06, “Atualizar dados da tela” agora consulta novamente a memória do mês selecionado depois da sincronização. A mudança corrige a releitura da execução salva, mas não calcula nem grava um snapshot ausente. Validação: `App.test.tsx` (42 testes), build frontend e `go test ./internal/financial ./internal/drememory` passaram. T06 continua sem cálculo real, conciliação de fontes e aprovação; a ordem continua sendo concluir T06 antes de retomar o card TOTAL RECEBIDO da T03. Evidência detalhada: [`DRE-SOURCE-READINESS-2026-11-22.md`](evidence/DRE-SOURCE-READINESS-2026-11-22.md).

### Ajuste do waterfall visível na T06 — 22/11/2026

A auditoria encontrou que a tabela tinha códigos da DRE genérica em vez dos códigos do waterfall gerencial carregado pelo manual. Isso impedia a correspondência entre linhas salvas e exibidas e mantinha uma linha indevida de tributos sobre o lucro. A interface foi alinhada às rubricas e aos códigos do cálculo de referência, passou a renderizar as linhas da execução selecionada quando disponíveis e teve corrigida a explicação do DAS (estimado até o pagamento real e então substituído). Os indicadores aprovados de EBIT, EBITDA, CAPEX pago e CAPEX acumulado foram preservados. Validação em 22/11: build, lint, 42 testes de `App.test.tsx` e `go test ./internal/financial ./internal/drememory -count=1` passaram. `docs/evidence/DRE-SOURCE-READINESS-2026-11-22.md` registra o limite restante: sem snapshot real, fonte de CMV de 09/01/2026 e demais fontes classificadas, T06 continua sem valores homologáveis.
