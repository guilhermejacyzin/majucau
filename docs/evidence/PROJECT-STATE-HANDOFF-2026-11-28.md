# Estado operacional e passagem de trabalho — 28/11/2026

**Corte da verificação:** 28/11/2026, 19:25 (America/Sao_Paulo).
**Objetivo:** permitir que outra pessoa retome o trabalho com fatos verificáveis, sem depender deste chat e sem tratar hipótese como resultado financeiro.

Esta passagem atualiza e corrige a de [23/11/2026](PROJECT-STATE-HANDOFF-2026-11-23.md). Ela registra o estado do repositório e do computador observado hoje. **O protótipo não foi aberto hoje pelo inicializador suportado, o banco não foi consultado e nenhum valor financeiro foi validado nesta atualização.**

## Resumo para quem vai continuar

- O repositório está na branch `codex/dre-calculation-memory-20261120`, commit `9f2d5dddfe96b542cb6bd5af8d732e1083c11934`, alinhado com a branch homônima no GitHub.
- Há um PostgreSQL 18 de desenvolvimento isolado preparado no computador em `artifacts/retained/postgresql-dev`, com dados locais e credencial DPAPI. O diretório e as credenciais não são versionados. **Existência do banco não comprova que ele contém o snapshot financeiro esperado.**
- O banco isolado estava parado; o serviço PostgreSQL geral do Windows na porta 5432 estava ligado. Não havia processo `majucau-worker` ativo. A ausência de `MAJUCAU_DATABASE_URL` nos ambientes globais é esperada: o inicializador injeta a variável somente nos processos que ele abre.
- A forma suportada de abrir o protótipo é `scripts/start-prototype.ps1`. Abrir `build/bin/majucau-dev.exe` diretamente não prepara banco, credencial de conexão temporária nem worker. A tela DRE vazia observada em 23/11 foi obtida por essa abertura direta; **ela não prova que a base isolada esteja vazia nem que a abertura suportada também ficará vazia**.
- Não executamos o inicializador neste corte. Portanto, a versão correta com os dados esperados e o conteúdo atual da base continuam sem confirmação visual/funcional.
- T03, T04 e T06/DRE seguem sem homologação financeira. Os detalhes e as regras registradas estão nas seções abaixo e nos documentos de evidência vinculados.

## 1. Identidade e estado do repositório

| Item | Valor observado |
|---|---|
| Repositório | `guilhermejacyzin/majucau` |
| Diretório local | `C:\Users\Gisele\Documents\Codex\2026-10-02\api-2\majucau` |
| Branch atual | `codex/dre-calculation-memory-20261120` |
| HEAD local | `9f2d5dddfe96b542cb6bd5af8d732e1083c11934` — `docs: record missing worker and database connection` |
| Branch remota correspondente | `origin/codex/dre-calculation-memory-20261120`, no mesmo SHA `9f2d5dddfe96b542cb6bd5af8d732e1083c11934` |
| `origin/main` | `39f8630390936717b2500c8b7ce923dc138cca72` |
| Outra branch remota existente | `origin/codex/majucau-artifact-consolidation`, SHA `c010e118396bd64dd6e58d427e93b14d81e69156` |
| Base comum entre a branch atual e a outra branch | `d41f2b0ff8fd06ae4c88bf1ca841448c21b514bf` |
| Diferença entre a outra branch e a atual | outra branch: 1 commit exclusivo; branch atual: 18 commits exclusivos |

As branches divergiram. Este trabalho não as mescla e não faz force-push. A atualização desta passagem deve ser publicada na branch atual. A reconciliação das branches precisa ser uma decisão separada, preservando o commit exclusivo de `codex/majucau-artifact-consolidation`.

No início da atualização, a única entrada não rastreada era `tmp/`. Ela não foi aberta, adicionada ou modificada. Pode conter sessão OAuth, dados locais ou outros arquivos sensíveis. Não a inclua em `git add .` nem em commits. O banco, o cofre DPAPI, logs locais e artefatos em `artifacts/` também não devem ser adicionados ao Git.

## 2. O que foi verificado no computador

Verificações somente de leitura feitas em 28/11/2026:

- `artifacts/retained/postgresql-dev/data/PG_VERSION` existe e contém `18`.
- O `postgresql.conf` desse banco limita escuta a `127.0.0.1` e porta `55438`.
- `artifacts/retained/postgresql-dev/credentials/runtime.dpapi` existe. Seu conteúdo não foi lido nem registrado. A proteção DPAPI depende da identidade Windows que a criou; o arquivo não é uma credencial portátil para outra pessoa/computador.
- O diretório local `credentials/worker-vault` existe. Não listar ou copiar seu conteúdo para Git.
- O `pg_ctl status -D artifacts/retained/postgresql-dev/data` retornou `no server running` (código 3). O serviço Windows `postgresql-x64-18` está `Running`; ele é outro serviço e não deve ser confundido com a instância isolada na porta 55438.
- Não havia processo `majucau-worker` ativo. `MAJUCAU_DATABASE_URL` não estava definida nos ambientes de processo, usuário ou máquina.
- `frontend/node_modules`, `frontend/dist` e o binário local do Wails em `artifacts/tools/go/bin/wails.exe` existem. `go.exe` foi localizado. O Wails não está no `PATH`, mas o inicializador reconhece o caminho local acima.
- O diretório local de dados teve última gravação em 22/11/2026 23:57. Isso é apenas metadado do diretório; não demonstra que as cargas estejam completas, corretas ou atuais.

Não foi feita consulta SQL, leitura de payloads, chamada à API do Bling, inicialização de worker ou captura de tela no corte de 28/11. Logo, não se pode afirmar que a base local tem todos os dados que a usuária espera nem que está vazia.

## 3. Como abrir o protótipo correto nesta máquina

O script do repositório é a entrada de desenvolvimento que prepara a composição esperada. Execute a partir da raiz do repositório, na mesma conta Windows que tem acesso à credencial DPAPI:

```powershell
cd C:\Users\Gisele\Documents\Codex\2026-10-02\api-2\majucau
.\scripts\start-prototype.ps1
```

O script, conforme leitura do código em `scripts/start-prototype.ps1`:

1. Confere o diretório de dados PostgreSQL 18, a configuração local e a credencial DPAPI.
2. Confere que PostgreSQL está limitado a `127.0.0.1:55438`; localiza PostgreSQL 18, Go, Wails e dependências da interface.
3. Compila `./cmd/worker` para `artifacts/cache/dev/majucau-worker.exe`.
4. Inicia o PostgreSQL isolado em `artifacts/retained/postgresql-dev` se ele estiver parado. Não usa nem altera o PostgreSQL da porta 5432.
5. Descriptografa a credencial apenas em memória e define `MAJUCAU_DATABASE_URL` e `MAJUCAU_SECRET_DIR` somente no processo iniciado.
6. Abre o worker e executa `wails dev`. A janela deve ser fechada para encerrar o worker e, se o script a iniciou, a instância PostgreSQL isolada.

O script informa que não cria dados financeiros de exemplo. Como iniciar o worker pode ativar o trabalho agendado/configurado no projeto e acessar fontes externas, registre a hora, a mensagem de sincronização e a fonte consultada. Não declare sincronização concluída apenas porque a janela abriu. Não execute o `.exe` em `build/bin` diretamente para validar os dados conectados: ele não recebe a composição temporária que o script prepara.

Se o script falhar, anote a etapa e a mensagem sanitizada. Não cole DSN, senha, token OAuth, conteúdo DPAPI, arquivos do cofre, cabeçalhos de autorização ou linhas de log que contenham segredos. Caso falte dependência, leia `README.md` e `scripts/bootstrap.ps1` antes de instalar qualquer coisa.

Para outro computador, um `git clone` sozinho não reproduz os dados locais: o banco e as credenciais ficam fora do Git e o DPAPI está vinculado à conta/máquina. A nova máquina precisa de uma preparação autorizada própria e uma fonte aprovada para carregar os dados. O Drive não está configurado como banco compartilhado; a configuração de conexão do Drive não está registrada no README. Não copiar o diretório PostgreSQL ou a credencial como substituto de uma arquitetura compartilhada.

## 4. Resultado visual anteriormente observado e limite da evidência

Em 23/11 foi aberto `build/bin/majucau-dev.exe` diretamente. A DRE de setembro de 2026 mostrou quatro cards e linhas sem valores e sincronização `—`. A aba `http://localhost:34115/` recusou conexão. Naquele momento, o worker não estava rodando e o executável aberto não tinha `MAJUCAU_DATABASE_URL` injetada. Isso explica aquela execução sem conexão; **não permite concluir que o banco isolado não tenha dados**.

O relatório de 23/11 assumiu que o banco não podia ser confirmado por não haver DSN global. Esse diagnóstico era incompleto: a DSN é criada pelo script suportado e os arquivos locais de banco/DPAPI existem. A correção desta passagem é deliberada. Ainda não sabemos se, após iniciar pelo script, o app carregará os resultados esperados. É necessário abrir e observar o fluxo suportado antes de identificar binários obsoletos ou apagar qualquer versão.

## 5. Estado funcional e financeiro conhecido

### Fluxo de Caixa / saldo

- Regra da usuária: o saldo atual reflete o último saldo do dia conciliado em Caixa e Bancos do Itaú; buscar esse saldo de encerramento, sem somar movimentos para reconstruí-lo.
- Entradas/receitas devem vir de Contas a Receber e despesas/saídas de Contas a Pagar; recebimentos externos de Nuvem Pago podem ser inseridos pela origem/local separado indicada no projeto. Caixa e Bancos é a origem do saldo, não substitui as fontes de receita/despesa.
- Houve aprovação visual anterior do gráfico semanal, mas a usuária relatou depois que receitas, despesas e saldo exibidos não batiam com os relatórios. Não considerar os valores do fluxo homologados.
- A verificação de hoje não conectou o app à instância isolada nem consultou o último saldo Itaú. Não há saldo corrente confirmado neste documento.

### T03 — Contas a Receber

- O seletor de período precisa controlar os cards, listas, detalhes e gráfico.
- A receber em aberto: Contas a Receber, usando o valor líquido que compõe o recebível e vencimento dentro de De/Até. Total e detalhes devem usar as mesmas linhas.
- Total recebido: Contas a Receber → Recebidas, conta Itaú, data de liquidação dentro de De/Até e valor líquido efetivamente recebido. Não usar valor bruto, vencimento, Caixa e Bancos ou Contas a Pagar como substitutos. A usuária confirmou que não há títulos parcialmente pagos.
- Última falha de API documentada: 23/11/2026, HTTP 403 ao ler Borderôs e Contas Financeiras. Não há tentativa nova registrada em 28/11; o card “Total Recebido” permanece sem valor homologado. A falha/ausência não deve ser apresentada como R$ 0,00.
- A existência de filtro inclusivo De/Até no código foi documentada, mas a reclamação de linhas antigas ou fora do período ainda precisa ser reproduzida pelo protótipo conectado.

Evidências: [API e intervalo do recebido](T03-RECEIVED-API-AND-RANGE-2026-11-22.md), [auditoria de detalhes](T03-RECEIVABLE-DETAILS-2026-11-15.md) e [identificação da forma de pagamento](T03-PAYMENT-METHOD-IDENTIFICATION-AUDIT-2026-11-22.md).

### T04 — Contas a Pagar

- Todos os cards e detalhes devem seguir a data De/Até do topo; vencimento fora do intervalo, inclusive dados antigos de 2023, não pode entrar.
- A regra de filtro inclusivo está no código e há tratamento do limite de 10.000 linhas, mas a usuária relatou novamente dados antigos e fora do intervalo. A ocorrência não foi reproduzida com uma execução conectada e não está homologada.
- Conferir na tela o período selecionado, cada vencimento nos detalhes, a sincronização e a origem/snapshot antes de alterar regra ou declarar resolvido.

Evidência: [intervalo e detalhes de Contas a Pagar](T04-PAYABLES-DATE-RANGE-DETAILS-2026-11-15.md).

### T06 — DRE

- A usuária pediu que a DRE siga fielmente o manual estudado, permita selecionar a competência mensal e mostre a memória que explica cada resultado. A regra combinada é estimar o tributo com cálculo rastreável até a usuária informar o valor real; quando constar como pago, usar o valor efetivamente pago.
- Documento de regra versionado no projeto: [`docs/source/Manual_DRE_Intelligence_Majucau_Dev.md`](../source/Manual_DRE_Intelligence_Majucau_Dev.md), complementado por [`docs/DRE-ACCOUNTING-POLICY-v1.md`](../DRE-ACCOUNTING-POLICY-v1.md) e evidências em `docs/evidence/`.
- Setembro/2026 foi informado pela usuária como mês já correto no projeto de referência e deve servir como comparação, mas existem referências numéricas conflitantes anotadas em evidência antiga. Não escolher um total conflitante sem localizar a versão de DRE aprovada e a memória correspondente.
- A âncora de estoque/custo para CMV registrada é o relatório de 09/01/2026. O SKU 97001 (“AMOSTRA 70% CACAU”) foi explicitamente excluído pela usuária até ela questionar sua origem; não incluir esse registro nem os R$ 85.930.000 indicados naquela extração sem nova autorização.
- A preparação do waterfall/memória e regras do manual tem progresso de código documentado, mas a DRE com dados reais não foi homologada. Categorias, fatos RAW/normalizados, custo/CMV e memória precisam ser rastreáveis e conferidos. Um zero por ausência de carga não é resultado verdadeiro.

Evidências: [estado das fontes da DRE](DRE-SOURCE-READINESS-2026-11-22.md), [agregação das fontes](DRE-SOURCE-AGGREGATION-2026-11-22.md), [waterfall](DRE-WATERFALL-CALCULATOR-2026-11-22.md), [referência de setembro](DRE-REFERENCE-APP-SEPTEMBER-2026.md), [âncora de estoque](DRE-BLING-STOCK-ANCHOR-2026-01-09.md) e [diferença de exportação](DRE-DASHBOARD-EXPORT-DISCREPANCY-2026-11-21.md).

## 6. Próxima sequência de trabalho

1. **Abrir o fluxo suportado** com `scripts/start-prototype.ps1`, na conta Windows que possui a credencial DPAPI. Registrar se banco, worker e Wails iniciaram e qual tela/horário de sincronização aparece. Não abrir o `.exe` isolado para essa validação.
2. **Confirmar sem alterar os dados** se o app lê o snapshot local esperado: conferir cartões, data de última carga e detalhe de origem. Se estiver vazio, identificar separadamente se falhou conexão, leitura do retrato, sincronização, API ou processamento; não concluir “banco vazio” sem consulta demonstrável.
3. **T03 recebido:** verificar/reautorizar o acesso de leitura aprovado, executar a leitura oficial e comparar quantidade, data de liquidação e valor líquido com Contas a Receber → Recebidas → Itaú. Registrar erro de API se ainda ocorrer; nunca preencher por estimativa.
4. **T03/T04 datas:** reproduzir com o período atualmente escolhido, incluindo uma amostra de linhas de detalhe. As datas e os valores dos cards devem ser reconciliáveis com exatamente essas linhas e fontes.
5. **Fluxo/saldo:** ler o saldo do último dia conciliado em Itaú e comparar com Caixa e Bancos; validar receitas e despesas separadamente contra Contas a Receber/Contas a Pagar. Não somar o saldo bancário a outra série que já contém saldo acumulado.
6. **DRE:** executar competência selecionada a partir de fontes armazenadas e versionadas, exibir memória e composição por origem, e confrontar setembro com a referência aprovada. Não homologar enquanto o manual, a carga e os valores não fecharem.
7. **Só depois de ver a versão correta com dados:** identificar as cópias antigas de executáveis e cumprir a solicitação anterior de retirar versões erradas. Preservar a base local, logs úteis e evidência necessária; não apagar antes da validação.
8. **Resolver divergência de branches** em tarefa própria, comparando o commit exclusivo `c010e11` com os 18 commits exclusivos da branch atual. Não force-push e não descarte o commit que existe somente na outra branch.
9. Atualizar esta passagem e `docs/META-PROJETO.md` a cada evidência que mude o diagnóstico. Manter afirmações “observado”, “relatado”, “implementado” e “homologado” separadas.

## 7. Arquivos e dados que não devem ir para o Git

- `tmp/` local não rastreado;
- `artifacts/retained/postgresql-dev/data/` (banco e possíveis dados financeiros);
- `artifacts/retained/postgresql-dev/credentials/runtime.dpapi`;
- `artifacts/retained/postgresql-dev/credentials/worker-vault/`;
- logs de worker/PostgreSQL antes de sanitizar;
- qualquer token, senha, DSN, payload pessoal ou exportação não anonimizada do Bling.

Faça `git add` somente dos caminhos de documentação explicitamente revisados. Não use `git add .` nesta árvore enquanto `tmp/` estiver presente.

## 8. Evidência desta atualização

Esta passagem foi baseada em inspeção do Git, configuração local não secreta, existência/metadados dos arquivos e leitura do fluxo de `scripts/start-prototype.ps1`. Não foram executados testes, migrations, consultas financeiras ou sincronizações: o pedido atual era registrar o estado, e a inicialização do worker pode produzir alterações locais e chamadas a fontes externas. A ausência de teste é intencional e não significa que T03, T04 ou DRE foram validados.
