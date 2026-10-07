# Payment genesis runtime recheck — 2026-10-07

Result: READ_ONLY APP INTEGRATION = READY.
TX APP INTEGRATION = BLOCKED — GAS_PRICE_POLICY_PENDING.
CHAIN CONTRACT STATUS = READY_FOR_APP_INTEGRATION (read-only boundary).
No BYX-MVP integration, permanent node, EVM build or push was performed.

## Root cause and correction

Runtime uses raw payment records, merchant indexes, deduplication keys and
next-ID. The old import restored only collections maps; public lookup returned
404 after import. Export read the unused collections sequence and emitted zero.
InitGenesis now restores both representations, pending deduplication and the
runtime next-ID. Export reads canonical runtime records/counter. A legacy zero
counter is advanced beyond all imported IDs. No payment business rule changed.

## Directed tests

```sh
GOMAXPROCS=2 nice -n 10 go test -mod=readonly -p 1 -count=1 -timeout 3m ./x/payments/keeper ./app -run 'Test(Genesis|CreatePayment|PayPayment|QueryPayment|PaymentsCredits|PaymentsGenesis|DeprecatedLojista)'
```

PASS for both packages. Coverage includes creation, deduplication, settlement,
expiration, export/import, imported query/index restoration, new creation with
non-colliding ID, legacy zero-counter recovery, and two real in-memory apps
with identical genesis/inputs producing identical hashes/results.
The related V2, descriptor, CLI/gRPC and economic tests passed in the prior
contract-closure stage. `git diff --check` passed.

## Authorized additional build

Exactly one additional build was executed after the payment correction.
The build's version identifies base HEAD `11a80ac` plus the pending changes;
local commits were made afterward without another build.

```sh
nice -n 10 go build -mod=readonly -p 1 -ldflags '-X github.com/cosmos/cosmos-sdk/version.Name=byx -X github.com/cosmos/cosmos-sdk/version.AppName=byxd -X github.com/cosmos/cosmos-sdk/version.Version=local-payment-genesis-fixed -X github.com/cosmos/cosmos-sdk/version.Commit=11a80ac-dirty' -o /var/folders/_y/ss9m5xx13z165trk969hq5fm0000gn/T/byx-payment-final-_cemeafn/byxd ./cmd/byxd
```

Exact command and result: `/var/folders/_y/ss9m5xx13z165trk969hq5fm0000gn/T/byx-payment-final-_cemeafn/build-result.json`.
PASS; duration: 44.88 seconds.
Binary SHA-256: `313eac00069602e7d4c61fbdc5cd55b78892b7b5fa3093c3f8d1a81d0d568b9b`.

## Runtime results

Fresh disposable homes `single` and `reimport`; one validator, loopback-only
RPC/API/gRPC, GOMAXPROCS=2 and nice=10. Fixture-only synthetic accounts and
funding; existing fixture gas configuration was reused without selecting a
product gas-price policy. All QA nodes were stopped gracefully.

| Check | Result |
| --- | --- |
| Canonical network/metadata | byx; ubyx / BYX / 6 |
| Payment 1 | PENDING; duplicate reuses ID 1 |
| Payment 2 | PAID; settlement persisted |
| Payment 3 | EXPIRED through existing timestamp-based query behavior |
| Export/validate | PASS; three records, next-ID 4 |
| Imported public queries / merchant references | Same IDs/statuses/merchant 1 |
| Imported merchant payment index | IDs 1, 2, 3 |
| Imported deduplication | Reuses ID 1 |
| New payment after import | ID 4, no collision; duplicate reuses ID 4 |
| Restart after import | Prior states/deduplication preserved; next creation ID 5 |
| Final export/validate | PASS; five records, next-ID 6 |
| Canonical semantic roundtrip before new creation | payments/next-ID, merchant records/V2 index, certificates, bank metadata and feesplit params equal |
| V1 decode | Old binary accepts new V1 wire |
| V2 create/retry/conflict | PASS; retry has no merchant creation event; conflict code 1103 |
| CreateLojista | Rejected, code 37, no merchant creation event |
| Certificate | Valid trimmed serial; state preserved through import |
| Feesplit regression | 11000 fee input; 3300 treasury, 1100 burned, 6600 distribution; community 132 |

The expired payment's canonical stored status remains PENDING with its expired
timestamp; public queries report EXPIRED before and after import. This matches
the existing query-derived expiration contract and was not rewritten to force
an exported status. Import readiness was checked after a new block at the
exported initial height, so query time had advanced beyond the genesis time.
An initial fixture CLI call was corrected to use `--loja-id 1`, as required by
the existing AutoCLI query. These fixture corrections required no extra build.

The prior decoder matrix passed A/B/C/D; E (old decoder + V2) was rejected as
expected. New V1 encoding was byte-identical to old V1 encoding. V2 activation
still requires a coordinated validator upgrade; mixed-version execution is not
supported.

Artifacts (synthetic, private temporary directory): `/var/folders/_y/ss9m5xx13z165trk969hq5fm0000gn/T/byx-payment-final-_cemeafn`.
`runtime-initial.log` and `runtime.log` together record the full run. Genesis
files: `exported.json`, `reexported.json`, `final-export.json`. No synthetic
signing keys or full transaction logs are committed to this repository.
