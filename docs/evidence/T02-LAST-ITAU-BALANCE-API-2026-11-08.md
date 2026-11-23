# Auditoria T02 — divergência de saldo e atualização por conciliação

Atualizado em 08/11/2026. Este registro substitui a conclusão anterior de que
a abertura da primeira semana deveria sempre repetir o valor do card, sem
considerar movimentos conciliados ocorridos depois da data-base.

## Correção da regra do card — 21/11/2026

A responsável corrigiu a regra: **o card apenas busca o saldo diário já
registrado e mostra o saldo da data conciliada mais recente**. O card não soma
movimentos, receitas ou despesas. A soma semanal existe apenas na projeção do
gráfico. Portanto, os passos 3 e 4 deste registro, quando descrevem somas para
atualizar o card, estão supersedidos.

Auditoria da especificação OpenAPI oficial em 21/11/2026: a lista `GET /caixas`
não expõe saldo final diário. No detalhe `GET /caixas/{idCaixa}`, o campo
`saldo` é documentado como indicador `S`/`N` de ajuste de saldo após o
lançamento, não como valor monetário. `GET /contas-contabeis` lista identidade
e configuração da conta, não o saldo. Assim, o card foi ajustado para ler o
registro diário mais recente já armazenado, mas a atualização automática desse
registro depende de identificar uma fonte que forneça o saldo diário do
relatório Caixa e Bancos (endpoint documentado adicional ou importação do
relatório). O checkpoint disponível no banco local continua sendo
R$ 62.548,33 de 06/11/2026; ele não comprova o saldo de uma data posterior.

## O que os prints comprovam

- A fórmula de cada semana mostrada é internamente consistente:
  saldo de abertura + entradas + saídas (negativas) = saldo de fechamento.
- Ao mudar o início do relatório de 07/11 para 08/11, o movimento do dia
  anterior deixa de aparecer na tabela, mas o saldo de abertura mostrado ainda
  é o saldo anterior a esse movimento. A diferença se propaga nos fechamentos
  seguintes. Portanto, a divergência final não nasce apenas na última semana.
- O relatório com outro início de período não pode ser usado como comparação
  direta sem alinhar datas, conta e opções. O print da tela serve como evidência
  do problema de corte; não prova sozinho se o movimento anterior estava
  conciliado.

## Causa encontrada no Majucau

O código estava usando `situacao=R`, que na API significa **lançamento
registrado**. Isso não significa **lançamento conciliado**. A listagem de
`GET /caixas` não devolve o estado da conciliação dentro de cada item. Por isso,
o código não tinha como separar com segurança o movimento que pode atualizar o
saldo-base daquele que apenas aparece no fluxo.

O problema era técnico: faltava sincronizar a lista oficial filtrada por
conciliação e aplicar o saldo-base na data correta. Não era necessário ler a
tela do Bling ao vivo para descobrir a situação de cada movimento.

## Como o dado será obtido e atualizado

1. Às 09:30, em `America/Sao_Paulo`, o worker lê todas as páginas de
   `GET /caixas` usando o filtro oficial `situacaoConciliacao=1` (conciliados),
   desde o início do histórico aprovado.
2. O Majucau grava, em um retrato separado por execução diária, os IDs retornados
   pelo filtro. O conjunto contém apenas a identificação necessária para
   reconhecer os conciliados; os lançamentos e valores continuam vindo da
   leitura oficial geral de movimentos.
3. **Regra supersedida para o card:** o card não soma movimentos; a regra atual
   é ler o saldo da data conciliada mais recente já armazenado.
4. Para o gráfico, a abertura deve usar o saldo diário de referência e cada
   fechamento semanal alimenta a semana seguinte por meio da projeção de
   receitas líquidas menos despesas. Isso não altera o valor exibido no card.
5. Se a consulta não terminar, as páginas estiverem incompletas ou os retratos
   não pertencerem à mesma execução, o Majucau não avança o saldo com dados
   misturados: mantém o último dado válido e sinaliza estado parcial.

Conciliações feitas depois das 09:30 entram na próxima execução diária das
09:30. A execução é idempotente e relê o histórico completo; assim, não depende
de um evento de navegador nem de a usuária mandar outro print.

## Implementação entregue nesta alteração

- Filtro de conciliação validado pelo contrato OpenAPI oficial: `1` conciliado,
  `2` não conciliado, `3` todos. O parâmetro anterior `conciliados` foi
  substituído por `situacaoConciliacao` no changelog oficial.
- Nova sincronização paginada `caixas.conciliadas`, com a mesma data de
  referência/correlation ID da carga diária e publicação normalizada própria.
- Nova tabela de retrato de IDs conciliados, com privilégios explícitos de
  leitura e gravação do worker e migration forward-only `000024`.
- A carga diária só se considera concluída quando o retrato geral e o de
  conciliados estiverem prontos na mesma execução.
- O cálculo de saldo do card e da abertura da semana usa o checkpoint aprovado
  mais os movimentos conciliados da conta Itaú. A tabela e a fórmula semanal
  permanecem como aprovadas; nenhuma regra contábil foi alterada.
- A captura mais recente mostrou os rótulos de dia ainda cortados apesar do
  ajuste anterior. A correção atual ampliou o `viewBox` do SVG para 210 unidades
  e posicionou os rótulos em y=155. Testes verificam as datas no gráfico da T02
  e que o texto fica dentro do `viewBox`; a conferência visual nativa permanece
  pendente porque a captura da janela falhou por tempo limite.
- Em nova revisão, a responsável informou que o eixo ainda estava cortado. O
  rótulo de cada faixa passou a ocupar duas linhas (data inicial e final) para
  não comprimir nem sobrepor as semanas. A suíte de interface e o build foram
  repetidos após essa alteração; a conferência visual no aplicativo segue
  necessária.
- Como ainda aparecia cortado, os dois dias passaram a ser textos SVG separados
  em coordenadas verticais próprias, sem `tspan`. Os testes validam o início e o
  fim do intervalo em ambos os usos do gráfico (T01 e T02). A compilação Wails
  foi refeita; a captura de tela continua indisponível nesta sessão.

## Limites de validação

Os 73 testes frontend, o lint/build frontend, os testes Go focados e o build do
worker confirmam código e cálculo localmente. A migration 000024 ainda não foi
aplicada ao banco do protótipo. A nova consulta real com a
conta autorizada ainda precisa completar uma execução diária para
confirmar se o movimento anterior à janela estava conciliado e conferir a
T02 com o relatório Bling para as mesmas datas e opções. Até esse retorno, o
saldo calculado continua parcial, sem valor inventado. Nenhum saldo ou dado
financeiro real foi gravado neste arquivo ou em outros arquivos do Git.

Fontes oficiais: [referência OpenAPI do Bling](https://developer.bling.com.br/referencia),
[changelog do filtro de conciliação](https://developer.bling.com.br/changelogs).

## Atualização de apresentação do gráfico — 08/11/2026

As notas antigas sobre duas linhas de datas foram substituídas: um ponto representa uma faixa semanal e recebe um único intervalo em uma linha; em séries densas usa-se DD/MM–DD/MM, mantendo a data completa no detalhe. A semana sob o ponteiro recebe uma linha vertical alinhada às séries. Tooltip identifica Despesas, Receitas e Saldo. Gisele confirmou que a apresentação ficou correta; esse aceite não homologa o saldo nem a sincronização.
