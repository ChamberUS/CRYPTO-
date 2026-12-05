# BYX product chain contract

## Network and denomination

The canonical product network is `byx`. `byxd init` defaults to this ID;
the principal local bootstrap and backend example use it. Fresh CLI and
application genesis register bank metadata: base `ubyx`, display/symbol `BYX`,
exponent 6. CoinType is 118 and the account prefix is `byx`.

Changing a chain ID requires a new network/genesis. These defaults do not
rename an existing chain database or migrate its state.

| ID / location | Classification | Treatment |
| --- | --- | --- |
| `byx`: genesis, default init, principal bootstrap, Keplr/web-faucet, backend example | CANONICAL PRODUCT NETWORK | Canonical |
| `byx-devnet-private-1`: deploy environment example and explicit private-network profiles | DEVNET PROFILE | Preserved; explicit bootstrap override remains possible |
| `byx-devnet`: former principal backend example | LEGACY/DEPRECATED | Principal example changed to `byx`; historical records preserved |
| `byx-testnet-1`: P2P testnet profiles | TESTNET PROFILE | Preserved |
| `byx-simapp`: application simulation/tests | SIMULATION | Preserved |
| Historical QA/deployment records with old IDs | LEGACY/DEPRECATED | Not rewritten |

## Gas price

**APPROVED** (2026-12-05), as proposed in
[gas_policy_technical_closure.md](gas_policy_technical_closure.md).
Gas price is an off-chain operational and wallet policy, not a consensus
parameter. Monetary unit: `1000000ubyx = 1BYX`.

| Mode | Price (ubyx/gas) | Use |
| --- | --- | --- |
| LOW | 0.020 | Network floor; nodes' `minimum-gas-prices` |
| STANDARD | 0.025 | Default for wallets, CLI scripts and the app |
| HIGH | 0.050 | Priority option |

- Public nodes use `minimum-gas-prices = "0.020ubyx"`. Each validator still
  owns its own `app.toml`; the value is coordinated, not enforced by consensus.
- Fee = `ceil(gasLimit × gasPrice)`, as in the SDK client and CheckTx checker.
  Never compute the fee from `gasUsed` when the signed gas limit is larger.
- App safety contract (option C + D): automatic network-fee cap
  `50000ubyx = 0.05BYX` per transaction, global adjusted-gas cap `2000000`.
  Effective gas ceiling per mode: LOW and STANDARD 2000000, HIGH 1000000.
  A user may choose a lower personal cap. If the adjusted limit does not fit,
  stop before signing; never clamp gas, raise the cap or switch mode silently.
- Keplr `gasPriceStep`: low 0.020, average 0.025, high 0.050.

This decision unblocks the gas-price prerequisite of transaction integration.
It does not by itself enable transactions in the app (production remains
`TX_DISABLED`), approve a real signer, or authorize a mainnet launch.

## Merchant creation

`CreateLojista` remains decodable through its existing protobuf type, but
always rejects with SDK code 37 and directs callers to `CreateMerchant`.
It performs no merchant mutation or merchant event emission. Signed rejected
transactions remain subject to the usual SDK ante-handler gas fees and sequence
accounting.

`MsgCreateMerchant` V1 preserves its original protobuf fields, response,
type URL and `CreateMerchant` RPC. It remains legacy creation without implicit
idempotency; repeated submissions can create distinct merchants.

New clients must use the separate `MsgCreateMerchantV2` /
`CreateMerchantV2` RPC and CLI `create-merchant-v2`. V2 fields are creator (1),
nome (2), endereco (3), operator_address (4), kyc_ref (5), document_hash (6),
kyc_status (7) and request_id (8). Its response contains merchant ID (1).
The request ID is an opaque client-supplied non-PII token, 1..128 ASCII bytes,
using only `A-Z`, `a-z`, `0-9`, `-`, `_`, `.` and `:`. UUID/ULID tokens fit this
contract. Tokens are stored exactly, without trimming or case normalization;
callers must not derive them from names, personal data, metadata or server time.

The durable V2 index is `(creator, request_id) -> (merchant_id, payload_sha256)`.
It is exported/imported as `lojas.merchant_requests`, additive genesis field 4.
The SHA-256 fingerprint covers creation fields in a fixed order, with an empty
KYC status normalized to `pending`; it is not a uniqueness constraint on names
or metadata. A matching retry returns the original ID without writes, a new
creation event, counter increment or module debit. Normal signed transaction
ante-handler gas fees and sequence accounting still apply to retries.
A changed payload rejects with typed `lojas.ErrIdempotencyConflict`, code 1103,
without keeper mutation. Another creator or request ID may create another merchant.

The index survives merchant updates. Deleting a merchant retains its request
record: retry rejects rather than resurrecting the merchant. Genesis validation
accepts these tombstones only for already allocated IDs and checks live-record
ownership, request uniqueness, token bounds and digest format. Old genesis
without V2 request records remains supported with an empty index.

**CreateMerchantV2 requires coordinated validator upgrade before use.**
Old binaries reject the V2 type as unsupported; this is expected. V1
compatibility is client/wire backward compatibility. V2 activation is a
network upgrade boundary and does not support mixed-version validators.

## Fee split: OPTION A

The unchanged first stage sends 60% to Cosmos distribution, 30% to treasury
and burns 10%. For an input of 1000 ubyx, this is 600 + 300 + 100.
The current 2% community tax applies to the 600 distribution allocation:
12 enter the community pool and 588 become validator/delegator rewards.
Commission and delegation allocation divide those rewards internally. This
does not mean 60% is credited directly to a validator wallet, and 58.8% is not
a feesplit parameter. Integer rounding remains the existing keeper policy.

## Certificates

Certificate issuance trims serial whitespace before issuance fees, writes or
events. An empty result rejects with SDK code 18. Valid serials are stored
trimmed and lowercase. Rejection does not charge the module issuance fee;
normal transaction gas fees still apply. Lifecycle and exported genesis must
remain valid through transfer, revocation and import/export.

## Payment genesis restoration

Payment creation and queries use the runtime payment store, merchant index,
deduplication index and next-ID counter. Genesis import restores those stores
alongside the existing collections compatibility maps. Export reads the runtime
records and next-ID counter. Earlier exports with a zero counter are supported:
import advances the counter past all imported payment IDs to avoid reuse.
Pending-payment deduplication is reconstructed from merchant ID, amount and memo
using the existing payment contract; merchant V2 request IDs are a separate index.

Payment expiration remains the existing timestamp-based behavior. A query can
report `EXPIRED` for a persisted `PENDING` record whose `expires_at_unix` is past.
Roundtrip checks compare both canonical stored records and public query results;
this restoration does not change expiration or settlement rules.

## Integration boundary

This contract concerns `byxd`. EVM remains **PARTIAL** and `evmd-fork` is
unchanged. Contract closure does not authorize BYX-MVP integration, public
production deployment, or a permanent QA node. Read-only integration readiness
is separate from transaction integration: its gas-price prerequisite is satisfied by the approved
policy above; enabling it still requires separate approval of the app signer.
