# Registro de decisão G0 — Majucau Financial Intelligence

- **Status:** aprovado pela responsável pelo produto
- **Data da proposta:** 2026-08-15
- **Efeito da aprovação:** autoriza a fundação técnica e somente os módulos não bloqueados; não equivale a declarar o aplicativo pronto para produção
- **Regra:** ausência de fonte oficial nunca será substituída por estimativa silenciosa

## Como aprovar

A aprovação deve registrar uma opção para D-001 a D-005. A resposta curta recomendada é:

> Aprovo o G0 com as recomendações D-001-A, D-002-A, D-003-A, D-004-A e D-005-A.

## D-001 — Classificação de recebíveis B2B no Bling

### Problema

A API pública do Bling não fornece um campo `business_type=B2B`. Sem regra determinística, o total futuro B2B não é reproduzível.

### D-001-A — Regra conservadora versionada (recomendada)

Aplicar em ordem:

1. override manual auditado por contato/título;
2. título reconciliado com pedido Nuvemshop/Nuvem Pago: `B2C_EXCLUDED_FROM_BLING_FUTURE`;
3. contato com CNPJ válido: `B2B`;
4. canal, categoria ou contato incluído em lista B2B aprovada: `B2B`;
5. demais: `UNCLASSIFIED`, fora do total confirmado e presentes em fila de revisão.

A reconciliação do item 2 só é automática quando houver identificador direto de origem. Sem ID direto, exigir igualdade exata de loja/conexão, número externo do pedido, hash do documento do cliente, moeda, valor bruto e data de emissão. Ausência, divergência ou mais de um candidato resulta em `UNCLASSIFIED`; não haverá matching probabilístico. Override manual exige motivo e auditoria.

**Consequência:** minimiza dupla contagem e falso B2B, mas exige revisão dos casos sem classificação.

### D-001-B — Classificar todo Bling como B2B

**Não recomendada.** É simples, porém pode incluir B2C do Bling e violar a regra de composição do handoff.

### Evidência para fechar

- aprovação da opção;
- fixtures cobrindo CNPJ, CPF, origem Nuvem, documento ausente, override, parcial e cancelamento;
- reconciliação com tolerância de R$ 0,01.

## D-002 — OAuth Nuvemshop no desktop Windows

### Problema

O callback loopback de aplicativo desktop não está comprovado na documentação pública consultada. Embutir client secret ou copiar tokens manualmente é inseguro.

### D-002-A — Relay HTTPS mínimo de autorização (recomendada)

- desktop cria `state`, sessão e segredo de pareamento aleatórios;
- navegador usa o redirect HTTPS registrado;
- relay recebe somente `code/state`;
- desktop lê o código uma única vez dentro de cinco minutos;
- worker local troca o código por token usando o secret protegido por DPAPI;
- relay não recebe client secret, access token nem dados financeiros;
- replay, expiração, cancelamento e exclusão de sessão são testados;
- PKCE será usado se o endpoint oficial aceitar. Se não aceitar, D-002-A permanece bloqueada até existir threat model específico e uma decisão separada `D-002-RISK` aceitando que o fluxo não é equivalente a um cliente nativo protegido por PKCE.

**Consequência:** conexão simples para o usuário, mas cria um componente HTTPS mínimo que precisa ser publicado, monitorado e registrado no provedor.

### D-002-B — Adiar Nuvemshop até callback loopback oficial

**Segura, porém bloqueia B2C e a experiência de conexão.**

### Evidência para fechar

- aplicativo real cadastrado;
- redirect exato aceito;
- confirmação/homologação do provedor;
- teste ponta a ponta e teste adversarial de replay.
- confirmação de PKCE; se ausente, threat model e aceite explícito `D-002-RISK` com mitigação, prazo e responsável.

## D-003 — Fórmula do Valor Máximo para Aplicação

### Contexto original e atualização

Na aprovação do G0, em 2026-08-16, a planilha referenciada pelo handoff não havia sido fornecida. Por isso, D-003-A foi aprovada como fórmula própria do Majucau, sem alegar equivalência com a referência.

Em 2026-10-04, Gisele forneceu `Calculadora_Aplicacao_Lucro_Liquido_Profissional.xlsm` e pediu que a parte de segurança considerasse o fluxo de caixa. A planilha foi recebida e analisada; o mapeamento está em `docs/evidence/APPLICATION-RULE-D003A-2026-09-20.md`. Em 2026-10-12, o arquivo reenviado foi confirmado como idêntico em bytes ao original (SHA-256 `33d3aa26aad47563e315461a32b1fcf199bc28999090e1188bf71ec66e3d14a2`). A comparação estrutural das fórmulas foi concluída; a equivalência financeira e a ligação às fontes reais permanecem pendentes. D-003-A continua vigente, sem alteração do valor máximo.

Em 2026-10-10, Gisele esclareceu que recebimentos da Nuvemshop não são uma regra aprovada para a calculadora. A fórmula ativa deve usar o fluxo consolidado já aprovado; não somar recebimentos da Nuvemshop separadamente por causa de uma linha da planilha.

Em 2026-10-11, Gisele reiterou que a calculadora deve preservar a estrutura da planilha que enviou. Não acrescentar uma soma de recebimentos da Nuvemshop nem trocar a estrutura por outra proposta. A planilha serve de referência para mapear campos e fluxo; qualquer diferença entre ela e uma regra já aprovada (por exemplo, a DRE própria do Majucau) precisa ser identificada antes da implementação. A revisão de 2026-10-12 confirmou que a cópia ainda contém uma instrução para usar o resultado da DRE do Bling e uma soma separada de recebimentos da Nuvemshop; esses trechos são divergências da referência antiga, não regras aprovadas do Majucau. A comparação estrutural está concluída; conciliação com dados reais e exemplos reproduzíveis continuam pendentes. Esta confirmação não altera fórmulas financeiras nem a estrutura aprovada da tela.

### D-003-A — Aprovar fórmula Majucau v1 como novo oráculo (recomendada)

```text
eligible_accumulated_profit = lucro líquido acumulado elegível até M-2
available_profit = max(0, eligible_accumulated_profit - already_invested)
worst_week_cash = menor closing_balance diário encontrado em D0..D+60
financial_limit = max(0, worst_week_cash - minimum_reserve)
maximum_investment = max(0, min(available_profit, financial_limit))
```

Somente recebimentos com fonte oficial e data válida participam. O cálculo usa BRL, decimal exato e `ROUND_HALF_UP` em duas casas apenas na fronteira de apresentação/reconciliação.

**Consequência:** criou uma regra auditável, sem alegar equivalência financeira com uma planilha cuja estrutura já foi conferida, mas cujos campos ainda não foram conciliados com dados reais.

### D-003-B — Aguardar a planilha original

**Consequência:** era a opção antes da entrega da planilha. A referência foi recebida em 2026-10-04 e sua comparação estrutural foi concluída em 2026-10-12; a conciliação com dados reais permanece pendente e não suspende D-003-A.

### Evidência para fechar

- reconciliar com dados reais os componentes mapeados para o fluxo consolidado, sem somar recebimentos da Nuvemshop separadamente; confirmar os 61 fechamentos diários e o corte temporal;
- casos dourados incluindo limite negativo, lucro insuficiente, pior saldo, reserva e recebimento sem fonte oficial;
- diferença máxima de R$ 0,01.

### D-003-C — Reserva sugerida apenas para consulta

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-10 (America/Sao_Paulo).
- Manter a reserva mínima vigente de R$ 50.000 e D-003-A como cálculo do valor máximo para aplicar.
- Exibir separadamente uma sugestão de reserva para hoje: `reserva_sugerida_hoje = R$ 50.000 + MAX(0; caixa_projetado_D0 - menor_saldo_diario_projetado_D0_D60)`.
- Exemplo: se o caixa projetado em D0 for R$ 100.000 e o menor saldo previsto for R$ 70.000, a queda prevista é R$ 30.000 e a sugestão para hoje é R$ 80.000; assim, o menor saldo previsto ainda preserva R$ 50.000.
- A sugestão é informativa. Não substitui a reserva mínima de R$ 50.000, não altera o valor máximo de D-003-A e não executa aplicação ou transferência.
- A entrada deve vir do fluxo de caixa consolidado, sem adicionar recebimentos da Nuvemshop como fonte separada. Se faltar dado comprovado, não inventar o valor.

### Decisão posterior aprovada — Compras somente para consulta

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-10 (America/Sao_Paulo).
- A tela T11 serve somente para mostrar dados. Não exportar ou baixar arquivos, nem gerar, alterar ou enviar pedidos ao Bling.
- Esta decisão substitui qualquer permissão anterior de exportar recomendações na tela de Compras.
- A imagem histórica T11 ainda exibe “Gerar pedidos”. Isso não autoriza essa ação. A função fica proibida; qualquer mudança na aparência ou no texto desse elemento depende de aprovação visual explícita, pois as telas aprovadas não devem ser alteradas por inferência.

### Confirmação visual posterior — botão “Gerar pedidos” desativado

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-11 (America/Sao_Paulo).
- Manter o botão “Gerar pedidos” no mesmo lugar da tela T11 e desativado.
- Essa confirmação autoriza somente preservar essa apresentação. Não autoriza adicionar uma ação, exportação, download ou operação no Bling.
- No código conferido em 2026-10-11, o botão já está com `disabled` e não possui handler; por isso, nenhuma alteração de tela ou código foi necessária.

## D-004 — Fonte financeira do Nuvem Pago

### Problema

A documentação pública localizada não comprova API de ledger do lojista com taxa efetiva, líquido, agenda e data prevista de repasse. Pedidos Nuvemshop não provam esses campos.

### D-004-A — Diferir B2C confirmado e manter adapter oficial (recomendada)

- construir contrato do adapter e painel de integração;
- importar pedidos Nuvemshop apenas como operacionais/provisórios;
- mostrar o módulo financeiro Nuvem Pago como `UNAVAILABLE` ou `PARTIALLY_AVAILABLE`;
- não calcular silenciosamente taxa, líquido ou data prevista;
- aceitar futuramente API privada oficial ou arquivo exportado oficialmente, após contract tests;
- manter G2/G3/G7 bloqueados para qualquer release que prometa B2C confirmado.

**Consequência:** permite avançar fundação, Bling, UX, segurança e operação sem fabricar verdade financeira. O objetivo completo continua aberto.

### D-004-B — Retirar B2C confirmado do release inicial

**Consequência:** permite um release de escopo reduzido, mas altera explicitamente o handoff e não conclui o objetivo integral.

### Evidência para fechar o objetivo integral

- documentação/contrato oficial ou exportação oficial real;
- payload/arquivo sanitizado;
- bruto, taxa, líquido, parcela e data esperada;
- reconciliação com tolerância de R$ 0,01.

## D-005 — Defaults financeiros e operacionais

### D-005-A — Aprovar o pacote de defaults (recomendada)

- moeda única do MVP: BRL;
- timezone de negócio: `America/Sao_Paulo`; instantes técnicos em UTC;
- dinheiro: `numeric(19,4)`/decimal exato, nunca `float`;
- arredondamento: `ROUND_HALF_UP`, duas casas somente na fronteira da regra;
- relatórios de data de negócio: início e fim inclusivos;
- aging mutuamente exclusivo: vencido, hoje, 1–7, 8–15, 16–30, 31–45 e 46–60 dias; usar somente saldo aberto, excluindo cancelados/estornados;
- intervalos técnicos: `[início, fim)`;
- sincronização padrão: 15 minutos (proposta inicial, substituída para a rotina automática pela decisão posterior de atualização diária às 09:30 em `America/Sao_Paulo`; ver “Requisito operacional — atualização diária às 09:30” abaixo);
- `STALE`: duas execuções perdidas ou 30 minutos sem sucesso;
- pagamento parcial preserva saldo/alocação;
- estorno, chargeback e cancelamento geram evento compensatório, sem apagar o fato anterior;
- folha: CSV UTF-8 delimitado por `;`, conforme o dicionário de dados;
- RAW append-only para operação, com exceção exclusiva de redação LGPD autorizada e auditável.

### D-005-B — Fornecer defaults alternativos

Qualquer mudança deve informar moeda, timezone, escala, arredondamento, frequência, limiar de stale, política de eventos compensatórios, folha e tratamento LGPD.

## Matriz de autorização após a decisão

| Decisão | Fundação | Bling | Nuvemshop operacional | B2C financeiro | Aplicação | Produção integral |
|---|---:|---:|---:|---:|---:|---:|
| D-001-A | libera | libera após fixtures | não afeta | reduz dupla contagem | não afeta | necessária |
| D-002-A | libera contrato | não afeta | condicionada ao provedor | condicionada | não afeta | necessária |
| D-003-A | libera contrato | não afeta | não afeta | não afeta | libera após casos dourados | necessária |
| D-004-A | libera | libera | libera provisório | mantém bloqueado | exclui B2C sem fonte | integral continua bloqueada |
| D-005-A | libera | libera implementação | libera implementação | não supre fonte | libera regra técnica | necessária |

## Registro de aprovação

| Campo | Valor |
|---|---|
| Responsável | Gisele |
| Data/hora | 2026-08-16, America/Sao_Paulo |
| D-001 | D-001-A — regra conservadora versionada |
| D-002 | D-002-A — relay HTTPS mínimo, condicionado à homologação e ao tratamento de PKCE |
| D-003 | D-003-A — fórmula Majucau v1 como novo oráculo |
| D-004 | D-004-A — B2C confirmado diferido; adapter oficial mantido |
| D-005 | D-005-A — defaults financeiros e operacionais aprovados |
| Observações | Aprovação explícita recebida no task Codex. Libera G1 e módulos não bloqueados; não libera B2C confirmado nem produção integral sem as evidências externas. |

## Decisão posterior aprovada — importação parcial atômica

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-02 (America/Sao_Paulo).
- Linhas que falham na validação são contadas em `records_failed`; as linhas válidas do mesmo arquivo são persistidas e o lote termina como `PARTIAL`.
- A persistência das linhas válidas e a finalização da auditoria do lote pertencem à mesma transação PostgreSQL. Falha técnica ou cancelamento durante a gravação reverte todas as escritas dessa transação.
- Esta decisão trata importação de arquivos com erros de validação por linha. Ela não define a contagem de páginas RAW da API Bling nem o filtro/cursor incremental dos endpoints, que continuam pendentes de confirmação.

## Decisão técnica posterior aprovada — compatibilidade e formato dos backups

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-03 (America/Sao_Paulo).
- Preservar leitura/restauração dos pacotes V1 existentes e gravar novos pacotes como V2 em blocos autenticados.
- A implementação mantém V1 no AES-GCM legado e usa Streaming AEAD AES-256-GCM-HKDF do Tink no V2, com segmentos de 1 MiB. Temporários de plaintext exigem DACL privada e nenhuma restauração pode usar plaintext antes da autenticação completa.
- Esta decisão aprova formato/compatibilidade criptográfica; não altera telas aprovadas, regras financeiras ou regras de negócio.
- A prova dedicada de compatibilidade V1 passou na CI Windows `37103530380`: ela restaura fixture no formato legado em blocos maiores que 64 KiB e rejeita tag adulterada antes de parar o worker. A validação de restauração em VM Windows 10/11 limpa permanece gate operacional.

## Decisão operacional validada — integridade do Evergreen WebView2

- A CI 37100892358 recebeu pela URL oficial um bootstrapper com SHA-256 diferente do valor conhecido fixado no repositório. O build foi interrompido e rejeitou o arquivo; o hash novo, isoladamente, não foi tratado como prova de autenticidade.
- Como o Bootstrapper Evergreen é distribuído por link programático e pode ser atualizado pela Microsoft ([documentação oficial](https://learn.microsoft.com/microsoft-edge/webview2/concepts/distribution?form=MT00J1)), a preparação mantém o hash conhecido e exige, para qualquer download, Authenticode `Valid`, nome simples do signatário exatamente `Microsoft Corporation` e EKU de assinatura de código `1.3.6.1.5.5.7.3.3`.
- Na CI 37101826025, o novo hash `AA38A8CFCE6179B87181609B1C730A29EAF26138FC833AF5759E67576770F3A3` foi aceito após a assinatura passar por esses controles; thumbprint do certificado: `4028CAD637509D4744B17EC5B42AED8D7A31E6AF`. O instalador NSIS e o smoke de instalar/desinstalar passaram.
- Divergência de hash só prossegue após essa validação de assinatura; assinaturas ausentes, inválidas ou de outro signatário removem o temporário e bloqueiam o build.
- Este controle afeta apenas a cadeia de build/empacotamento; não altera telas aprovadas nem regras de negócio.

## Decisão posterior aprovada — cards EBIT e EBITDA na página T6

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-04 (America/Sao_Paulo).
- Na faixa inferior da página T6, substituir visualmente o card `UNMAPPED` por dois cards: EBIT/LAJIR e EBITDA/LAJIDA. O alerta de lançamentos `UNMAPPED` continua visível na área de alertas e as pendências continuam existindo.
- Preservar todas as linhas, classificações, critérios de reconhecimento e totais já aprovados para a DRE; os cards não criam lançamentos nem alteram o resultado líquido.
- Cálculo dos indicadores com componentes contabilizados e conciliados da própria DRE:
  - EBIT/LAJIR = lucro líquido + tributos sobre o lucro + despesas financeiras − receitas financeiras.
  - EBITDA/LAJIDA = EBIT + depreciação + amortização + exaustão.
- Referência metodológica: [Resolução CVM 156](https://conteudo.cvm.gov.br/legislacao/resolucoes/resol156.html). Quando faltar qualquer componente ou reconciliação, mostrar o traço (—) e “Sem dados confirmados”; não usar zero nem valores ilustrativos.
- A decisão aprova a apresentação em cards e a metodologia derivada; não aprova EBITDA ajustado nem mudanças nas regras contábeis da DRE.

### Complemento aprovado — regra de cálculo dos cards EBIT/EBITDA

- **Aprovado por:** Gisele, nesta conversa Codex, em 2026-10-04 (America/Sao_Paulo).
- Seguir o exemplo fornecido pela responsável: **EBITDA é o resultado antes de descontar a depreciação; EBIT é o EBITDA depois de descontar a depreciação do período**.
- A regra de cálculo e a explicação simples devem refletir essa relação. Os cards são apenas para consulta; a tabela e as linhas aprovadas da DRE permanecem inalteradas.
- Esta confirmação aprova a relação entre os indicadores, mas não define o mapeamento de todas as contas ou a origem/competência da depreciação. Os valores reais dependem desse mapeamento e da conciliação; até lá, os cards mostram `—` e “Sem dados confirmados”. Não presumir outros componentes ou ajustes.
- Esta orientação posterior substitui as fórmulas detalhadas registradas acima para os cards. Amortização, exaustão e ajustes não serão somados aos indicadores sem validação e aprovação específicas.

## Decisão posterior aprovada — consulta dos relatórios

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-04 (America/Sao_Paulo).
- Na versão inicial, os relatórios serão consultados somente nas telas do Majucau.
- PDF e Excel ficam fora do escopo até nova aprovação.
- O conteúdo detalhado de cada consulta continua pendente de validação.

### Decisão posterior aprovada — exportação Excel T13–T15

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-11 (America/Sao_Paulo).
- Nas telas T13 (Lançamentos e Pendências), T14 (Alertas) e T15 (Importações e Integrações), o botão **Exportar** deve gerar um arquivo Excel com as linhas da tabela e a data exibida na tela.
- Esta decisão especifica o formato e o conteúdo básico dessas três exportações; não autoriza mudar as telas aprovadas nem regras de negócio. Filtros, recorte/paginação, consultas de detalhe e outros dados que não foram definidos continuam pendentes de especificação antes da implementação.
- T02–T07 não estão incluídas nesta aprovação e T11 Compras permanece somente para consulta, sem exportação ou download.

## Diretriz aprovada — ordem das consultas pelo painel executivo

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-04 (America/Sao_Paulo).
- Organizar o detalhamento das consultas na mesma ordem visual da tela aprovada “Visão Executiva”: cards do topo, área central, cards inferiores e alertas.
- Essa ordem serve para planejar e detalhar as consultas existentes. Não autoriza criar telas novas nem mudar fórmulas, cálculos ou regras de negócio.
- A DRE continua em sua tela própria como resultado consolidado conforme as regras aprovadas; os cards EBIT/EBITDA permanecem no lugar de UNMAPPED, com o alerta de pendências visível.
- **Reforço aprovado por Gisele em 2026-10-31:** T01 deve refletir os resultados das telas de origem, com os mesmos filtros, cálculos e estados. Se um resultado necessário estiver ausente na tela correspondente, o Majucau deve sinalizar a responsável e manter o dado pendente/indisponível; não deve buscar esse dado diretamente no Bling sem autorização explícita para aquele caso.

## Decisão posterior aprovada — DRE própria do Majucau

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-04 (America/Sao_Paulo).
- O Majucau calculará sua própria DRE usando regras contábeis aprovadas; não copiará a DRE pronta do Bling como resultado final.
- Dados de origem do Bling poderão alimentar o cálculo e servir para comparação, preservando origem, período e diferenças explicáveis.
- A tabela e as linhas da DRE já aprovadas permanecem como estão, inclusive os cards EBIT/EBITDA no lugar do card inferior UNMAPPED. Os cards CAPEX aprovados abaixo são informativos e ficam fora da tabela/lucro.
- **Pendente:** concluir a validação contábil da política por conta/operação, escolher critérios operacionais (por exemplo, valoração do estoque e rateio de custos), mapear cada lançamento às linhas existentes e confirmar os dados de origem. Os princípios recebidos em 2026-10-04 estão em `docs/DRE-ACCOUNTING-POLICY-v1.md`. Até as dependências serem resolvidas, os valores afetados ficam indisponíveis; nenhuma classificação ou fórmula será inventada.

### Regra operacional aprovada — estimativa temporária de tributos na DRE

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-11-21 (America/Sao_Paulo).
- Enquanto o valor real da competência não constar como pago na origem, mostrar uma estimativa calculada pelo método semanal documentado no código de referência e descrito em `docs/source/Manual_DRE_Intelligence_Majucau_Dev.md`, seção 6.2.
- Quando o pagamento real da competência constar na origem, ele substitui a estimativa daquela competência. Não somar estimativa e realizado nem reaproveitar o estimado como realizado. Para o DAS que o código de referência lê em Caixa e Bancos, seguir a regra específica `competência = mês(data_lancamento) - 1`, mesmo quando o campo `competencia` do movimento representa o mês do pagamento. Não generalizar esse mapeamento para outros tributos/fontes.
- A tela e a memória devem identificar claramente “Estimado” ou “Pago/real”, a competência, as fontes/IDs usados, taxa histórica ou fallback de 8,5%, receita-base semanal, fórmula, arredondamentos e o valor final. Parcelamentos devem aparecer como registros separados e não podem compor a taxa-base; sua participação no realizado deve seguir a origem e ficar demonstrada.
- Essa decisão permite uma estimativa transparente e provisória até o pagamento real; não a declara apuração fiscal oficial nem substitui a validação contábil/tributária. Fonte ausente não vira zero, 8,5% não mascara falta de base e valores sem suporte permanecem indisponíveis.
- **Limite de execução:** esta aprovação de regra não significa que o cálculo esteja implementado ou ligado à origem. O gate para publicar valores depende do adaptador DRE, dados reais da competência, memória auditável e caso dourado de setembro, conforme o handoff `docs/evidence/DRE-IMPLEMENTATION-AND-HANDOFF-2026-11-21.md`.

### Decisão operacional — excluir temporariamente o SKU 97001 da âncora de CMV

- **Determinado por:** Gisele, nesta conversa Codex, em 2026-11-22 (America/Sao_Paulo): não conhece o produto “AMOSTRA 70% CACAU” e pediu para deixá-lo fora enquanto questiona a origem.
- O registro do relatório `Visão Financeira do Estoque`, posição de 09/01/2026, SKU `97001`, deve ficar preservado como evidência de origem, mas excluído dos valores de âncora e dos cálculos de CMV/CMP enquanto a responsável não confirmar seu tratamento.
- Exclusão não significa valor zero nem baixa do produto. A quantidade/custo correspondente fica pendente e a cobertura de CMV e os resultados dependentes não podem ser declarados completos ou conciliados.
- A extração e o relatório estão documentados em `docs/evidence/DRE-BLING-STOCK-ANCHOR-2026-01-09.md`; a fonte foi o relatório do Bling “Visão Financeira do Estoque”, com valorização “Custo médio”.

### Complemento — fidelidade à referência e uma única versão para todos os acessos

- **Confirmado por:** Gisele nesta conversa, em 2026-11-21.
- A DRE Majucau deve reproduzir as regras da DRE de referência já enviada; não substituir fonte, calendário, competência, fórmula ou arredondamento por interpretação própria.
- Cards, tabela, gráfico e detalhes devem ser lidos do mesmo snapshot imutável, calculado uma vez para a competência e versão de regra escolhidas. Não calcular o mesmo indicador de novo em cada tela ou em cada computador.
- O protótipo usa PostgreSQL local no PC da Gisele. Para acesso independente em vários dispositivos, usar o serviço autenticado e banco PostgreSQL privado central aprovados no ADR-002. O Drive pode guardar arquivos de entrada e backups versionados; não deve conter o diretório ativo do banco PostgreSQL sincronizado como se fosse banco multiusuário.
- A regra DAS foi conferida no repositório privado `FinanceiroMajucau/Majucau`, commit `421651ff3ef8ff17b9ce02b7fbb02ff6072a5de3`. O espelho e o status de implementação estão em `docs/evidence/DRE-RULE-FIDELITY-AND-SHARED-SNAPSHOT-2026-11-21.md` e seção 6.2 do manual. O núcleo do cálculo e o armazenamento da memória foram iniciados; não há ainda adapter de fontes/snapshot real, comparação de setembro, valores iguais validados, nem homologação da T06.

## Complemento de regra contábil — estoque, produção e CPV/CMV

- **Recebido de:** Gisele, nesta conversa Codex, em 2026-10-04 (America/Sao_Paulo). Referência detalhada: `docs/DRE-ACCOUNTING-POLICY-v1.md`.
- Princípio de produto aceito: compra de matéria-prima e embalagem não vira automaticamente despesa nem CPV/CMV. O custo permanece no estoque enquanto estiver em matéria-prima, produto em processo ou produto acabado; a parcela correspondente ao produto efetivamente vendido é reconhecida na DRE.
- Custos de transformação podem incluir matéria-prima, mão de obra direta e custos indiretos de produção apropriáveis, com alocação sistemática e capacidade normal. Desperdício anormal, ociosidade não alocável e gastos que não contribuam para trazer o estoque à condição/localização atuais não podem ser capitalizados para aumentar artificialmente estoque e lucro.
- Aquisição de máquina/equipamento deve passar pela avaliação de reconhecimento como imobilizado. Depreciação de equipamento de produção pode integrar o custo do estoque, conforme o uso e a alocação aplicável; equipamento administrativo segue sua natureza administrativa. Compra de ativo não é despesa automática do mês.
- Tributos recuperáveis só ficam fora do custo quando a recuperabilidade estiver comprovada para a empresa, operação, tributo, localidade e período. O sistema não presume crédito tributário.
- Permanecem obrigatórios: competência, distinção entre resultado e caixa, documento/fato econômico de origem e rastreabilidade até a fonte. Recebimentos, pagamentos e saldo bancário, isoladamente, não determinam receita, despesa ou lucro.
- Este complemento preserva as linhas e o desenho já aprovados da DRE e os cards EBIT/EBITDA aprovados. Ele não aprova uma nova tela, uma nova linha ou cálculo de CPV sem os dados necessários.
- **Ainda pendente de validação contábil específica:** método de valoração do estoque e consistência por natureza/uso; capacidade normal e critério de rateio dos custos indiretos; regras para perdas e armazenamento; regime tributário e créditos por operação; critérios e cadastros do imobilizado; plano de contas e mapeamento de contas/eventos às linhas da DRE.
- **Dependência de dados:** posição e movimentação de matérias-primas, produtos em processo e acabados; consumo e produção por produto; vendas/devoluções; mão de obra e custos fabris; notas de entrada e tributos; cadastro/depreciação do imobilizado; plano de contas e balancete. Se uma fonte não fornecer o dado necessário, o componente afetado permanece indisponível, sem estimativa ou substituição por caixa.
- Base normativa consultada: [CPC 16 (R1) — Estoques](https://www.cpc.org.br/Arquivos/Documentos/243_CPC_16_R1_rev%2012.pdf), [CPC 27 — Ativo Imobilizado](https://www.cpc.org.br/Arquivos/Documentos/316_CPC_27_rev%2014.pdf) e [CFC — Tributos Recuperáveis](https://cfc.org.br/tecnica/perguntas-frequentes/4066-2/). A aplicação tributária depende dos fatos concretos da empresa e deve ser validada com a contabilidade.

## Decisão posterior aprovada — retirada da tela independente T05

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-31 (America/Sao_Paulo).
- A tela independente **T05 — Conciliação** foi retirada do protótipo e da versão 1 por não haver necessidade de uma página separada.
- Remover a página, sua configuração e seu item de navegação. Não criar página substituta nem mover seus cards/tabelas para as demais telas.
- Permanecem as regras internas de correspondência por evidência, prevenção de duplicidade, estados pendentes/ambíguos/divergentes e vínculo à origem. Elas continuam necessárias para a confiabilidade dos valores e resultados das telas ativas; a retirada de T05 não autoriza alterar essas regras ou os cards aprovados de T01–T04 e T06–T17.
- T01 continua agregando apenas resultados de telas de origem ativas, sem consulta paralela direta ao Bling. Se faltar uma fonte, o resultado permanece pendente/indisponível e a responsável é sinalizada.
- A imagem original T5 permanece arquivada apenas como histórico da referência. O backlog BK-055 passa a registrar a retirada de escopo, e não a construção da tela.
- **Implementação complementar em 2026-11-01:** Gisele pediu nova atualização do protótipo porque ainda parecia mostrar a tela T05. A verificação encontrou um alerta residual “Conciliação pendente” na Visão Executiva; ele foi removido junto com a referência à tela antiga. Os outros cards aprovados, os estados internos de conciliação e o card aprovado dentro de Contas a Receber foram preservados.
- Evidência de implementação e documentação: `docs/evidence/T05-RETIREMENT-2026-10-31.md`.

## Decisão posterior aprovada — ações indisponíveis no protótipo

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-11-01 (America/Sao_Paulo).
- Remover o botão `Exportar` de todas as telas do protótipo. Nesta etapa, nenhum relatório será exportado ou baixado pela interface.
- Na T11 — Compras, remover por completo o botão `Gerar pedidos`; a tela permanece somente para consulta e não cria, altera ou envia pedidos.
- Esta decisão substitui, para a interface do protótipo e a etapa de finalização em andamento, as aprovações visuais anteriores que mantinham esses botões ou definiam exportação Excel em T13–T15. As informações e dados das telas, seus cards, layout aprovado e regras financeiras permanecem inalterados, exceto pelo espaço dos botões removidos.
- A capacidade futura de exportar relatórios/backup para Diretores fica adiada até depois da finalização do que foi solicitado. Não reativar controles nem disponibilizar arquivos antes dessa etapa.
- O helper interno de XLSX e permissões persistidas podem permanecer sem rota exposta; não representam exportação disponível no protótipo. Qualquer ativação deverá respeitar a decisão de fase e o controle de acesso já aprovado.

## Decisão posterior aprovada — dois cards informativos de CAPEX na T6

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-04 (America/Sao_Paulo).
- Incluir na página T6 dois cards separados da tabela e do lucro: `CAPEX PAGO NO MÊS` e `CAPEX ACUMULADO`.
- `CAPEX PAGO NO MÊS` mostra pagamentos no mês/período exibido que estejam vinculados a uma aquisição de ativo classificada como CAPEX. É uma saída de caixa informativa; pagamento genérico a fornecedor não basta para classificá-lo.
- `CAPEX ACUMULADO` representa investimentos em ativos reconhecidos como CAPEX desde o início do histórico confiável disponível. A usuária confirmou o acumulado desde o início, não somente o período selecionado.
- **Início do histórico aprovado:** `01/01/2026`, conforme início do relatório geral de Contas a Pagar e aprovação de Gisele em 2026-10-26. Esta data define o período mínimo de consulta do card, mas não confirma quais lançamentos são CAPEX nem substitui a conciliação de categorias, datas e valores por lançamento.
- Nenhum dos dois cards entra no lucro da DRE. A depreciação segue sua regra contábil própria e não é substituída pelo CAPEX.
- Reduzir as dimensões da faixa inferior para acomodar os cards, mantendo linhas da DRE e alerta `UNMAPPED` como aprovados.
- A usuária confirmou que os relatórios existentes informam CAPEX. O painel ainda não recebe esses valores: o snapshot atual consulta recebíveis, recebimentos, contas a pagar e pagamentos, sem campos de CAPEX. A pendência é integrar ao snapshot os dados já informados nos relatórios e conferir o período; até a integração, mostrar `—`. Não reconstruir o CAPEX com pagamentos genéricos nem estimar por extratos bancários.

## Decisão posterior aprovada — perfis de acesso da versão 1

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-11 (America/Sao_Paulo).
- O perfil da pessoa responsável pelo Financeiro será `ADMIN`.
- Diretores poderão consultar dados, sincronizar integrações e exportar backups e relatórios.
- Os perfis `ACCOUNTING` e `VIEWER` ficam fora da versão 1.
- Esta decisão define os perfis e capacidades funcionais da versão 1. A implementação ainda precisa aplicar as permissões no worker e alinhar a criação/provisionamento de usuários; até isso ser validado, os cadastros atuais não comprovam que o acesso esteja protegido por perfil.
- A decisão não altera telas aprovadas nem regras financeiras.

## Decisão de identidade da hospedagem — conta compartilhada para Diretores

- **Recebido de:** Gisele, nesta conversa Codex, em 2026-10-11 (America/Sao_Paulo).
- O login será próprio do Majucau. `financeiro@majucau.com.br` foi informado para o perfil `ADMIN`; `contato@majucau.com.br`, para os Diretores.
- Após ser informada de que uma conta compartilhada não distingue qual diretor fez cada ação, Gisele confirmou que os Diretores usarão uma única conta `contato@majucau.com.br`.
- Esta decisão posterior substitui, somente para o perfil `DIRECTOR`, a exigência de identidade individual registrada originalmente na ADR-002. A auditoria identificará a conta compartilhada e a ação, mas não a pessoa física que a executou.
- A conta terá somente as capacidades aprovadas para Diretores: consulta, sincronização e exportação de backups e relatórios. A decisão não autoriza outras permissões.
- Em 2026-10-11, Gisele confirmou que Diretores também podem importar manualmente arquivos CSV do Bling e da Nuvem Pago como parte da sincronização (`INTEGRATION_SYNC`). Isso autoriza importar esses arquivos no fluxo de sincronização; não autoriza configurar credenciais nem administrar integrações.
- MFA, sessão, recuperação, provisionamento e aplicação efetiva das permissões no serviço/worker continuam pendentes; a conta não deve ser provisionada antes de esses controles serem definidos e validados.
- Este registro não altera telas, capacidades já aprovadas nem regras financeiras.

## Requisito operacional — atualização diária às 09:30

- **Recebido de:** Gisele, nesta conversa Codex, em 2026-10-11 (America/Sao_Paulo).
- A atualização automática dos dados deve ocorrer diariamente às 09:30, dando tempo para que os arquivos externos sejam colocados nas pastas antes do processamento.
- **Complemento aprovado por:** Gisele, nesta conversa Codex, em 2026-10-12 (America/Sao_Paulo): 09:30 significa o fuso `America/Sao_Paulo` (horário de Brasília).
- **Comportamento aprovado por:** Gisele, nesta conversa Codex, em 2026-10-12 (America/Sao_Paulo): processar as fontes recebidas; marcar as fontes ausentes como pendentes. Preservar o último dado válido e nunca apresentá-lo como se fosse atual.
- O resultado do ciclo deve refletir conclusão parcial se alguma fonte estiver pendente; uma fonte ausente não equivale a zero nem invalida gravações concluídas atomicamente pelas outras fontes.
- **Filtro de coleta aprovado por:** Gisele, nesta conversa Codex, em 2026-10-12 (America/Sao_Paulo): buscar alterações desde a execução anterior e os próximos 60 dias. O worker deve usar o último checkpoint confirmado em commit, para que uma falha não avance a janela e não pule alterações.
- A interpretação técnica desejada é coletar alterações desde o último checkpoint confirmado e manter atualizadas as contas com vencimento nos próximos 60 dias. Isso é uma janela de coleta; não muda o corte D-1 da análise normal nem outras regras financeiras. A OpenAPI atual confirma os filtros de vencimento, recebimento e pagamento aprovados abaixo, mas não documenta um filtro geral de alteração nem um marcador explícito de última página para essas duas listas. Portanto, a cobertura de todas as alterações e o término completo da paginação ainda precisam de uma estratégia segura e homologação da resposta real; não ativar a rotina automática por suposição. Evidência: `docs/evidence/BLING-PAGINATION-CONTRACT-2026-10-11.md`.
- **Revisão aprovada por:** Gisele, nesta conversa Codex, em 2026-10-12 (America/Sao_Paulo): para a atualização automática, reler diariamente todas as contas do Bling em vez de buscar somente alterações desde o último checkpoint ou limitar a leitura aos próximos 60 dias. Essa decisão substitui o escopo de coleta automática registrado acima. Ela não altera os filtros manuais aprovados, as regras de cálculo financeiro nem o período de projeção exibido. A leitura automática só poderá ser marcada completa quando o Majucau confirmar com segurança que percorreu todas as páginas; esse contrato de fim de paginação ainda está pendente.
- **Frequência automática confirmada por:** Gisele, nesta conversa Codex, em 2026-10-12 (America/Sao_Paulo): executar uma vez por dia às 09:30. Essa frequência substitui a proposta inicial de sincronização automática a cada 15 minutos. Sincronização manual permanece disponível conforme os controles já aprovados. O prazo para classificar dados diários como `STALE` precisa ser compatibilizado com a agenda diária antes de ser implementado.
- **Complemento aprovado por:** Gisele, nesta conversa Codex, em 2026-10-12 (America/Sao_Paulo): se um arquivo externo não estiver disponível às 09:30 e chegar depois, ele ficará pendente até a atualização das 09:30 do dia seguinte.
- **Escopo dos filtros manuais do Bling aprovado por:** Gisele, nesta conversa Codex, em 2026-10-12 (America/Sao_Paulo): vencimento consulta Contas a Receber e Contas a Pagar; recebimento consulta somente Contas a Receber; pagamento consulta somente Contas a Pagar. Essa decisão define quais listas uma consulta manual lê; não comprova um filtro oficial de alteração nem substitui o checkpoint requerido para a rotina automática.
- A pasta compartilhada Drive está disponível à responsável pelo site, não como pasta local do computador. O worker não acessa o conteúdo do site automaticamente. O meio seguro e persistente de leitura das pastas autorizadas continua pendente; nenhuma credencial ou conexão foi presumida.
- Este requisito de horário não altera telas aprovadas nem regras financeiras.

## Localização aprovada — documentos externos ao Bling

- **Confirmada por:** Gisele, nesta conversa Codex, em 2026-10-12 (America/Sao_Paulo).
- Pasta compartilhada do Google Drive: `Majucau`.
- Estrutura de pastas registrada: `01_perdas_operacionais`, `02_nuvem_pago/recebimentos_futuros` e `03_nuvem_envio`.
- Este registro confirma a localização e os nomes informados para os arquivos externos. O link/ID exato da pasta, a forma de autenticação do sistema e os detalhes de acesso ainda precisam ser configurados; não presumir credenciais ou conexão ativa.
- **Formatos diários confirmados por:** Gisele, nesta conversa Codex, em 2026-10-13 (America/Sao_Paulo): os arquivos externos incluem planilhas Excel nos formatos XLS e XLSX. Isso autoriza suporte técnico a esses formatos dentro das três estruturas aprovadas; não define abas, colunas, tratamento de fórmulas/células ou significado financeiro. Cada contrato deve ser homologado antes de produzir fatos; nenhuma macro será executada.
- Esta decisão registra a estrutura de armazenamento e os formatos de arquivo recebidos, sem alterar regras financeiras ou telas aprovadas.

## Decisão posterior — identidade técnica de leitura do Google Drive

- **Aprovada por:** Gisele, nesta conversa Codex, em 2026-10-18; autorizou escolher e executar a alternativa técnica mais adequada.
- O serviço privado Go do Majucau lerá os arquivos diretamente pela API oficial do Google Drive com identidade técnica dedicada.
- A identidade receberá permissão **Leitor** somente nas três pastas aprovadas: `01_perdas_operacionais`, `02_nuvem_pago/recebimentos_futuros` e `03_nuvem_envio`. Não usar delegação de domínio nem conceder acesso à raiz inteira.
- O Site permanece apenas no fluxo OAuth do Bling. O worker do Majucau baixa e processa os arquivos em fluxo; a pasta de origem nunca é alterada.
- Credenciais não podem ficar em código, Git, arquivo comum, logs ou conversa. No Windows local, usar cofre protegido por DPAPI/ACL; em hospedagem, preferir identidade de workload/credencial gerenciada depois de definido o provedor.
- A autorização define a arquitetura, mas não configura a conta Google nem concede acesso real. Ainda faltam habilitar a API Drive, criar a identidade técnica, compartilhar as três pastas como Leitor, registrar os IDs e implementar/homologar o adapter.
- XLS e XLSX permanecem bloqueados até existir parser seguro e contratos de arquivo aprovados. Esta decisão não muda telas, regras financeiras ou o significado dos arquivos.
- Detalhes e justificativa: `ADR-003-LEITURA-SEGURA-DO-GOOGLE-DRIVE.md`.

## Decisão posterior — composição e duplicidade de Contas a Receber

- **Confirmada por:** Gisele, nesta conversa Codex, em 2026-11-02 (America/Sao_Paulo).
- O resultado de Contas a Receber na janela de 90 dias reúne os títulos do Bling e os recebimentos projetados da Nuvem Pago.
- Para procurar duplicidade entre as duas fontes, comparar o nome do cliente (sem diferença de maiúsculas/minúsculas, acentos ou espaços repetidos) e o valor bruto exato. A data não participa da comparação.
- Comparar ocorrências uma a uma entre fontes. Não colapsar títulos repetidos dentro do mesmo sistema; se as fontes tiverem quantidades diferentes para o mesmo nome e valor, conservar a maior quantidade de ocorrências.
- Quando uma ocorrência corresponder nas duas fontes, contar uma vez e usar a projeção da Nuvem Pago para valor líquido e data prevista. Para a janela de 90 dias, primeiro considerar as ocorrências que estão na janela e então remover a correspondência duplicada; a data pode diferir entre fontes sem alterar a identidade da correspondência.
- Esta decisão substitui para o resultado de Contas a Receber a composição anterior `B2C Nuvem + B2B Bling`. Ela não autoriza classificação B2B/B2C com base no tipo de pessoa, nem altera DRE, regras fiscais ou telas aprovadas.
- O protótipo só pode mostrar o resultado como completo depois que o Bling estiver normalizado e os dados externos reais estiverem carregados; fontes ausentes ou correspondências sem nome permanecem sem deduplicação automática.

## Decisão posterior — fonte do resultado da T02 Fluxo de Caixa

- **Confirmada por:** Gisele, nesta conversa Codex, em 2026-11-03 (America/Sao_Paulo).
- A T02 deve mostrar o mesmo resultado do relatório **Fluxo de Caixa** do Bling. Usar somente as APIs oficiais do Bling; não importar o relatório por CSV/XLS nem usar o Drive como fonte desse resultado.
- Como a API pública não documenta um endpoint que devolva o relatório pronto, o Majucau deve reproduzir sua composição com recursos oficiais e comparar valores, datas e agrupamentos com o relatório real antes de apresentar os números como confirmados.
- A captura de referência da responsável mostra contas Itaú e Mercado Pago selecionadas, float bancário ativado, prazo da forma de recebimento ativado e pagamentos/recebimentos incluídos. Os mesmos filtros/opções precisam ser considerados na conferência.
- O saldo bancário atual continua separado da projeção e deve vir de Caixas e Bancos. Não substituir esse saldo pelo saldo projetado nem preencher ausência de saldo inicial por estimativa.
- Esta decisão aprova o método de fonte e validação; não altera desenho das telas, regras financeiras ou filtros já aprovados. Enquanto a composição ou o saldo de abertura não estiverem comprovados, o dado correspondente permanece pendente.
- Evidência técnica: `docs/evidence/T02-PAYMENT-METHOD-SOURCE-2026-11-03.md`.

## Atualização da regra da T02 — Itaú e tooltip semanal — 2026-11-07

- Gisele esclareceu que o único saldo que compõe a T02 é o saldo do Itaú. Não presumir que a Nuvem transfere recebimentos ao Itaú; não misturar nem somar esses dados ao saldo com base nessa hipótese.
- Separação confirmada por Gisele em 2026-11-07: o **saldo bancário atual** é um indicador separado e sua única conta é o Itaú. O **saldo acumulado do gráfico de Fluxo de Caixa** é o resultado do relatório e se forma pelo saldo inicial do período + receitas + despesas (com sinal negativo) + ajuste de saldo; ele não é o mesmo indicador do saldo bancário atual. A cada nova semana, o saldo inicial deve continuar do saldo acumulado da semana anterior, conforme a tabela de referência enviada. A conta da trajetória do gráfico acompanha o filtro do próprio relatório; quando o relatório considera somente Itaú, a projeção semanal é dessa conta.
- Entradas, saídas e os períodos continuam seguindo o que o relatório Fluxo de Caixa do Bling efetivamente apresenta, com as opções ligadas que aparecem nas imagens da responsável. A imagem mais recente mostra uma conta selecionada, identificada no contexto aprovado como Itaú, float, prazo da forma de recebimento e pagamentos/recebimentos habilitados. A composição não deve exigir também Mercado Pago, que aparecia numa captura anterior.
- O gráfico deve seguir o exemplo do Bling: pontos semanais com tooltip dos valores de entradas, saídas e saldo acumulado do relatório; acrescentar variação percentual em relação à semana anterior para entradas e saídas. A sequência do saldo acumulado só pode ser exibida depois de confirmar o saldo inicial e os ajustes usados pelo próprio relatório.
- Esta atualização substitui a orientação antiga de somar o saldo do Mercado Pago ao saldo da T02. Não altera as demais telas aprovadas nem as regras financeiras fora da T02.
- **Ajuste de cards confirmado por Gisele em 2026-11-07:** manter os cards “Saldo atual” e “Menor saldo 30 / 60 dias”; os cards de entradas e saídas mostram, cada um, os valores dos próximos 30 e 60 dias em texto menor. Remover “Ver detalhes” dos cards “Saldo atual”, “Entradas” e “Saídas”. O card de menor saldo depende da abertura/base e da série diária confirmadas; não mostrar saldo presumido.

## Atualização da fórmula e apresentação da T02 — 2026-11-08

- Gisele confirmou que o saldo resultante mostrado na tabela e no gráfico deve obedecer somente a **saldo inicial + receitas − despesas**. Não exibir nem somar ajuste de saldo na fórmula da série semanal da T02. A saída recebida da API pode estar negativa; nesse caso o cálculo usa o módulo da saída para subtraí-la uma única vez.
- O saldo final de cada semana passa a ser o saldo inicial da semana seguinte. Se faltar abertura confirmada ou qualquer entrada/saída necessária, manter o saldo resultante indisponível; não preencher com zero nem pular uma semana desconhecida.
- Na T02, o gráfico segue a legenda do relatório de referência: receitas em azul, despesas em vermelho e saldo resultante em laranja. Valores negativos ficam destacados em vermelho. O saldo bancário atual continua sendo um card separado, com origem exclusiva em Caixa e Bancos → Itaú.
- Aprovação registrada a partir das instruções explícitas de Gisele em 2026-11-08; essa regra substitui a referência anterior a ajuste de saldo para a série T02. Não altera fórmulas de outros módulos.

## Esclarecimento da cópia da tabela e saldo-base da T02 — 2026-11-08

- A tabela da T02 deve ser uma reprodução escrita do relatório semanal de Fluxo de Caixa apresentado pelo Bling, com os mesmos limites de semana e linhas de Saldo inicial, Receitas, Despesas e Saldo acumulado. Não acrescentar linhas de variação percentual à tabela; a variação permanece no gráfico/tooltip aprovado. Não aplicar linha de Ajuste de saldo à fórmula aprovada.
- O card Saldo atual mostra o último saldo conciliado do Itaú. Se o período começar depois da data-base, a abertura da primeira semana avança essa mesma base somente pelos movimentos conciliados ocorridos até o dia anterior ao início do período; não se somam movimentos não conciliados nem se altera o valor do card. Cada semana calcula abertura + entradas + saídas negativas = fechamento, que inicia a semana seguinte. A API usa o filtro `situacaoConciliacao=1` para identificar essa lista; a migration 000024 e a sincronização real ainda precisam ser aplicadas/validadas.
- Um print do relatório com período 07/11/2026–30/11/2026 não pode ser comparado diretamente à tela cujo período selecionado era 08/11/2026–06/01/2027. A conferência de equivalência exige o mesmo intervalo e opções do relatório. A composição por APIs ainda está marcada Parcial; não chamar sua saída de cópia fiel até essa conferência.
- Esta decisão complementa a fórmula aprovada nesta mesma data e especifica a representação da tabela; não altera as demais telas.

## Regra vigente da T02 — receitas e despesas vêm das telas de origem — 2026-11-08

- **Confirmada por:** Gisele, nesta conversa Codex, em 2026-11-08 (America/Sao_Paulo).
- Não usar mais o relatório “Fluxo de Caixa” do Bling para alimentar a T02. A responsável não consegue conferir a origem dos números desse relatório e determinou a origem direta nas telas de origem.
- **Receitas:** títulos em aberto da tela Contas a Receber do Bling, pelo valor líquido da coluna “Líquido”. A API não devolve essa coluna; reproduzir seu cálculo a partir das taxas oficiais da forma de pagamento obtidas na mesma carga, sem fallback silencioso para bruto. Não somar nem deduplicar a cópia externa Nuvem Pago na série T02, pois o relatório Bling já contém esses recebimentos. **Despesas:** títulos em aberto da tela Contas a Pagar do Bling. Considerar todos os títulos dessas listas, mesmo quando a conta associada não for Itaú. Agrupar por vencimento, sem prazo de liquidação ou float. Não exibir “Parcial”.

### Ajuste confirmado — valor líquido de Contas a Receber — 08/11/2026

Para a série de **Receitas** da T02, usar o valor líquido por título mostrado na
coluna “Líquido” de Contas a Receber. A API não persiste esse campo: obter as
taxas oficiais de pagamento na mesma execução diária e calcular o líquido por
título com arredondamento do Bling. Não usar valor bruto como fallback e não
somar a cópia externa Nuvem Pago na T02, pois a lista Contas a Receber já inclui
os recebimentos dessa forma. As despesas continuam vindo dos valores em aberto
de Contas a Pagar. Não usar o relatório pronto “Fluxo de Caixa” para compor
essas séries. Esta atualização corrige a formulação anterior desta seção, que
permitia fallback bruto e deduplicação externa na T02.
- **Saldo:** usar exclusivamente o último saldo conciliado do Itaú como base do card e do gráfico. Não adicionar outras contas bancárias ao saldo. O saldo projetado de cada semana é saldo inicial + receitas − despesas; o fechamento de uma semana abre a seguinte.
- Esta decisão substitui, para T02, as decisões anteriores que mandavam reproduzir as entradas/saídas do relatório “Fluxo de Caixa” e que exigiam identificar Itaú + Nuvem Pago como conjunto de contas do gráfico. A regra separada de Contas a Receber para deduplicar títulos entre Bling e Nuvem Pago continua valendo na projeção consolidada de 90 dias da tela T01; não deve ser aplicada novamente aos títulos da T02, que usa os títulos já normalizados de Contas a Receber.
- Evidência dos relatórios filtrados para 22–28/11: `docs/evidence/T02-RECEIVABLE-PAYABLE-SOURCES-2026-11-08.md`.

### Atualização precisa buscar e refletir dados novos — 2026-11-08

- **Solicitação explícita de Gisele:** clicar em Atualizar deve de fato buscar a atualização e refletir os novos resultados na tela. Uma simples releitura do retrato já salvo não satisfaz esse pedido.
- **Comportamento comprovado no código atual:** o ícone no topo chama `refreshDataViews`, que consulta `getState()` e `getSnapshot()` do worker e redesenha o estado local. Essa ação não inicia chamada ao Bling. A sincronização fica numa ação separada em Integrações, com filtros escolhidos manualmente; o worker também tem rotina automática diária às 09:30.
- **Resultado:** a atualização acionada pela tela está pendente de implementação. A mudança deverá usar o mecanismo de sincronização oficial já existente, aplicar as regras de fonte aprovadas de cada tela, recarregar o snapshot somente após o resultado do lote e mostrar estado/sucesso/erro. Não mudar regras financeiras, layout aprovado, escopo OAuth ou agenda automática sem autorização própria. O erro ou a falha da fonte não pode aparecer como atualização bem-sucedida nem promover dados antigos a atuais.
- **Critério de aceite T02:** após a ação, a data/hora deve refletir a carga realmente concluída; a semana escolhida deve usar títulos de Contas a Receber pelo líquido e Contas a Pagar pelo valor em aberto, sem consumir o relatório preparado “Fluxo de Caixa” nem somar novamente Nuvem Pago. Depois comparar a mesma semana e filtros com as telas Bling antes de homologar.
- Evidência da auditoria da ação: `docs/evidence/T02-UPDATE-ACTION-AUDIT-2026-11-08.md`.
