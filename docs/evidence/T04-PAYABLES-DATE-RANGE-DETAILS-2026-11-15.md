# T04 — período personalizado e detalhes de Contas a Pagar

**Data:** 15/11/2026  
**Estado:** publicada no branch de execução e aberta no protótipo para revisão visual; não homologada pela responsável.

## Regra aplicada

- A usuária pediu uma faixa “De/Até” que determina os dados dos cards e dos detalhes.
- O período é inclusivo: entram títulos com vencimento igual ou posterior a “De” e igual ou anterior a “Até”.
- A fonte é o relatório normalizado de Contas a Pagar do Bling, limitado à última carga diária disponível. Não usar a série pronta de Fluxo de Caixa nem registros de outras origens.
- O total do período soma os saldos em aberto das linhas elegíveis. O card “Vence na data” mostra a quantidade de títulos no mesmo intervalo. “Em atraso” soma os títulos vencidos antes do início do intervalo.
- Títulos com situação `5`, cancelada ou estornada são excluídos, seguindo o filtro da T02.
- Os cards de total/período e atraso abrem uma janela com os fornecedores que compõem cada número. O card de quantidade abre a mesma lista do período.
- A tabela sem filtro não fica mais na página principal; o painel de distribuição por status também foi retirado da página principal, conforme a instrução sobre mover a composição para detalhes e remover os blocos inferiores.

## Causa observada

Na tela aberta em 15/11, os cards mostravam traços porque a configuração visual da T04 não ligava seus novos títulos aos dados do snapshot. Ao mesmo tempo, a página desenhava todas as linhas disponíveis sem aplicar intervalo, incluindo registros históricos de 2021 e situações numéricas canceladas. Não havia seletor de datas.

## Alterações locais

- Incluído seletor personalizado “De/Até”, iniciado na data-base corrente e com fim na janela de 60 dias disponível.
- Ligados os três cards à lista de Contas a Pagar filtrada por vencimento.
- Valores negativos agora ficam em vermelho em todas as telas, incluindo os cards da T04.
- Corrigida a edição do período: mudar “Até” preserva o “De” já exibido; mudar “De” preserva “Até” quando a ordem continua válida. A mesma regra está aplicada na T03.
- Os detalhes usam exatamente as linhas e somas do período selecionado; o detalhe de atraso usa vencimentos anteriores ao início.
- A consulta detalhada do snapshot agora seleciona apenas `BLING / bling.conta_pagar`, associada à última carga normalizada, e exclui cancelados/estornados.
- Removidos da tela principal a tabela permanente de obrigações e a distribuição genérica por status; fornecedores ficam em “Ver detalhes”.
- Restaurados os dois alertas que devem permanecer na T04: “Contas a pagar vencendo hoje” e “Obrigações em atraso”. A remoção se limitava aos dois alertas de “Títulos com divergência de valor” e “Pagamentos parciais não permitidos”.

## Limites e validação

- O protótipo foi aberto em T04. O intervalo exibido é 15/11/2026 a 13/01/2027; nessa carga local, os cards mostram -R$ 538.158,66, 328 títulos e -R$ 14.484,18 em atraso. O detalhe do card de total abriu e apresentou fornecedores com vencimentos no mesmo intervalo. A soma do card executivo “A PAGAR” para 60 dias também é -R$ 538.158,66.
- A tela aberta anteriormente explicava o erro da imagem: os cards ainda estavam sem vínculo com os dados e a tabela fixa ignorava o período. A tela atual não exibe essa tabela fixa.
- Regressão adicionada em 22/11/2026: um fornecedor com vencimento em 25/11/2023 não pode aparecer nem compor total/detalhes quando o período selecionado é 17/11/2026 a 25/11/2026. O seletor De/Até deve ser a única faixa usada nos três cards e nos detalhes.
- Os valores calculados passam a depender das linhas detalhadas contidas no snapshot ativo. Se a fonte não disponibilizar a lista ou estiver indisponível, os cards continuam sem valor; não se substitui por números de exemplo.
- Validação executada: `npm test -- --reporter=dot` (7 arquivos, 88 testes aprovados, incluindo a cor vermelha para valores negativos); `npm run lint`; `npm run build`; `go test ./...`; `go vet ./...`.
- O protótipo mostra a última sincronização já existente, 15/11/2026 às 11:03. Não foi iniciada nova sincronização do Bling. Falta a aprovação visual da responsável e a conferência financeira no relatório de origem para homologar a T04.

## Auditoria do recorte “EM ATRASO NA DATA” — 21/11/2026

A leitura do código anterior confirmou que o card e o detalhe filtravam títulos em aberto por `vencimento < De`, incluindo qualquer título anterior ao intervalo. A regra foi esclarecida pela responsável em 22/11/2026: considerar apenas o intervalo De/Até. O registro abaixo supersede esse comportamento anterior.

## Correção confirmada do intervalo de atraso — 22/11/2026

A responsável escolheu “De e Até”: o card “EM ATRASO NA DATA” e seu detalhe incluem somente contas ainda abertas ou parcialmente pagas cujo vencimento esteja dentro do intervalo selecionado e já tenha passado na data atual. Títulos anteriores ao início do intervalo e vencimentos futuros são excluídos. O card e a janela compartilham a mesma lista e o mesmo total.

Implementação: `mockupDashboard.tsx` aplica `due_date >= De`, `due_date <= Até` e `due_date < hoje`. Teste de interface fixa a data de referência e verifica total, intervalo e fornecedores exibidos. Esta correção trata o recorte selecionado; não altera origem, status nem valor dos títulos.

## Auditoria da carga histórica antiga — 22/11/2026

Nova leitura do fluxo encontrou a causa de títulos de 2023 ocuparem a lista da T04: a consulta detalhada do snapshot tinha limite de 10.000 linhas e ordenava por vencimento ascendente. Títulos antigos ainda abertos podiam preencher esse limite antes dos vencimentos atuais. A T03 já priorizava vencimentos a partir da data corrente; a T04 não.

Correção aplicada em `internal/dashboard/stream.go`: antes do limite, a lista de Contas a Pagar prioriza vencimentos iguais ou posteriores à data atual de São Paulo, em ordem crescente, e só depois os vencimentos anteriores, dos mais recentes aos mais antigos. A T04 continua filtrando cards e detalhes pelo intervalo inclusivo `De`/`Até`, e títulos fora do período não são somados. A ordenação reduz o risco de os registros de 2023 ocuparem o limite e ocultarem o período atual.

Limite conhecido: a interface filtra um retrato limitado a 10.000 linhas; a ordenação protege o período corrente, mas uma consulta histórica arbitrária que ultrapasse esse limite exigirá uma consulta ao banco parametrizada por `De`/`Até`. Não afirmar que períodos históricos ilimitados foram cobertos por esta mudança.

## Reabertura e conferência do intervalo — 23/11/2026

A tela T04 foi recarregada com a implementação atual. O período inicial passa de hoje até o limite dos 60 dias disponíveis; o seletor De/Até substitui a faixa e filtra os cards e os detalhes pela data de vencimento. O teste `usa o período selecionado para os cards e abre as mesmas contas nos detalhes` inclui um título com vencimento em 2023 e confirma que ele não entra no período 17/11/2026–25/11/2026.

O teste garante o filtro da interface sobre o snapshot recebido e a ordenação do snapshot prioriza vencimentos atuais antes do limite de 10.000 linhas. A tela não trata títulos de 2023 como vencimentos atuais. Uma consulta de período histórico muito antigo ainda fica limitada às linhas presentes no snapshot; isso não altera o filtro De/Até da tela.
