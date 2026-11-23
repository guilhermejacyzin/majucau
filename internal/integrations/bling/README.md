# Bling — API oficial e importador controlado de apoio

## API oficial (caminho principal)

O Bling/API v3 é a fonte de verdade para fatos financeiros operacionais, em
modo somente leitura. O pacote contém um cliente técnico para:

- OAuth 2 Authorization Code e renovação por `refresh_token`, com o cabeçalho
  `enable-jwt: 1` exigido pela migração JWT;
- `GET /contas/receber` e `GET /contas/pagar`, com paginação (`pagina`/`limite`)
  e filtros explícitos por rota;
- consulta de detalhe `GET /contas/pagar/{idContaPagar}`,
  `GET /borderos/{idBordero}`, `GET /caixas/{idCaixa}` e
  `GET /categorias/receitas-despesas/{id}`;
- leitura limitada da hierarquia de categorias financeiras por ID, da
  categoria usada até a raiz, sem carregar a lista inteira;
- leitura de uma página limitada de `GET /caixas`, com página e período; o
  cliente aplica até 100 registros somente como limite local. A OpenAPI
  pública atual não documenta o parâmetro `limite` nessa rota nem informa o
  marcador de última página; o filtro opcional `idsCategorias` aceita até 100
  IDs positivos por consulta e cada filtro de data aceita no máximo 64 bytes;
- leitura de uma página de `GET /categorias/receitas-despesas`;
- classificação segura de 401/403, 429, timeout, indisponibilidade e resposta
  fora do contrato;
- preservação dos itens retornados como JSON bruto até a homologação dos
  campos reais da conta Bling.

As leituras são limitadas a 4 MiB por resposta e 100 registros por página; 100
é um teto local de segurança, não um máximo comprovado pelo Bling. Consultas
`GET` repetíveis usam o retry comum do projeto, com até três tentativas totais
para falhas transitórias. A troca e a renovação OAuth usam `POST` e não recebem
retry automático.

O cliente não grava credenciais, não escreve no Bling, não faz scraping e não
assume campos financeiros que ainda não foram confirmados em uma resposta
real. O segredo deve chegar somente ao worker, ser protegido por DPAPI e
nunca ser enviado ao frontend, colocado em URL ou incluído em logs/erros.

Os filtros de data seguem o contrato por recurso: Contas a Receber usa
`tipoFiltroData` (`V` para vencimento, `R` para recebimento) junto de
`dataInicial`/`dataFinal`; Contas a Pagar usa `dataVencimentoInicial`/
`dataVencimentoFinal` ou `dataPagamentoInicial`/`dataPagamentoFinal`. A
sincronização manual por vencimento consulta os dois recursos; por recebimento,
somente Contas a Receber; por pagamento, somente Contas a Pagar. Uma consulta
com apenas situação mantém o comportamento anterior e consulta ambos. Estes
filtros de data não fornecem, por si só, um cursor de alterações desde a última
execução.

As consultas de detalhe e categorias aplicam o mesmo limite de resposta,
cancelamento, JWT e retry seguro. Elas retornam apenas o objeto `data` como JSON
bruto; ainda não persistem esses detalhes nem os transformam em fatos do
Majucau. A listagem de categorias retorna uma página por chamada. Quando um
lançamento fornece um ID de categoria, `WalkFinancialCategoryHierarchy` pode
ler seus pais em sequência e entregar cada objeto ao chamador. Ele valida os
IDs, a categoria raiz, ciclos e uma profundidade máxima de 32. Quem gravar os
itens recebidos pelo callback deve fazer isso dentro de uma transação e
reverter em caso de erro.

O filtro `idsCategorias` é serializado como valores de query repetidos,
seguindo o padrão `form` para arrays de query do OpenAPI. Cada ID é validado
antes da chamada. Isso não identifica as categorias CAPEX da conta: seus IDs e
subcategorias ainda precisam ser confirmados pela conexão real.

O teste de conexão faz uma leitura mínima de `contas/receber` com uma linha.
Isso prova transporte, autorização e formato básico, mas não equivale à
homologação funcional dos campos. A homologação BK-040 ainda precisa registrar
endpoint, campo, significado, ausência, limites e uma amostra sanitizada da
conta autorizada antes da normalização contábil.

O adapter aplica o contrato oficial geral do Bling para listas GET: `pagina`,
`limite` e 100 registros por página por padrão. Na leitura real de `GET /caixas`
em 02/11/2026, páginas cheias corresponderam ao limite solicitado e a última
página com dados veio menor. A correção de paginação e normalização foi aplicada; a execução real terminou `SUCCESS`/`NORMALIZED` e publicou movimentos no banco local. A API retornou situação vazia, preservada sem interpretação financeira; sua inclusão nos totais realizados aguarda confirmação da responsável. Se ocorrer erro futuro, a publicação continua atômica: o retrato anterior e o cursor permanecem intactos. A evidência e os limites desta proteção estão em
`docs/evidence/BLING-PAGINATION-CONTRACT-2026-10-11.md` e
`docs/evidence/BLING-CASH-PAGINATION-2026-11-02.md`.

Os schemas públicos de categorias e de caixa descrevem `data[]`. Para `GET
/caixas`, a regra geral oficial de paginação somada à resposta observada na conta
define o limite efetivo de 100 registros. O adaptador oferece `ListCashMovements` e
`GetCashMovement`, que aplicam limite local de registros, JWT, cancelamento e
retry seguro, e preservam a resposta como RAW. Em `GET /caixas`, a consulta
envia `limite=100`; uma página curta encerra a lista mesmo sem metadados de
paginação porque o limite foi documentado e observado nas páginas da conta.
Uma falha antes de uma página curta reconhecida rejeita a carga como incompleta
e mantém o retrato anterior. A lista foi confirmada em execução real `SUCCESS`/`NORMALIZED` em 02/11/2026; a semântica de situação vazia continua pendente para os totais financeiros. O campo `situacao` da movimentação é uma string
opcional; valores vazios ou novos são preservados como metadado sem classificação
financeira implícita. A tela só deve contá-los conforme a regra financeira
aprovada. O campo `valor` chega assinado na conta: `debCred=D` e valor negativo
formam uma saída, enquanto `debCred=C` e valor positivo formam uma entrada. O
adapter confere essa combinação, grava a magnitude exata e conserva a direção;
a consulta financeira apresenta saídas com sinal negativo. Uma combinação
divergente rejeita o lote. A lista não envia filtro
por ID de categoria até que sua codificação exata seja homologada. Os
IDs/hierarquia de CAPEX e a correspondência dos movimentos com os relatórios
da Majucau precisam ser confirmados antes de exibir valores. Consulte
`docs/evidence/CAPEX-REPORT-STRUCTURE-REVIEW-2026-10-11.md`.

Um `total` sem tamanho de página conhecido não basta para inferir se há próxima
página: o limite local de registros não é usado como se tivesse sido enviado
ao Bling. A leitura permanece incompleta até receber um marcador explícito ou
homologar o contrato real da conta.

Os serviços de sincronização leem páginas e gravam cada página como evidência
RAW append-only em uma transação PostgreSQL, com hash, versão corrente,
deduplicação, checkpoints e lote de sincronização. A atualização diária das
09:30 agora inclui `GET /caixas`, além de Contas a Receber e a Pagar. Se a rota
de caixa não comprovar o fim da lista, essa fonte falha sem substituir o último
retrato publicado nem avançar o cursor. A sincronização manual mantém os mesmos
recursos financeiros e filtros já aprovados. Nenhuma página é transformada em
pagamento ou CAPEX sem homologação dos campos e categorias reais. Para títulos
recebidos, a implementação em homologação percorre Contas a Receber → borderô,
preserva os payloads RAW e grava o valor líquido e a data de liquidação no
ledger `receipts`; o painel passa a usar a mesma origem nos totais e detalhes.
Esse caminho ainda requer comparação com o relatório real antes de ser tratado
como homologado.

### Registros conciliados no card de recebimentos — regra histórica de 15/11/2026

**Regra supersedida em 21/11/2026:** o card “TOTAL RECEBIDO” deve ser composto
por Contas a Receber, com data de liquidação e valor líquido recebido, e não por
Caixa e Bancos. Caixa e Bancos continua sendo a origem do saldo. A auditoria
posterior encontrou títulos pagos sem ledger de recebimentos; veja
[`docs/evidence/T03-RECEIVABLE-DETAILS-2026-11-15.md`](../../../docs/evidence/T03-RECEIVABLE-DETAILS-2026-11-15.md).
O comportamento abaixo documenta a implementação antiga e não é a regra vigente.

A referência oficial distingue os filtros `situacao` e
`situacaoConciliacao`: `situacao=R` significa registro ativo; `situacaoConciliacao=1`
retorna registros conciliados. Ambos os serviços de movimentos agora pedem
`situacao=R` explicitamente, e o serviço de conciliação também pede
`situacaoConciliacao=1`. O card “TOTAL RECEBIDO” soma apenas as entradas cujos IDs
constam na resposta conciliada completa, ligada à mesma carga de `GET /caixas`;
o modal usa exatamente a mesma associação. A ausência opcional do campo
`situacao` no JSON não invalida a associação nem faz uma entrada conciliada
desaparecer. A carga precisa ter paginação concluída e o snapshot de conciliação
completo antes de o total ser confirmado.

## Importador CSV de apoio — Contas Recebidas

O importador usa o relatório do Bling como uma entrada local controlada para
fixtures, conferência e contingência operacional aprovada. Ele não substitui a
API oficial e não deve ser tratado como a implementação final de sincronização.
A forma de pagamento pode conter `NUVEMPAGO 1X`, `NUVEMPAGO 2X`, `NUVEMPAGO 3X`
ou `Nuvemshop PIX`, mas isso não muda `source_system=BLING`.

## Contrato

O parser espera exportação CSV separada por ponto e vírgula com os campos equivalentes a:

`Cliente`, `Histórico`, `Forma de pagamento`, `Nº documento`, `Vencimento`, `Liquidação`, `Situação`, `Valor taxa`, `Recebido`.

Somente `Situação=pago` vira `ReceiptCandidate` confirmado. Linhas abertas, canceladas ou sem documento ficam em `RowError`; não são convertidas em zero nem entram no total. Documentos duplicados no mesmo lote também ficam em erro para impedir dupla contagem.

O leitor impõe 1 MiB por campo, 4 MiB por registro e 256 campos enquanto consome o fluxo, sem limite total de linhas. Exceder qualquer teto é falha técnica do arquivo: a pasta não é importada. Erros de validação comuns por linha continuam permitindo salvar as linhas válidas e fechar o lote como `PARTIAL`.

O PDF `Bling - Relatório de Contas a Receber` fornecido em 20/09/2026 foi usado para confirmar visualmente os nomes e a semântica das colunas. O serviço `ReceiptImportService` abre a transação, carrega a conexão Bling, grava `raw_records`/`receipts` e finaliza o lote de sincronização de forma atômica.

## Pasta de entrada

`ImportReceiptsFolder` percorre uma pasta local em ordem alfabética e processa somente arquivos `.csv`. Cada arquivo recebe SHA-256 e contagens de importados/erros. Arquivos de Nuvemshop/Nuvem Pago não atendem ao cabeçalho Bling e são rejeitados explicitamente; nunca são reinterpretados como recebimentos realizados. Arquivos que não são CSV são ignorados e listados no resultado.

O worker usa `PreviewReceiptsFolder` para a prévia local sem dependência de PostgreSQL. As linhas são processadas em streaming; a deduplicação exata usa HMAC com chave aleatória por execução em um índice temporário cifrado no disco, e os nomes são ordenados em runs temporários cifrados. O diretório é removido ao final. A prévia retém no máximo 50 metadados de arquivo e 50 problemas, mantendo contagens totais em `file_count` e `error_count`; a tela preserva a mesma apresentação. Um preflight em streaming mantém a validação de arquivo inteiro e detecta mudança do conteúdo durante a prévia.

`ImportReceiptsFolder` permanece disponível como helper legado para callers internos, mas não é usado pelo worker para a prévia. A importação de produção usa `StreamReceiptsFolder` e `StreamReceiptsCSV`: valida e persiste cada linha válida dentro da mesma transação do lote, sem guardar todas as linhas no heap. A deduplicação de produção fica numa tabela temporária do PostgreSQL com HMAC por execução; o identificador externo em texto puro não é gravado nessa tabela, e ela é removida no commit ou rollback.

Falha técnica, cancelamento ou limite excedido reverte o lote inteiro. Erros de validação por linha continuam rejeitando somente as linhas inválidas e fechando o lote como `PARTIAL`, conforme a regra aprovada. Na importação, a lista de CSVs é lida em blocos de 256 nomes e ordenada numa tabela temporária, sem crescer no heap. Na prévia, a fila de arquivos é ordenada externamente em blocos limitados e os registros temporários não guardam identificadores de origem em texto puro.

O método IPC `bling.receipts.preview` chama essa leitura pelo worker e retorna apenas nomes de arquivos, hashes, contagens e até 50 problemas sanitizados. A UI nunca recebe nomes de clientes, históricos ou valores de linhas.

O método IPC `bling.receipts.import` só funciona quando o worker tem o PostgreSQL dedicado configurado em seu ambiente seguro (`MAJUCAU_DATABASE_URL`, sem senha em logs ou argumentos). Ele cria o lote e comita RAW + ledger atomicamente; sem banco ou conexão Bling configurada, retorna código estável e não altera arquivos nem dados.

## Recebimentos por API — estado de homologação em 22/11/2026

Na sincronização completa, títulos com `situacao=2` carregam o detalhe de
Contas a Receber, seguem os IDs de `borderos` e consultam `GET /borderos/{id}`.
O normalizador vincula exatamente uma linha de pagamento por contato e número
do documento. O valor salvo em `receipts.amount` é `valorPago - tarifa`, que
corresponde à regra documentada para o líquido “Recebido” quando juros,
desconto e acréscimo são zero. Para ajustes diferentes de zero, vínculo ausente
ou múltiplo, a carga falha de forma conservadora; nenhum valor ambíguo é aceito.

O dashboard seleciona o ledger da API após uma carga normalizada bem-sucedida;
card e detalhe consultam as mesmas linhas e a interface aplica De/Até pela
data de liquidação. O CSV continua apenas como fallback de conferência.

**Limite atual:** os testes unitários usam payloads sintéticos. Neste checkout,
`MAJUCAU_TEST_DATABASE_URL` não está configurada, portanto não foi executada a
integração PostgreSQL nem uma carga autenticada da conta. A comparação da soma,
quantidade e linhas com `01/11/2026–18/11/2026` (972 na lista, 974 no impresso,
líquido de R$ 267.001,76) ainda está pendente. Não declarar a T03 homologada ou
o card correto antes dessa conferência.

## Validação PostgreSQL

O teste opt-in `TestReceiptImportServicePostgresE2E` roda no job PostgreSQL da CI com banco descartável e fixture sanitizada. Para executá-lo manualmente com o schema aplicado:

Evidência da execução aprovada em CI: `docs/evidence/CSV-STREAMING-CI-2026-10-02.md`.

```powershell
$env:MAJUCAU_TEST_DATABASE_URL = 'postgres://postgres@127.0.0.1:55439/majucau_test?sslmode=disable'
$env:MAJUCAU_TEST_RECEIPTS_FOLDER = (Resolve-Path 'internal/integrations/bling/testdata/e2e').Path
go test ./internal/integrations/bling -run TestReceiptImportServicePostgresE2E -count=1 -v
```

O fixture contém duas linhas pagas e uma linha em aberto. A primeira execução deve criar dois recebimentos e terminar como `PARTIAL`; uma nova execução deve atualizar os dois, sem duplicar o RAW corrente.
