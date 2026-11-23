# DRE — disponibilidade das fontes para a primeira execução

**Data da inspeção:** 21/11/2026  
**Objetivo:** iniciar a reconstrução da DRE na competência de setembro/2026 usando a DRE aprovada como referência, sem transformar valores ausentes em zero nem escolher entre arquivos conflitantes por suposição.

## Evidências locais consultadas

Foi consultada a cópia de leitura `C:\Users\Gisele\Documents\ChatGPT\Inteligência Financeira Majucau\outputs\bling-banco-base-20261122`, exportada do PostgreSQL local já usado pelo Majucau. Ela não cria outro banco e preserva IDs de origem, lote, `raw_record_id` e hash. O workbook mostra abas de Caixa e Bancos, conciliados, Contas a Pagar, Contas a Receber, formas de pagamento, cargas, saldos aprovados e recebimentos.

Estado registrado em `cargas.csv`:

| Fonte | Estado da última carga disponível | Efeito na DRE |
|---|---|---|
| Contas a Receber | `SUCCESS / NORMALIZED`, 15.650 registros | Disponível como cópia do snapshot, mas ainda precisa de competência, categoria e vínculo de origem para compor cada linha DRE. |
| Caixa e Bancos | `SUCCESS / NORMALIZED`, 33.421 registros | Disponível como cópia; movimento bancário não substitui título nem pode duplicar a baixa. |
| Caixa e Bancos conciliado | `SUCCESS / NORMALIZED`, 3.302 registros | Evidência de conciliação; não equivale a todos os lançamentos da DRE. |
| Contas a Pagar | última concluída `PARTIAL / NORMALIZED`, 10.363 registros e categorias incompletas; tentativa posterior `RUNNING`, 0 registros lidos | Não permite fechar classificação nem confirmar cobertura do período. |
| Formas de pagamento | `SUCCESS / NORMALIZED`, 53 registros | Dimensão auxiliar; não cobre categorias contábeis. |
| Recebimentos efetivos | 0 linhas na tabela `receipts` | Não há prova local importada de valor e data de liquidação efetiva. Título baixado sozinho não supre essa fonte. |
| Contas contábeis | últimas tentativas `FAILED`, 0 registros | Catálogo não foi carregado por essa rota. |

Na inspeção por competência desse mesmo CSV exportado, 14.778 das 15.650 linhas estavam sem `competence_date`; apenas 7 linhas tinham competência 09/2026. Havia 14.773 linhas com status `PAID`, mas nenhuma delas tinha `source_category_id` no snapshot. O pacote local `Setembro.zip` tem 1.474 títulos no relatório de recebidos (o segundo CSV é duplicata com total/linha vazia, descrito adiante), e a tabela `receipts` da cópia do banco continua sem linhas. As fontes podem ter escopos/status distintos, então isso não prova por si só quais registros faltam; prova que a cobertura da importação não foi reconciliada e não se deve usar o snapshot como receita completa de setembro. Para Contas a Pagar, a cópia tinha 271 linhas com competência em setembro, 266 com `source_category_id` e 5 sem categoria; a última carga concluída permanece parcial, portanto nem a contagem nem o total podem ser tratados como fechamento completo.

O arquivo de saldo registra checkpoints e conferências do Itaú, mas saldo de caixa não é uma linha substituta para receita, despesa, venda ou custo da DRE.

## Setembro de 2026: fontes localizadas e pendências

O pacote local `Setembro.zip` tem dois CSVs de recebimentos do Bling. A contagem bruta é 1.474 e 1.476 linhas; a comparação posterior, registrada abaixo, mostrou que o segundo contém os mesmos 1.474 títulos mais uma totalização e uma linha vazia. O CSV de Caixa e Bancos contém 106 linhas. Há também extrato OFX/Excel do Itaú e extratos de Mercado Pago, relatório de Contas a Pagar pagos, relatório de Contas a Receber atrasadas, recebimentos Appmax/Nuvem Pago, relatório de NF de saída, cartões e investimentos.

O inventário de setembro ainda registra:

- exportações de vendas com quantidades diferentes, sem reconciliação por pedido/item;
- nenhuma NF de entrada identificada no pacote `Setembro.zip`; o resumo encontrado no Drive diz que 417 NF-e de entrada de janeiro a outubro foram analisadas, mas não substitui os XMLs/linhas originais;
- nenhum PDF original da declaração PGDAS-D 09/2026 localizado na busca; a planilha preliminar do Drive informa RPA de setembro e DAS calculado na declaração, mas não comprova pagamento nem substitui o detalhamento original;
- relatório de estoque de setembro, mas sem a âncora de custo de 2026-01-09 (9 de janeiro de 2026);
- ficha técnica e ordens de produção que ainda precisam de vigência, data realizada e duplicidades conciliadas;
- relatório de Contas a Pagar em PDF ainda não extraído e reconciliado por documento.

Não foram somados relatórios de venda, recebimento, baixa e extrato entre si. Essa soma poderia contar a mesma operação mais de uma vez. Também não foi criada nenhuma execução financeira a partir desses arquivos.

## Consequência para a execução

Neste estado não existe cobertura suficiente para gerar uma DRE completa e confiável de setembro. A ausência de categoria, liquidação, nota fiscal, custo/estoque ou vínculo documental torna a linha correspondente indisponível ou bloqueia a publicação; não autoriza valor zero, cópia de setembro, uso do total da DRE de referência como entrada, nem um cálculo parcial apresentado como resultado final.

Há também lacunas verificadas no caminho de ingestão: o sincronizador normal de `GET /caixas` não passa IDs de categoria no filtro e o normalizador de caixa não grava `source_category_id` nem `tipo_lancamento`; embora o cliente de API já aceite `idsCategorias`, esse recurso ainda não alimenta as contribuições da DRE. No Contas a Receber, a leitura normal só busca detalhe para situações diferentes de 2 e 5; o parser da lista não conserva categoria e, por isso, títulos pagos podem ficar sem o ID exigido pelo mapa. A fotografia local confirma zero categorias entre 14.773 títulos `PAID`. Corrigir isso requer uma extração DRE explícita, com IDs de categoria e detalhes suficientes, preservando RAW e deduplicando por ID; mudar apenas a fórmula não resolve a origem ausente.

O código atual contém o mapa versionado de categorias, a aritmética da DRE, o resolvedor de DAS e a persistência/leitura da memória. Ainda não existe fluxo de aplicação que importe e reconcilie todas as fontes, componha cada contribuição de origem, invoque o cálculo completo e publique um único snapshot consumido por cards, tabela, gráfico e detalhes. A T06 atualmente consultada não tem execução persistida para setembro; seus traços indicam corretamente que não há valores salvos.

## Próximas ações comprováveis

1. Resolver a tentativa `contas.pagar` que ficou `RUNNING` e obter carga completa com todas as categorias necessárias; verificar o estado final no banco, não inferir sucesso pelo botão.
2. Localizar a extração correspondente de recebimentos na API/RAW e reconciliar cobertura/competência; não somar as duas exportações locais.
3. Obter/confirmar os XMLs ou linhas originais das NF-e de entrada, âncora de estoque/custo de 2026-01-09 (9 de janeiro de 2026) e declaração PGDAS-D 09/2026; separar o DAS da declaração do pagamento efetivo em Caixa e Bancos, ou registrar formalmente qual cálculo fica indisponível sem cada fonte.
4. Criar o fluxo DRE sobre as tabelas/RAW já existentes: selecionar competência, mapear categorias aprovadas, aplicar regras exatas, registrar inclusões e exclusões e persistir fontes + memória + linhas na mesma execução imutável.
5. Comparar setembro linha a linha com `Majucau_DRE_Setembro_2026_revisada.html`; só então apresentar números para conferência e repetir a execução para outro mês escolhido.

**Estado desta evidência:** auditoria de prontidão. Não é homologação, cálculo nem conclusão da DRE.

## Estado visual da T06 durante a retomada — 21/11/2026

A janela Majucau em execução foi inspecionada na competência setembro/2026. Os
quatro cards e todas as linhas da tabela estavam sem valor; a mensagem da tela
confirmava que não existe execução DRE salva para setembro. Gráfico/composição,
EBIT/EBITDA e cards CAPEX também estavam sem dados. Portanto, a T06 aberta não
está mostrando uma versão atualizada com os resultados do trabalho anterior.
Não cliquei em atualizar, não iniciei sincronização e não escrevi no banco
durante essa inspeção visual. O motivo técnico está comprovado pelo fluxo atual:
a T06 apenas consulta a memória persistida, e ainda não existe processo
conectado que importe as fontes, componha as contribuições e crie/publica uma
execução DRE. A janela continua em setembro, sem valores de outra competência.

## Conciliação adicional do CSV de recebimentos

Na revisão de 22/11/2026, os dois arquivos `Contas a Receber - recebidos (1).csv` e `(2).csv` foram comparados registro a registro, sem exibir nomes ou outros dados de clientes. O arquivo `(1)` contém 1.474 títulos. O `(2)` contém os mesmos 1.474 títulos, mais uma linha de totalização e uma linha vazia; portanto, não são dois lotes complementares e não se devem somar os arquivos. A linha de totalização do segundo arquivo repete o total recebido do primeiro. Para conciliação, considerar apenas os títulos identificáveis, validar o total contra o relatório original/API e preservar o arquivo bruto sem alterações.

Essa conclusão resolve somente a diferença de contagem desses dois CSVs. Ela não confirma que recebimentos sejam a fonte de receita bruta: o padrão mensal aprovado identifica vendas atendidas/realizadas e notas fiscais conforme a regra da DRE. Recebimento e liquidação são eventos de caixa e não podem ser somados às vendas como se fossem receitas adicionais.

## Novos controles encontrados no Drive — 21/11/2026

Uma busca adicional localizou `Majucau_Auditoria_Faturamento_2026_Jan-Set_Preliminar.xlsx` e `Majucau_Resumo_Compras_Producao_Estoque.pdf`. São documentos de auditoria/levantamento auxiliares, e não substituem os arquivos transacionais originais nem a matriz oficial da DRE.

- A planilha de faturamento identifica setembro como **preliminar**: XMLs válidos calculados em R$ 407.597,24; RPA do PGDAS-D em R$ 406.496,92; DAS calculado na declaração em R$ 45.898,52. A matriz oficial aprovada da DRE mantém receita bruta de R$ 432.799,67. A diferença entre a receita preliminar dos XMLs e a matriz é R$ 25.202,43. Não copiar nenhum desses números como entrada para forçar a matriz; a composição e o escopo precisam ser conciliados por documento.
- O PDF de compras/produção confirma a existência de 417 NF-e de entrada analisadas de janeiro a outubro e um relatório de posição financeira de estoque, mas descreve o estoque como classificação aproximada atual. Ele não fornece, no próprio resumo, a posição/custo histórico de 2026-01-09 (9 de janeiro de 2026) exigida como âncora pelo método do CMV.
- O CSV local `relatorio_15_11_2026 (4).csv` contém 120 linhas e colunas de saldo quantitativo anterior a 01/09, entradas, saídas e saldo em 30/09. Na conferência aritmética de quantidade, 26 linhas não fecham pela equação simples `saldo anterior + entradas − saídas = saldo final`; uma linha está sem descrição do produto. As colunas não apresentam um movimento separado que explique essas diferenças. O arquivo, portanto, não está reconciliado o bastante para servir de âncora quantitativa confiável e tampouco mostra, pelos cabeçalhos, o custo unitário/valor histórico do estoque em 2026-01-09. Investigar as diferenças com o relatório detalhado/original antes de calcular CMV.
- A linha de R$ 45.898,52 é o DAS calculado na declaração, não prova de pagamento. Pela regra aprovada, o pagamento em outubro é o que pode confirmar/substituir a estimativa da competência setembro; é necessário localizar o movimento pago original em Caixa e Bancos e preservar seu ID e data.

Esses achados atualizam o inventário de candidatos e explicam as lacunas; não constituem execução ou homologação da DRE. Referências: [auditoria preliminar de faturamento no Drive](https://docs.google.com/spreadsheets/d/12yWrjSyrfjBPPyYo0RiiYcHLx990cY6q/edit) e [levantamento de compras, produção e estoque no Drive](https://drive.google.com/file/d/1ygKjIWZhCepqTmqitHt1vd-PAljMVv5u/view).
