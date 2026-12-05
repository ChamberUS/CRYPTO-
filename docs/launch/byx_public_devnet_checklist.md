# Checklist de lancamento controlado - BYX Public Devnet / Alpha Network

## Resumo da decisao

Recomendacao atual: lancar a BYX/AIOS como **BYX Public Devnet / Alpha Network**, e **nao** como mainnet.

Motivos para **nao** declarar mainnet agora:

- o objetivo imediato e validar UX, carteira, pagamentos, webhook e operacao de infraestrutura em ambiente publico controlado;
- o E2E webhook UBYX ja demonstrou maturidade suficiente para uma devnet publica, mas isso nao equivale a prontidao de rede com valor real;
- ainda faltam requisitos classicos de mainnet, como descentralizacao minima, monitoramento operacional maduro, backup testado, politica de upgrade e documentacao publica mais completa;
- Pix foi explicitamente movido para integracao externa futura e nao deve ser usado como sinal de prontidao de rede core;
- certificados tambem permanecem fora de escopo nesta fase.

Observacao operacional:

- um **unico servidor** e aceitavel para **Public Devnet / Alpha**, desde que o risco de reset e indisponibilidade esteja documentado;
- um unico servidor **nao e ideal nem suficiente para mainnet**, porque concentra operacao, chaves, disponibilidade e recuperacao em um unico ponto de falha.

## Legenda de status

- `OK`: pronto para Public Devnet
- `WARN`: aceitavel para Public Devnet com risco conhecido
- `TODO`: ainda precisa de execucao ou documentacao
- `BLOCKER`: impede mainnet ou impede Public Devnet quando explicitamente indicado

## Checklist GO/NO-GO

### Codigo e repositorio

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `WARN` | Worktree limpo ou com alteracoes intencionais e revisadas | `git status --short` | Nenhuma alteracao inesperada antes do lancamento |
| `OK` | Commit de referencia identificado para o release da devnet publica (commit que adiciona `byx_devnet_alpha_runbook.md`) | `git log -1 --oneline` | Hash e mensagem registrados no documento de decisao |
| `OK` | Pix nao e parte ativa do core da chain | `grep -RniE 'pix|PIX|pix-settlement|PIX_SETTLEMENT|e2e-pix|e2e_pix' Makefile integrations/byx-backend scripts docs x proto app cmd --exclude-dir=node_modules --exclude-dir=.e2e` | Resultado operacional limitado a nota arquitetural e/ou docs historicas deliberadas |
| `WARN` | Subrepositorios ou vendors podem conter falsos positivos textuais | N/A | Esses artefatos nao expõem rota, env, target ou feature Pix ativa do core |

### E2E e testes

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `OK` | Build principal do binario `byxd` | `go build -o ./bin/byxd ./cmd/byxd` | Comando conclui sem erro |
| `OK` | Suite de `x/payments` verde | `go test ./x/payments/... -count=1` | Todos os testes passam |
| `OK` | Suite de `x/lojas` verde | `go test ./x/lojas/... -count=1` | Todos os testes passam |
| `OK` | Testes de `app` verdes | `go test ./app -count=1` | Todos os testes passam |
| `OK` | Scripts E2E shell sem erro de sintaxe | `bash -n scripts/e2e_payments_webhook_ubyx.sh` | Retorno zero |
| `OK` | Script de preflight shell sem erro de sintaxe | `bash -n scripts/preflight_webhook_ubyx.sh` | Retorno zero |
| `OK` | Coletor de artefatos shell sem erro de sintaxe | `bash -n scripts/e2e_webhook_ubyx_collect_artifacts.sh` | Retorno zero |
| `OK` | Fluxo E2E publico controlado validado (2026-12-05: `E2E_UBYX_OK` com no exigindo 0.020ubyx e tx pagando 0.025) | `BYXD_BIN=./bin/byxd BYX_CHAIN_MODE=external BYX_REST=http://127.0.0.1:1317 BYX_RPC=http://127.0.0.1:26657 STRICT_WEBHOOK=1 make e2e-webhook-ubyx-full` | Log contem `E2E_UBYX_OK` |

### Servidor

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `WARN` | `byxd` executando como servico gerenciado (eth-serv: processo de usuario via `byx-node-ctl.sh`, sem sudo/systemd; VPS usara `scripts/deploy/`) | `systemctl status byxd --no-pager` | Servico ativo e reinicio automatico configurado |
| `WARN` | Um unico servidor e aceitavel para Public Devnet | N/A | Risco documentado como temporario e aceito |
| `BLOCKER` | Um unico servidor para mainnet | N/A | Mainnet exige distribuicao e redundancia operacional |
| `WARN` | Portas REST/RPC publicadas conforme politica da devnet (somente localhost + tunel SSH; rede interna) | `curl -sf http://127.0.0.1:1317/cosmos/base/tendermint/v1beta1/syncing` e `curl -sf http://127.0.0.1:26657/status` | Endpoints respondem e exposicao esta documentada |

### Seguranca de chaves

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `WARN` | Mnemonic das chaves operacionais salva fora do servidor (keyring copiado para o Mac do operador; copia offline pendente) | Procedimento manual | Backup offline confirmado por pelo menos um responsavel |
| `OK` | Nenhuma mnemonic, seed ou chave privada em GitHub ou docs publicas (varredura 2026-12-05: so textos de orientacao) | `rg -n 'mnemonic|seed phrase|BEGIN PRIVATE KEY|PRIVATE KEY' . -g '!node_modules' -g '!.git'` | Nenhum segredo sensivel encontrado no repo publico |
| `WARN` | Keyring `test` pode ser tolerado em devnet publica sem valor real | N/A | Somente para ambiente experimental e sem valor financeiro final |
| `BLOCKER` | Uso de `keyring test` em ambiente de valor real | N/A | Mainnet ou ambiente de valor exigem mecanismo operacional mais seguro |

### Genesis e economia

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `OK` | Genesis da Public Devnet congelado e versionado (SHA-256 `519c4438…62b7` em `byx_devnet_alpha_runbook.md`) | `sha256sum genesis.json` ou equivalente | Hash documentado no runbook de lancamento |
| `OK` | Nao alterar denom, supply, runtime economico ou `MintCoins` nesta etapa | Revisao manual | Parametros economicos continuam consistentes com o escopo atual |
| `WARN` | Economia ainda deve ser tratada como experimental para devnet publica | N/A | Comunicado publico deixa claro que saldos sao de teste |

### APIs REST/RPC

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `OK` | REST acessivel publicamente ou via endpoint controlado (tunel SSH) | `curl -sf http://127.0.0.1:1317/cosmos/base/tendermint/v1beta1/syncing` | Responde sem erro |
| `OK` | RPC acessivel para integracao controlada (tunel SSH; app LOCAL_QA conectado LIVE) | `curl -sf http://127.0.0.1:26657/status` | Responde sem erro |
| `WARN` | RPC aberta sem rate-limit ou proxy e risco conhecido | N/A | Se exposta, protecoes minimas e limites devem ser documentados |

### Carteira/Keplr

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `OK` | Instrucoes minimas para adicionar a rede na carteira (`byx_devnet_alpha_runbook.md`) | N/A | Documento publico informa chain-id, denom, RPC, REST e explorer se houver |
| `TODO` | Teste manual de conexao com carteira web/extensao | Procedimento manual | Conta conecta, consulta saldo e assina tx de teste |
| `WARN` | UX de carteira pode mudar durante a alpha | N/A | Aviso explicito de rede experimental publicado |

### Faucet/distribuicao inicial

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `OK` | Faucet minima ou distribuicao manual definida (distribuicao manual; faucet on-chain desligado) | Procedimento manual | Existe caminho claro para novos testers obterem saldo de teste |
| `WARN` | Distribuicao inicial centralizada e aceitavel em devnet | N/A | Politica de alocacao documentada e sem promessas de valor |

### Monitoramento

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `WARN` | Logs do `byxd` e servicos auxiliares com coleta minima (`~/byx-node/byxd.log`, sem rotacao) | `journalctl -u byxd -n 100 --no-pager` | Operador consegue inspecionar falhas rapidamente |
| `WARN` | Sem stack de observabilidade completa ainda e aceitavel para devnet | N/A | Risco aceito e comunicado internamente |
| `BLOCKER` | Ausencia de monitoramento real para mainnet | N/A | Mainnet exige alertas, disponibilidade, lag e falhas de processo observaveis |

### Backup e recuperacao

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `OK` | Backup do `BYX_HOME`, configs e genesis documentado | Procedimento manual | Passos e local de backup definidos |
| `OK` | Restore testado ao menos uma vez (2026-12-05, altura 493, appHash identico) | Procedimento manual | Operador consegue restaurar um node funcional |
| `WARN` | Reset completo de devnet publica pode ser aceitavel | N/A | Reset e criterio de comunicacao estao documentados |
| `BLOCKER` | Backup nao testado para mainnet | N/A | Mainnet exige restore validado e repetivel |

### Documentacao publica

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `TODO` | Pagina publica minima da Public Devnet / Alpha | N/A | Inclui escopo, endpoints, wallet setup, faucet e aviso de experimental |
| `OK` | Pix documentado como integracao externa futura | [docs/architecture/external_integrations.md](../architecture/external_integrations.md) | Nao ha inducao de que Pix esteja ativo no core |
| `OK` | Procedimento minimo de reset/recovery publicado (`byx_devnet_alpha_runbook.md`) | N/A | Time e testers sabem onde consultar o procedimento |

### Riscos aceitos

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `WARN` | Devnet publica pode sofrer reset | N/A | Aviso publico presente |
| `WARN` | Pode haver instabilidade e indisponibilidade | N/A | Aviso publico presente |
| `WARN` | Saldos nao representam valor financeiro final | N/A | Aviso publico presente |
| `WARN` | Rede e experimental e voltada a feedback | N/A | Aviso publico presente |

### Bloqueadores de mainnet

| Status | Descricao | Comando de validacao | Criterio de aprovacao |
| --- | --- | --- | --- |
| `BLOCKER` | Menos de 3 validadores independentes | N/A | Mainnet exige distribuicao minima de validacao |
| `BLOCKER` | Ausencia de monitoramento real | N/A | Mainnet exige observabilidade e alerta operacional |
| `BLOCKER` | Ausencia de backup testado | N/A | Mainnet exige restore comprovado |
| `BLOCKER` | Ausencia de politica de upgrade | N/A | Mainnet exige procedimento de upgrade e rollback |
| `BLOCKER` | Ausencia de documentacao publica suficiente | N/A | Mainnet exige onboarding e operacao publica claros |
| `BLOCKER` | Ausencia de plano juridico/regulatorio minimo | N/A | Mainnet exige revisao minima de exposicao e comunicacao |
| `BLOCKER` | Uso de `keyring test` em ambiente de valor real | N/A | Mainnet nao deve operar com chaves nesse modo |

## Comandos obrigatorios de validacao

Executar antes de decidir o lancamento da Public Devnet:

```bash
git status --short
git log -1 --oneline
go build -o ./bin/byxd ./cmd/byxd
go test ./x/payments/... -count=1
go test ./x/lojas/... -count=1
go test ./app -count=1
bash -n scripts/e2e_payments_webhook_ubyx.sh
bash -n scripts/preflight_webhook_ubyx.sh
bash -n scripts/e2e_webhook_ubyx_collect_artifacts.sh
BYXD_BIN=./bin/byxd BYX_CHAIN_MODE=external BYX_REST=http://127.0.0.1:1317 BYX_RPC=http://127.0.0.1:26657 STRICT_WEBHOOK=1 make e2e-webhook-ubyx-full
```

## Criterio minimo para lancar Public Devnet

Todos os itens abaixo devem estar satisfeitos:

- build OK
- testes Go OK
- scripts OK
- `E2E_UBYX_OK` confirmado
- servidor `byxd` rodando via `systemd`
- REST/RPC acessiveis
- mnemonic das chaves salva fora do servidor
- nenhuma chave sensivel no GitHub
- instrucao minima para conectar carteira
- plano de reset/recuperacao documentado

## Criterio para NAO lancar Mainnet

Os itens abaixo devem permanecer como `BLOCKER` para qualquer discussao de mainnet neste momento:

- menos de 3 validadores independentes
- ausencia de monitoramento real
- ausencia de backup testado
- ausencia de politica de upgrade
- ausencia de documentacao publica suficiente
- ausencia de plano juridico/regulatorio minimo
- `keyring test` em ambiente de valor real

## Riscos aceitos na Public Devnet

Ao abrir a rede como Public Devnet / Alpha, os seguintes riscos sao aceitos e devem ser comunicados publicamente:

- pode haver reset total ou parcial da rede;
- pode haver instabilidade, indisponibilidade e reconfiguracao de endpoints;
- saldo nao deve ser tratado como valor financeiro final;
- a rede e experimental;
- o objetivo principal e validar UX, carteira, pagamentos e infraestrutura.

## Status em 2026-12-05

Pronto para **Devnet Alpha interna** (eth-serv + tunel). Pendentes para abrir a testadores externos:
VPS com IP publico e `systemd`, pagina publica, teste manual com Keplr, copia offline das chaves.
Mainnet: todos os `BLOCKER` continuam.

## Decisao final

Template de aprovacao operacional:

```text
Resultado:
- [ ] GO para Public Devnet
- [ ] NO-GO

Responsavel:
Data:
Commit:
E2E hash/log:
```
