# BYX Devnet Alpha — rede, carteira, faucet e recuperação

Estado em 2026-12-05. Rede de **TESTE**: saldos sem valor financeiro, pode sofrer reset.
Complementa o [checklist de lançamento](byx_public_devnet_checklist.md) e o [contrato da chain](../byx_chain_contract.md).

## Rede

| Item | Valor |
| --- | --- |
| Chain ID | `byx` |
| Denom base / exibição | `ubyx` / `BYX` (expoente 6; `1 BYX = 1_000_000 ubyx`) |
| Prefixo de endereço | `byx` (CoinType 118) |
| Oferta total | 1.000.000.000 BYX, fixa (inflação 0) |
| Distribuição do genesis | 799.000.000 conta `genesis` · 200.000.000 reserva do módulo `lojas` · 1.000.000 auto-delegação do validador |
| Preço do gás | LOW 0.020 · STANDARD 0.025 · HIGH 0.050 ubyx/gas; mínimo dos nós `0.020ubyx` |
| Genesis (SHA-256) | `519c44389dbf4c1a429530218c63440d049e78b93568bfad8fb0d3510f0762b7` (genesis_time 2026-12-05T06:36:01Z) |
| Gerado por | `scripts/genesis_private_devnet.sh` com `CHAIN_ID=byx` |
| Validadores | 1 (`eth-serv`) |

Endereços operacionais (públicos): `genesis` `byx1m4krqlhukwp76w9tdsktxnvfuvjrqvf2290r2q`,
`validator` `byx196reepm8pp8y6srdek588tf2tx2c2ve55kck3n`, `faucet-admin` `byx1ar6qmc09qw0evj9v7vjkf78u324rvum3zg9x4g`.

## Onde roda

- Servidor `eth-serv` (rede local), usuário sem sudo, pasta `~/byx-node` (`bin/byxd`, `home/`, `byxd.log`).
- RPC `127.0.0.1:26657`, REST `127.0.0.1:1317`, gRPC `127.0.0.1:9090`, P2P `127.0.0.1:26656` — **somente localhost**.
- Acesso a partir de outro computador: túnel SSH
  `ssh -N -L 26657:127.0.0.1:26657 -L 1317:127.0.0.1:1317 eth-serv`
  (o app de teste BYX-MVP `LOCAL_QA` usa as portas locais 28657/28317 no lugar de 26657/1317).
- Controle: `~/byx-node/byx-node-ctl.sh start|stop|status`. Não reinicia sozinho após reboot (sem systemd/linger).

Para abrir a testadores de fora é preciso um servidor com IP público (VPS) e o kit `scripts/deploy/`
(systemd, healthcheck, backup). Até lá a rede é **interna**.

## Carteira (Keplr)

A página `web-faucet/public/web_index.html` registra a rede no Keplr com `experimentalSuggestChain`:
chain ID `byx`, denom `ubyx`/`BYX` (6 casas), prefixo `byx`, e `gasPriceStep` 0.020 / 0.025 / 0.050.
Com o túnel aberto, use RPC `http://127.0.0.1:26657` e REST `http://127.0.0.1:1317`.

## Distribuição de saldo de teste (faucet)

- O faucet on-chain do módulo `lojas` está **desligado** no genesis (`faucet_enabled=false`, admin `faucet-admin`).
- Política desta fase: **distribuição manual** a partir da conta `genesis`, sob pedido, em lotes pequenos
  (sugestão: até 1.000 BYX por testador), sempre pagando gás STANDARD:

```bash
byxd tx bank send genesis <endereco_byx> 1000000000ubyx \
  --gas-prices 0.025ubyx --gas auto --gas-adjustment 1.3 \
  --chain-id byx --keyring-backend test --home ~/byx-node/home --yes
```

## Backup e restauração

Backup (para o nó por alguns segundos):

```bash
~/byx-node/backup-drill.sh   # gera ~/byx-node/backups/home-<UTC>.tar.gz + .sha256 e testa a restauração
```

Ensaio executado em 2026-12-05: backup na altura 493 (1,5 MB); a cópia restaurada carregou com o mesmo
`appHash` (`78A647D8…C1B5D`) e foi parada por `--halt-height` antes de produzir blocos; o nó real continuou.
O ensaio usa a mesma chave de validador em portas isoladas e sem peers — **nunca** rode a cópia restaurada
conectada à rede ao mesmo tempo que o nó original (assinatura dupla).

Restauração real (substitui o estado):

```bash
~/byx-node/byx-node-ctl.sh stop
mv ~/byx-node/home ~/byx-node/home-broken-$(date -u +%Y%m%dT%H%M%SZ)
mkdir ~/byx-node/home-restore && tar -C ~/byx-node/home-restore -xzf ~/byx-node/backups/home-<UTC>.tar.gz
mv ~/byx-node/home-restore/home ~/byx-node/home && rmdir ~/byx-node/home-restore
~/byx-node/byx-node-ctl.sh start && ~/byx-node/byx-node-ctl.sh status
```

Chaves: cópia do keyring `test` e da configuração inicial no Mac do operador
(`~/byx-devnet-ethserv-backup/home-byx-initial`). Uma cópia **offline** ainda é responsabilidade do operador.

## Reset da devnet

Reset total = novo genesis (`scripts/genesis_private_devnet.sh`), novo hash nesta página e aviso aos testadores.
Saldos e lojistas são perdidos. Guardar o `home` anterior antes do reset.

## Riscos aceitos nesta fase

Um único validador e servidor; sem monitoramento com alertas; keyring `test`; rede só interna; reset possível.
Nada disso é aceitável para mainnet (ver bloqueadores no checklist).
