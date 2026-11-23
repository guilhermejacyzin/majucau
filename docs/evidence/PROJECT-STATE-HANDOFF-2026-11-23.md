# Estado operacional e passagem de trabalho — 23/11/2026

Este documento consolida o estado observado nesta data para que outra pessoa
possa continuar o trabalho sem depender do histórico do chat. Separa fatos
verificados, relatos ainda não reproduzidos e próximos passos. Não homologa
valores financeiros.

## Identificação do projeto

- Repositório: guilhermejacyzin/majucau.
- Branch: codex/dre-calculation-memory-20261120.
- Base conferida antes desta atualização: a1862df255ded1aa082096cddc26a3aba110f172, igual ao origin.
- Aplicação atual: Windows/Wails, build/bin/majucau-dev.exe.
- Banco de desenvolvimento: PostgreSQL 18 local.
- O app consulta o worker local pelo Named Pipe; o worker deve estar disponível para carregar o retrato financeiro.

## O que foi visto ao abrir o projeto

O executável build/bin/majucau-dev.exe foi aberto. A janela exibiu a tela
06 — DRE, competência setembro de 2026. Os quatro cards (Receita Bruta,
Receita Líquida, Lucro Bruto e Resultado Líquido) mostraram “—”; a memória da
DRE também não exibiu valores e “Última sincronização” estava “—”. Portanto,
a versão aberta não apresentou os resultados que a responsável esperava.
Isso foi observado visualmente; ainda não foi provado se o banco está sem dados
ou se a aplicação não conseguiu carregar o snapshot.

Na consulta de processos/serviços, PostgreSQL estava em execução e não havia
serviço nem processo do worker Majucau em execução. Confirmei também que
MAJUCAU_DATABASE_URL não está configurado nos ambientes do processo, usuário
ou máquina, e não encontrei configuração local no repositório ou nas pastas
padrão examinadas. O código do app solicita o snapshot ao worker e retorna
estado indisponível se ele não responder. Portanto, a abertura observada não
tinha caminho configurado até os dados financeiros; isso explica a falta de
valores nesta execução. Ainda não confirma se o PostgreSQL contém ou não o
banco e o snapshot esperados. A listagem de bancos não pôde ser concluída
porque não há credencial local de conexão configurada. A aba local
http://localhost:34115/ também recusou a conexão; a janela aberta foi o app
Wails, não essa aba.

Há várias cópias de executáveis em build/bin/ e artifacts/. A cópia mais
recente encontrada em build/bin/ é majucau-dev.exe (23/11/2026 00:54);
também há cópias de 01/11 e 08/11. Nenhuma cópia foi apagada: a versão
correta com dados ainda não foi identificada e aberta com sucesso. As versões
de 01/11 e 08/11 são mais antigas, mas não foram apagadas porque a versão
correta com dados ainda não foi verificada; a responsável pediu que a limpeza
aconteça depois dessa abertura. Preservar instaladores, artefatos de teste
necessários e os dados do PostgreSQL.

## T03 — Contas a Receber

### Regras aprovadas

- TOTAL A RECEBER e os grupos por forma usam Contas a Receber, valor líquido e
  vencimento dentro do período inclusivo De/Até.
- TOTAL RECEBIDO usa Contas a Receber → Recebidas, conta Itaú, data de
  liquidação e valor líquido efetivamente recebido. Card e detalhe devem usar
  as mesmas linhas.
- Não substituir recebido por valor bruto, vencimento, Caixa e Bancos, saldo
  bancário ou Contas a Pagar.
- Não mostrar R$ 0,00 quando a leitura da origem falhar; ausência de dados
  confirmados não é zero.

### Estado verificado

O código da tela filtra recebíveis em aberto por vencimento >= De e <= Até; o
card de atraso e seus detalhes usam o mesmo conjunto limitado ao intervalo.
O recebido usa a data de liquidação dentro de De/Até. Isso comprova a regra no
código, mas não comprova que o executável que a responsável está vendo usa
esses dados nem que a lista contém todas as linhas.

A última tentativa real registrada (23/11/2026, 01:49) falhou com HTTP 403 ao
ler Borderôs e Contas Financeiras. Por isso, TOTAL RECEBIDO permaneceu
indisponível (“—”), e não existe total de recebimentos homologado nessa carga.
O próximo passo é identificar/reautorizar os escopos de leitura necessários,
reexecutar a atualização e reconciliar quantidade, data e valor líquido com o
relatório Contas a Receber → Recebidas → Itaú. Não copiar totais de outra faixa.

Evidências detalhadas: [T03-RECEIVED-API-AND-RANGE-2026-11-22.md](T03-RECEIVED-API-AND-RANGE-2026-11-22.md)
e [T03-PAYMENT-METHOD-IDENTIFICATION-AUDIT-2026-11-22.md](T03-PAYMENT-METHOD-IDENTIFICATION-AUDIT-2026-11-22.md).

## T04 — Contas a Pagar

O código da interface aplica De/Até inclusivo ao vencimento e usa os mesmos
conjuntos nos cards e detalhes. Há também uma correção no backend para
priorizar vencimentos atuais/futuros antes do limite de 10.000 linhas do
snapshot. A responsável voltou a relatar datas fora do período e relatórios
antigos; essa reclamação ainda não foi reproduzida no executável aberto nesta
sessão. Não declarar o erro resolvido só com a presença do filtro no código.

O limite de 10.000 linhas restringe consultas históricas que não estejam
representadas no snapshot. Para investigar a divergência:

1. Abrir T04 e anotar De/Até visíveis.
2. Atualizar a tela e registrar hora e resultado da sincronização.
3. Conferir que cada linha no card/detalhe tem vencimento dentro do intervalo.
4. Se aparecer vencimento de 2023 em um período de 2026, capturar o ID e
   rastrear fonte, snapshot ativo e caminho de renderização.
5. Conferir a mesma consulta na API pelo vencimento selecionado, sem misturar
   registros fora da faixa.

Evidência de implementação e limites:
[T04-PAYABLES-DATE-RANGE-DETAILS-2026-11-15.md](T04-PAYABLES-DATE-RANGE-DETAILS-2026-11-15.md).

## T06 — DRE

O seletor de competência mensal está implementado. A DRE deve seguir o manual
aprovado e guardar origem e memória de cálculo. O estado em branco visto ao
abrir a aplicação comprova que os resultados não chegaram à tela; não explica
sozinho se faltam dados no banco, sincronização, memória calculada ou leitura
do worker.

A DRE permanece sem valores reais homologados. Não preencher resultados por
estimativa inventada. Antes de considerar pronta, confirmar que os dados RAW e
normalizados necessários existem, executar as regras do manual, mostrar a
memória detalhada e reconciliar setembro com o resultado de referência
aprovado. O CMV continua condicionado à âncora de estoque/custo por SKU de
09/01/2026, com o SKU 97001 excluído temporariamente por solicitação da
responsável até esclarecimento de sua origem.

Evidências:
[DRE-SOURCE-READINESS-2026-11-22.md](DRE-SOURCE-READINESS-2026-11-22.md),
[DRE-IMPLEMENTATION-AND-HANDOFF-2026-11-21.md](DRE-IMPLEMENTATION-AND-HANDOFF-2026-11-21.md)
e [DRE-BLING-STOCK-ANCHOR-2026-01-09.md](DRE-BLING-STOCK-ANCHOR-2026-01-09.md).

## Sequência segura para continuar

1. Identificar qual versão do app se conecta ao worker/banco que contém o
   retrato esperado. Não apagar versões antes dessa conferência.
2. Confirmar se há snapshot financeiro no PostgreSQL e a data/identidade da
   carga. Manter credenciais e payloads sensíveis fora do Git e dos logs.
3. Iniciar somente o worker compatível com o app; observar se ele tenta
   executar sincronização agendada. Não ampliar escopos em nome da responsável
   sem autorização no momento da mudança.
4. Abrir a tela correta e verificar dados visíveis. Em T03/T04 comparar
   intervalos do painel com cada linha dos detalhes.
5. Corrigir o caminho que explica qualquer divergência e atualizar a evidência.
   Só depois remover as cópias identificadas como obsoletas.
6. Retomar a homologação da DRE com o manual e dados reais rastreáveis; manter
   T03 Recebido indisponível até autorização, execução e conciliação serem
   comprovadas.

## Segurança do repositório

O diretório tmp/ estava não rastreado antes desta atualização e pode conter
arquivos de sessão OAuth ou dados sensíveis. Não adicionar esse diretório ao
Git. Esta atualização deve incluir somente os documentos explicitamente
revisados.
