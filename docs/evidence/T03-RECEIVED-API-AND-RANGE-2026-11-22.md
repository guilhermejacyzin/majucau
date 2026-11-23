# Auditoria do card Total Recebido — T03

**Data da conferência:** 22/11/2026  
**Data inicialmente selecionada na T03:** 22/11/2026 a 20/01/2027
**Fonte confrontada:** Bling → Contas a Receber → opção Recebidas → filtro Data de Recebimento

## Resultado observado

- No Bling, aplicar o filtro da T03 ao relatório Recebidas retornou zero títulos no período `22/11/2026–20/01/2027`.
- Para conferir o relatório e os campos disponíveis, consultei também `01/10/2026–22/11/2026`: a tela retornou 2.670 recebimentos; os totais informativos foram Valor total de R$ 706.272,12 e Taxa total de R$ 14.049,71. Esse total bruto não deve ser exibido como recebido líquido.
- Na T03, o card ainda mostrava `—` e “Relatório de recebimentos não importado”. O motivo do vazio é concreto: o leitor atual soma `receipts` vindos do importador de relatório (`bling_contas_recebidas_report_v1`); a atualização API de Contas a Receber não grava recebimentos em `receipts`.

## O que a API oficial oferece

O `GET /contas/receber` aceita `tipoFiltroData=R`, `dataInicial`, `dataFinal` e situações; a documentação oficial descreve `R` como data de recebimento e a situação `2` como recebido. O `GET /contas/receber/{id}` lista os IDs de `borderos`, mas o exemplo oficial de detalhe não entrega diretamente a data liquidada nem uma coluna `Recebido` líquida. O `GET /borderos/{id}` traz a data do borderô e, em cada pagamento, `valorPago`, juros, desconto, acréscimo e tarifa.

Portanto, é possível buscar a origem por API, sem depender de leitura manual da tela. Porém, a aplicação ainda precisa implementar a travessia Conta a Receber → borderô e reconciliar o cálculo de líquido com a coluna `Recebido` do relatório do Bling. Não inferir que `valorPago` já é líquido, nem descontar tarifa duas vezes, antes dessa conciliação.

## Regra para continuar

1. Fazer a sincronização de liquidações pelo período de recebimento usando somente Contas a Receber e seus borderôs vinculados.
2. Persistir fonte RAW, identificação da conta, identificação do borderô, data, taxa e valor líquido validado; não somar títulos parcialmente pagos, pois Gisele confirmou que não há pagamentos parciais nos registros atuais.
3. Comparar amostras e o total do mesmo intervalo contra a coluna `Recebido` do relatório do Bling. Registrar divergências antes de publicar.
4. Fazer card e detalhes da T03 lerem a mesma tabela `receipts`, aplicando `De` e `Até`; uma faixa vazia só vira R$ 0,00 depois de uma consulta/importação completa e bem-sucedida para essa origem e faixa.

## Referência

Documentação oficial da [API Bling v3](https://developer.bling.com.br/referencia), recursos **Contas a Receber** e **Borderôs**. Esta nota registra o esquema oficial consultado em 22/11/2026 e não substitui a homologação dos valores líquidos com o relatório da conta.

## Conferência adicional na tela autenticada — 22/11/2026

- A T03 estava selecionada de `22/11/2026` a `20/01/2027`. A lista oficial do Bling, em **Recebidas → Data de Recebimento**, aplicada à mesma faixa, mostrou **0 contas** e valor total `0,00`. Para esta faixa, o total correto é zero; um painel que deixa o card em branco não reflete o resultado da consulta.
- Na faixa ampla `01/11/2026–20/01/2027`, a lista mostrou 989 contas, valor total `271.141,21` e taxas `4.743,42`. O relatório impresso mostrou 991 itens. Essa diferença de dois registros continua sem reconciliação; os totais das duas telas não devem ser misturados.
- Inspecionei uma resposta RAW atual da API para um título recebido que também aparece na lista do Bling. O JSON armazenado contém situação, valor do título, vencimento e emissão, mas não contém data da liquidação, valor líquido `Recebido`, taxa ou vínculo de borderô. Logo, a API atualmente sincronizada não permite reproduzir esse total líquido para faixas com recebimentos.
- O card lê somente `receipts`, preenchida pelo importador do relatório. A API de Contas a Receber não grava essas linhas. Não converter o valor bruto da conta em líquido, não deduzir taxa presumida e não usar o total amplo de novembro/janeiro para uma faixa diferente.

**Decisão da usuária:** usar o campo exato `Recebido` do relatório do Bling. Para a conferência atual, a faixa correta é **01/11/2026 a 18/11/2026**, pois a conciliação ainda não havia sido feita e a usuária havia consultado o início do mês até o dia 18. A observação inicial de zero entre 22/11/2026 e 20/01/2027 não responde a essa conferência.

### Conferência autorizada — 01/11/2026 a 18/11/2026

- A lista **Contas a Receber → Recebidas**, com o período 01/11/2026–18/11/2026, mostrou 972 títulos, valor total de `R$ 267.001,76` e taxas de `R$ 4.603,69` no resumo lateral.
- A impressão gerada pela própria lista identificou o período `01/11/2026 a 18/11/2026`, 974 linhas e os campos `Valor taxa` e `Recebido`. O total impresso foi `R$ 4.603,69` em taxas e `R$ 267.001,76` na coluna `Recebido`.
- Há diferença de **duas linhas** entre a lista (972) e o relatório impresso (974). O total visível do relatório foi registrado, mas a diferença de linhas ainda precisa ser reconciliada antes de tratar a carga completa como homologada.
- A usuária confirmou que o período foi consultado antes da conciliação bancária. Logo, a fonte autorizada para este card é o relatório de Contas a Receber, pela data de liquidação e coluna `Recebido`; não usar Caixa e Bancos, o total bruto de vencimentos, nem subtrair taxas novamente.
- O protótipo permanece sem o valor porque a tabela local `receipts` ainda só é abastecida pelo importador do relatório. A tela de impressão autenticada observada é HTML para impressão e não foi obtido um arquivo CSV importável. Não foi gravado valor agregado como se fosse detalhe, nem criado lançamento sintético.

**Próximo passo necessário:** alimentar a tabela `receipts` com as linhas identificadas do relatório, preservar cliente, documento, forma, vencimento, liquidação, taxa e `Recebido`, reconciliar as duas linhas de diferença e então atualizar/reabrir a T03 para comparar card e detalhes. A API sincronizada atualmente não fornece por si só os campos necessários; a importação via borderôs só deve substituir o relatório depois de demonstrar igualdade linha a linha e no total.

### Referência oficial sobre o líquido

A Central de Ajuda do Bling define, na opção **Recebidas**, “Recebido” como o valor líquido efetivamente recebido, determinado na liquidação, e descreve a relação como valor total menos taxas. O mesmo artigo informa que o relatório exibe valor da taxa e valor recebido. A implementação deverá usar essa linha/valor já definido pelo Bling e validar o mapeamento dos campos do borderô contra o relatório, sem subtrair taxa duas vezes. [Como controlar as taxas que pago sobre algumas formas de pagamento no Bling](https://ajuda.bling.com.br/hc/pt-br/articles/360035872974-Como-controlar-as-taxas-que-pago-sobre-algumas-formas-de-pagamento-no-Bling).

## Implementação no projeto — 22/11/2026

O código agora busca os detalhes dos títulos recebidos pela API, percorre seus
borderôs, preserva os payloads de origem e registra os recebimentos no ledger
`receipts`. O vínculo exige contato e documento iguais; o líquido é calculado
como `valorPago - tarifa` apenas quando juros, desconto e acréscimo são zero.
Casos sem vínculo, ambíguos ou com ajustes não homologados falham sem gravar
um total presumido. A consulta do dashboard escolhe o ledger da API depois de
uma carga normalizada e usa as mesmas linhas para o total e o detalhe; o
período da tela é aplicado pela data de liquidação.

Esta é uma implementação de código, não uma homologação da conta. Os testes
unitários exercitam payloads sintéticos e os pacotes focados passaram. Neste
checkout não há `MAJUCAU_TEST_DATABASE_URL`, e nenhuma execução autenticada da
API seguida de comparação com as 972 linhas da lista / 974 linhas impressas e
R$ 267.001,76 foi concluída. Portanto, não afirmar que o valor do card já está
corrigido ou que a integração foi validada. A interface do Bling foi apenas
referência de conferência; não deve ser usada como mecanismo diário de coleta.

### Auditoria do acionamento do T03 — 22/11/2026

Correção da análise anterior: o T03 atualiza uma fotografia completa pela API,
sem enviar o período selecionado, e aplica `De`/`Até` localmente sobre as linhas
persistidas. Isso é compatível com a regra do projeto de reler todas as contas
sem restringir a atualização automática a um período curto; a ausência das datas
no pedido de sincronização não prova, por si só, que a tela atualizou a faixa
errada.

### Onde a extração acontece

No protótipo atual, o computador executa a interface e o serviço local (worker),
e mantém o banco PostgreSQL de desenvolvimento. Isso não significa extração pela
tela: o worker faz as requisições à API oficial do Bling e grava os retornos no
banco local. A tela autenticada do Bling foi usada somente para conferência
visual do relatório; não é lida automaticamente nem serve de entrada para a
sincronização. Enquanto o projeto estiver rodando localmente, o worker e o banco
precisam estar ativos para essa atualização acontecer.

A etapa que precisa ser comprovada é a conclusão da fotografia completa e a
conciliação da composição de `valorPago`, tarifa e ajustes do borderô com o campo
exato `Recebido` do relatório. A normalização atualmente busca detalhes de
títulos pagos do histórico para percorrer os borderôs; isso pode aumentar o
tempo da atualização e ainda não foi executado e comparado com a conta real.
Logo, não afirmar que os valores do T03 estão corrigidos só porque o botão
aciona a API ou porque os testes sintéticos passam. A tela do Bling serve como
referência manual de conferência, não como mecanismo diário de coleta.

### Execuções reais da API — 22/11/2026

O serviço local conectado ao Bling concluiu a leitura de 15.646–15.648 títulos
em 157 páginas, mas os lotes de Contas a Receber permaneceram `RAW_ONLY` e não
foram publicados. A primeira causa foi divergência de situação entre lista e
detalhe; essa comparação foi removida mantendo a validação de ID e contato. A
causa seguinte foi um contrato incorreto no normalizador: o código esperava
`borderos` como lista de objetos `{ "id": n }`, enquanto a OpenAPI oficial
define o campo como lista de inteiros `[n]`. O normalizador e seus testes foram
alinhados para interpretar somente a lista documentada e rejeitar IDs inválidos.
Ainda é necessário repetir a leitura real e comparar os recebimentos com o
relatório antes de afirmar que o card foi atualizado.

Isso comprova a diferença entre executar localmente e extrair localmente: o PC
hospeda temporariamente o protótipo, o worker e o PostgreSQL de desenvolvimento;
os títulos e detalhes vêm das chamadas HTTP à API do Bling. O acesso à tela do
Bling foi apenas conferência visual. Para a atualização continuar quando o
protótipo não estiver aberto, será necessário hospedar o worker e o banco num
serviço sempre ativo; isso ainda não foi configurado.

**Contrato consultado:** OpenAPI oficial do Bling, rota `GET
/contas/receber/{idContaReceber}`, schema `ContasReceberDadosBaseDTO`, campo
`borderos` descrito como array de IDs inteiros: [Referência oficial da API](https://developer.bling.com.br/referencia).

### Nova tentativa e recorte indicado pela responsável — 22/11/2026

A responsável indicou o recorte correto de conferência na origem: **Contas a
Receber → Recebimento → conta Itaú → filtro Recebidas**. Esse recorte determina
quais liquidações devem ser reproduzidas pelo worker via API; consultar a tela
é apenas uma conferência visual, não uma entrada manual no banco do Majucau.

Depois da correção do formato `borderos`, a nova tentativa real da API leu
15.650 títulos, mas o lote terminou em `FAILED`/`RAW_ONLY` com
`BLING_API_SCOPE_INSUFFICIENT` (iniciada às 22:26:22 e encerrada às 22:30:41,
horário de Brasília). Portanto, nenhum recebimento desse lote foi publicado
para o card. O erro atual é de autorização HTTP 403 em uma leitura usada na
preparação dos títulos; o código sanitizado não identifica qual chamada
(`contas/receber/{id}`, contato ou borderô) recebeu a recusa. Não afirmar ainda
que falta especificamente o escopo de Borderôs sem instrumentar a chamada que
falha.

A lista de Contas a Receber foi lida pela API. A camada que prepara títulos
pagos consulta detalhes complementares e atualmente aborta o lote quando uma
dessas leituras retorna 403. A conexão deve continuar sem publicar número
recebido até identificar e resolver a permissão exata. A documentação do
Bling informa que o aplicativo só acessa recursos cobertos pelos escopos
selecionados e que a alteração de escopos exige salvar a configuração e
autorizar novamente a instalação: [escopos e autorização do aplicativo
Bling](https://developer.bling.com.br/aplicativos).

O banco local confirma 157 páginas RAW e nenhuma página `.prepared` nessa
tentativa; portanto, a recusa ocorreu antes da preparação da primeira página
completa. O lote e seu log sanitizado não registram a rota HTTP recusada. Para
não adivinhar que foi especificamente o endpoint de Borderôs, a próxima
execução terá códigos separados para recusa em detalhe de recebível, contato e
borderô; depois disso, a ação de permissão pode ser indicada com precisão.

### Separação da atualização de T03 — 22/11/2026

Foi corrigido o fluxo `SyncReceivablesNow`: ele consulta Contas a Receber e os
dicionários necessários para identificar forma de pagamento e conta financeira,
sem disparar Contas a Pagar nem Caixa e Bancos. Esses dois recursos não são fonte
do card “TOTAL RECEBIDO”. O valor continua vindo das liquidações confirmadas de
Contas a Receber, pela data de recebimento e valor líquido. A captura indicada
pela responsável para conferência é **Recebimento → Itaú → Recebidas**.

A tela de T03 só deve apresentar valores depois da nova carga API normalizada.
O campo `portador` do detalhe da conta e a associação com a conta financeira
Itaú ainda precisam ser confirmados com a resposta real e comparados ao
relatório filtrado. Não substituir essa confirmação por valores do Fluxo de
Caixa, de Caixa e Bancos ou por Contas a Pagar.

### Correções da fonte Itaú e estado da integração — 22/11/2026

A regra de origem foi separada de Contas a Pagar: o card “TOTAL RECEBIDO” usa somente **Contas a Receber → Recebidas**, conta **Itaú**, dentro de `De`/`Até`. A atualização própria de T03 não consulta Caixa e Bancos nem Contas a Pagar.

O parser agora exige e guarda o `portador.id` de cada borderô junto do recebimento. O total e as linhas detalhadas só leem recebimentos cujo identificador corresponde a uma única conta cuja descrição na última lista normalizada de Contas Financeiras contém “Itaú”. Se o borderô não trouxer portador, a lista de contas não carregar ou a identificação Itaú for ambígua, o valor permanece indisponível; não mistura outros bancos e não converte ausência em zero.

A auditoria do banco em 22/11 mostrou a razão concreta do cartão vazio: a lista API de Contas a Receber leu 15.651 registros, mas o lote falhou antes de publicar dados normalizados com `BLING_RECEIVABLE_BORDERO_SCOPE_INSUFFICIENT`. A consulta do endpoint `GET /borderos/{id}` recebeu HTTP 403. A lista de Contas Financeiras também falhou (`contas-contabeis`, ainda sem código específico na tentativa anterior), portanto ainda não confirmou a identificação da conta Itaú. Nenhum recebimento foi publicado pelo lote. O último snapshot do worker abre sem falha de dashboard e mantém o estado de Recebidos como indisponível, sem número inventado.

Após identificar o portador do borderô, deve-se conferir a conta Itaú e comparar as liquidações por data e valor líquido com o campo `Recebido` da referência escolhida pela responsável. A autorização da API ainda precisa permitir Borderôs e a leitura da identidade financeira. O Bling documenta que o aplicativo só acessa os escopos cadastrados e autorizados; alterações de escopo exigem salvar e autorizar novamente a instalação: [escopos e autorização do aplicativo Bling](https://developer.bling.com.br/aplicativos).

### Diagnóstico refinado de permissões — 23/11/2026

A sincronização independente de Contas Financeiras, executada depois de tornar o registro da falha mais claro, também recebeu HTTP 403 e foi registrada como `BLING_API_SCOPE_INSUFFICIENT` no recurso `contas-contabeis`. Assim, a T03 depende de autorização de leitura para **Borderôs** e **Contas Financeiras** para obter a data/valor recebido e confirmar que o portador do borderô é Itaú. O app deve ser autorizado novamente depois de incluir os dois escopos necessários no cadastro do aplicativo. A atualização não publica recebimentos enquanto qualquer uma dessas identificações faltar.

### Mapeamento confirmado pela responsável — 23/11/2026

O card **Recebidos** deve refletir a origem escolhida no Bling em: **Contas a Receber → Recebimento → conta Itaú → filtro Recebidas**. A base do valor e da lista detalhada é a data de liquidação e o valor efetivamente recebido líquido; não usar valor bruto, vencimento, saldo do banco ou total de Contas a Pagar. Contas a Pagar é outra tela e outra origem, sem participação neste cálculo. A camada T03 já exibe esse mapeamento nos detalhes e não publica valor confirmado enquanto a API não fornecer os dados e a identificação da conta.

### Verificação do card após a reclamação de valor zerado — 23/11/2026

Inspecionei a janela Wails em execução na T03. Na versão atual, `TOTAL RECEBIDO` aparece como `—` e informa “Recebimento não confirmado pela API · Itaú”; não aparece como `R$ 0,00`. O snapshot do worker também retorna `receivables_received.state=UNAVAILABLE`. Portanto, o resultado continua ausente e não pode ser tratado como zero confirmado. Corrigi o vínculo da T03 para ler `receivables_received` explicitamente, separado de `receipts_month` (métrica de movimentos bancários), e acrescentei um teste que impede o total bancário mensal de ser usado como substituto. Isso corrige a separação de origem, mas não cria o valor de recebimentos: o Bling negou HTTP 403 para Borderôs e Contas Financeiras. A sincronização com esses escopos continua necessária para preencher o card e seus detalhes.

### Atualização manual observada — 23/11/2026, 01:49

- Na T03, acionei **Atualizar dados da tela**. O botão entrou em “Atualizando dados financeiros…” e permaneceu ocupado até a API concluir.
- A atualização terminou às `01:49` e exibiu o erro de autorização: o Bling recusou Borderôs e Contas Financeiras. O card `TOTAL RECEBIDO` continuou `—`; portanto a tentativa real não carregou o valor.
- O período visível era `23/11/2026–21/01/2027`. `R$ 271.263,63` é o card **TOTAL A RECEBER**, não o valor recebido.
- Corrigi o texto do alerta no código para orientar a responsável a habilitar os acessos e executar a atualização novamente; a janela aberta ainda conserva a mensagem da tentativa anterior.
- Validação da alteração: `npm test -- src/App.test.tsx` passou com 44 testes e `npm run typecheck` passou. Isso valida a interface e a mensagem, mas não substitui a permissão nem comprova recebimentos reais.
- Próximo passo bloqueado por autorização externa: incluir escopos de leitura de Borderôs e Contas Financeiras no aplicativo Bling, autorizar novamente e repetir a atualização. O Bling informa que alterações de escopo revogam as autorizações existentes; ainda não declarar T03 homologada.
