# T02 — consulta do último saldo diário do Itaú

Atualizado em 21/11/2026.

## Regra confirmada pela responsável

O card **Saldo atual** deve consultar o valor de saldo já registrado na data
conciliada mais recente do Itaú. O card não soma nem recalcula o saldo com
movimentos, receitas ou despesas. A tabela/gráfico semanal continua projetando
cada fechamento pela abertura da semana + receitas líquidas − despesas.

## Auditoria do valor que apareceu na tabela

Na captura enviada, a linha “Saldo inicial” da coluna Total repete a abertura
da primeira semana; “Saldo acumulado” na coluna Total repete o fechamento da
última semana. O fechamento é uma projeção matemática, não o saldo bancário
atual.

Consultei a base PostgreSQL local do protótipo: ela contém somente o checkpoint
aprovado de 06/11/2026. O número que aparece como abertura na captura não existe
nesse registro e, portanto, não pode ser explicado nem confirmado por essa
base. A origem desse número permanece não identificada; não tratar como saldo
conciliado.

## Auditoria da API oficial

O OpenAPI oficial consultado em 21/11/2026 descreve `GET /caixas` como lista de
lançamentos. A listagem não contém valor de saldo diário. Em `GET
/caixas/{idCaixa}`, o campo `saldo` é um indicador `S`/`N` (“ajuste de saldo após
o lançamento”), não um montante bancário. `GET /contas-contabeis` fornece a
identidade/configuração das contas financeiras, não seus saldos.

Referência: [OpenAPI oficial do Bling](https://developer.bling.com.br/referencia).

## Alteração de código feita

`readLatestItauBalance` agora lê apenas o registro de saldo datado mais recente
disponível até a data selecionada. A soma de movimentos conciliados foi
removida da leitura do card. O teste de integração confirma tanto a escolha da
data mais recente cadastrada quanto que inserir movimentos não muda o saldo do
card. `go test ./internal/dashboard -count=1` passou em 21/11/2026.

## O que falta para refletir o último dia do Bling

A rotina atual ainda não extrai o saldo diário do relatório Caixa e Bancos: o
endpoint público documentado não fornece esse montante. A base local, por isso,
continua sem registro diário posterior ao checkpoint disponível. Não declarar
que o saldo do card está atualizado até implementar e validar a importação do
saldo diário do relatório e comparar a data/valor com o Bling.
