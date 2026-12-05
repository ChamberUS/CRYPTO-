# BYX gas economics / TX policy foundation

Status: recommendations for review only, dated 2026-10-07. No economic configuration applied. Production code, signing, app TX, private gates, EVM and capture configuration unchanged. No commit/push.

## CAPTURE HEALTH

Collector 96558 and continuous supervisor 10657 observed alive. Active `.part` grew 58,746 bytes/3 s initially and 58,778 bytes/3 s during tests, age <1 s. Metadata-only checks. No new websocket or external node. Final check: supervisor10657/collector96558 valid; events-00003.jsonl.gz.part grew40522bytes in3s, last-write age1.142s. No byxd start process remains. Tests used `GOMAXPROCS=2`, `nice -n 10`, sequential in-memory apps; no benchmark/stress or real wallet.

## CURRENT GAS CONFIG INVENTORY

| Location | Current configuration | Finding |
| --- | --- | --- |
| cmd/byxd/cmd/config.go:30–43 | SDK template min price empty; 0stake comment only | Operators must configure price; no product default |
| scripts/p2p_init_profiles.sh:20,64,67; scripts/p2p_up.sh:8,23 | 0.025ubyx; timeout_commit=4s | Hardcoded default, environment override |
| scripts/deploy/.env.example:15; configure_node.sh:105; systemd/byxd.service.template:11; install_systemd.sh:33 | 0.025ubyx example propagated from env | Existing off-chain deployment value |
| docs/aws_private_devnet_checklist.md:19,41; docs/sprint10b_security_baseline.md:4 | 0.025ubyx | Existing examples; no new approval implied |
| web-faucet/public/web_index.html:129,141 | Keplr low/average/high 0; CosmJS GasPrice 0ubyx | POLICY_PENDING placeholder; inconsistent with 0.025 nodes |
| integrations/byx-backend/.env.example:27–29; src/server.js:39–41,236–238 | 5000ubyx fixed fee; gas auto; adjustment 1.3 | Fee independent of simulated gas; fails 0.025 if gas >200000 |
| web-faucet/server.js:24,63,90 | 25000ubyx fixed fee; gas auto | Independent gas/fee; passes 0.025 only through 1000000 gas |
| scripts/e2e_payments_webhook_ubyx.sh:140–142; docs/runbooks/e2e_webhook_ubyx.md:425; docs/sprints/sprint8_status.md:639 | 0ubyx / auto / 1.3 | Historical E2E only; incompatible with nonzero admission |
| scripts/preflight_webhook_ubyx.sh:113–114 | 0ubyx / 200000 gas | Generate-only preflight, not a production policy |
| scripts/test_fee_split.sh:82 | 10000ubyx fixed fee | Test fixture |
| scripts/smoke_certificados.sh:79,140,193; smoke_pay_with_certificate.sh:77,130,162,200; docs/sprint12_certificados.md:124 | 20000ubyx fixed fee | Smoke examples, not proportional price |
| app/legacy_lojista_determinism_test.go; app/payments_genesis_determinism_test.go | 1000ubyx / 300000 gas | In-memory test only |
| Historical payment QA root referenced by /tmp/byx-payment-final-root | 0.001ubyx node; 1000ubyx / 300000 gas; 2s timeout | Disposable LOCAL_QA TEST ONLY; no node remains |
| SDK client/flags/flags.go:17–18 | 200000 fixed gas; adjustment 1.0 | CLI defaults, not app policy |
| scripts/genesis_private_devnet.sh; app/genesis.go; config.yml | No economic gas-price genesis setting found | Correct separation from node local price |
| docs/byx_chain_contract.md:24–26,110 | GAS_PRICE_POLICY_PENDING | Canonical contract preserves pending decision |
| app/gas_policy_test.go (new) | 0/0.02 prices, synthetic fees, test-only cap model | Never installed as node/app policy |

Inventory covers byxd production paths and their examples/test fixtures. Historical read-only QA artifacts supplement it. Embedded EVM tree is outside this policy and remains untouched. No inspection of real wallet homes/secrets.

## MIN-GAS-PRICE SEMANTICS

Authority: installed Cosmos SDK 0.53.3 `x/auth/ante/validator_tx_fee.go`, `fee.go`, `baseapp/abci_utils.go`, and BYX `app/app_config.go`. Default checker requires `fee >= ceil(local_price × gasWanted)` only when `ctx.IsCheckTx()`. Simulation skips that price check; execution still deducts the explicit fee. `ProcessProposal` validates ante without imposing each validator’s CheckTx price. Tests prove a below-minimum CheckTx rejection and successful FinalizeBlock for the same signed bytes. No global minimum-price module/custom checker was identified in byxd.

Consensus governs valid tx/signature/accounts, gas metering, denomination/state and block limits. Fee amount and gas limit are in the signed tx; gas price is a client calculation, not an independently signed field. Unused gas does not refund the fixed ante fee under this handler. Subsequent BeginBlock splits the fee collector before distribution; this is separate from mempool admission. Feegrant can change who pays, not the meaning of local price. Multiple configured minimum denoms use SDK `IsAnyGTE`, not a requirement to pay every listed denom; recommend one coordinated `ubyx` operational value.

## TX TYPE INVENTORY

| Msg (short module prefix) | Expected user | Logical writes, excluding ante | Observed events, typical | Complexity |
| --- | --- | --- | --- | --- |
| bank.MsgSend | holder | two bank balances | 12 | constant + amount bytes |
| lojas.MsgCreateMerchant | merchant owner | counter, merchant, creator index | 9 | linear stored strings; V1 has no request id |
| lojas.MsgCreateMerchantV2 | merchant owner | V1 writes + creator/request fingerprint | 9 | linear strings; bounded request id |
| lojas.MsgUpdateMerchant | owner | merchant/index updates | 8 | linear strings |
| lojas.MsgDeleteMerchant | owner | merchant/index removals | 8 | constant; V2 tombstones retained |
| lojas.MsgTransferirByx | owner/operator/admin | two merchant ledger saldos | 9 | constant; not a bank transfer |
| lojas.MsgRegistrarVenda | owner/operator | sale/counter; block/daily counters; reserve bank transfer | 14 | constant per sale; configured caps |
| payments.MsgCreatePaymentRequest | owner/operator | raw + collections records/indexes/counter/dedupe | 9 | linear memo |
| payments.MsgPayPaymentRequest | payer | bank balances; merchant saldo; paid record/indexes/dedupe | 13 | constant + stored request size |
| payments.MsgPayWithCertificate | payer/certificate owner | payment writes + certificate owner/indexes | 15 | atomic combined operation |
| certificados.MsgIssueCertificate | merchant owner | issuance charge; cert/counter/owner/merchant indexes | 13 | linear metadata |
| certificados.MsgTransferCertificate | current owner | certificate + owner index | 9 | constant + existing record size |
| certificados.MsgRevokeCertificate | issuer/merchant owner | revoked cert/reason | 9 | linear reason and existing record |
| certificados.MsgAddServiceRecord | owner/issuer | service record/count | 9 | linear details |
| cosmos.gov.v1.MsgSubmitProposal | holder/proposer | proposal/deposit/bank/queues | 15 | measured empty-message proposal only |
| cosmos.feegrant.v1beta1.MsgGrantAllowance | granter | allowance/index | 9 | simple BasicAllowance measured |

Event counts include ante/bank/SDK events, not only custom events. Payload permutations can vary them. Additional mutability: deprecated `MsgCreateLojista` rejects code 37; `MsgFaucet` is disabled by default, with admin/limits if explicitly enabled. Module `MsgUpdateParams` for lojas/payments/certificados, SDK bank/auth/staking/mint/distribution/consensus changes require authority (normally gov), not arbitrary users. Governance vote/deposit/cancel and proposal execution, SDK staking delegate/undelegate/redelegate/validator changes, distribution withdrawals, authz, group and feegrant revoke/use are present SDK paths: inventory only, successful gas NOT MEASURED in this limited product-operation study. Feesplit has no parameter Msg service: do not promise a governance price/split setter that does not exist. Future support for these unmeasured operations needs targeted cases before client enablement.

### Additional mutable paths: inventory only

| Msg/path | Expected user | Logical writes | Events | Complexity / measurement status |
| --- | --- | --- | --- | --- |
| byx.lojas.v1.MsgUpdateParams | gov authority | lojas parameter item | NOT MEASURED | supplied parameter bytes; direct unauthorized payment equivalent measured separately |
| byx.payments.v1.MsgUpdateParams | gov authority | payments parameter item | NOT MEASURED on success | supplied parameters; unauthorized path code1100 measured |
| byx.certificados.v1.MsgUpdateParams | gov authority | certificate parameter item | NOT MEASURED | supplied parameters |
| cosmos.gov.v1.MsgVote / MsgVoteWeighted | eligible voter | proposal vote | NOT MEASURED | bounded per vote plus voting options |
| cosmos.gov.v1.MsgDeposit | depositor | bank/deposit/proposal/queue state | NOT MEASURED | constant plus coin/proposal state |
| cosmos.gov.v1.MsgCancelProposal | proposer subject to policy | proposal/queues/deposits | NOT MEASURED | can depend on existing deposits |
| SDK MsgUpdateParams: gov/auth/bank/staking/mint/distribution; cosmos.consensus.v1.MsgUpdateParams | configured authority, normally gov | module parameters / consensus item | NOT MEASURED | validation and encoded parameters; proposed gas is UNKNOWN |
| Feegrant MsgRevokeAllowance | granter | allowance/index deletion | NOT MEASURED | constant allowance state |
| Feegrant UseGrantedFees (ante, no standalone payment Msg) | approved payer using granter | allowance spend/expiry state | NOT MEASURED | allowance-specific; cannot reuse BasicAllowance grant gas as use gas |
| byx.lojas.v1.MsgFaucet | configured faucet admin | reserve bank/merchant accounting and limits | NOT MEASURED | disabled by default; no public enabling recommended |
| byx.lojas.v1.MsgCreateLojista | any submitted legacy caller | none: deprecated explicit rejection37 | previously tested, not remeasured | preserve protobuf; no admission/contract changes |

## TX GAS MEASUREMENTS

81 signed transactions: 27 operations × three representative cases. Each uses a fresh MemDB, synthetic funded secp256k1 account, initialized genesis and one committed empty block. No raw scientific data. Main metadata lengths are 1,128,4096 bytes; fields without a size dimension repeat the same controlled state three times (not a production distribution). Median means median of these three cases; the 128-byte case is the illustrative “typical” payload, not an observed customer population. Bank varies amount; sale varies sale value; realistic payment payer differs from merchant owner.

Simulation uses identical signed bytes before execution, including the synthetic helper’s 81-character outer tx memo. It uses committed state, and does not verify a real wallet/RPC unsigned simulation path. Success cases execute with `ceil(simulationGas × 11/10)`; failure/replay cases use 2000000 diagnostic gas, except explicit out-of-gas at 1000. The diagnostic fee is fixed 1000ubyx, independent of local admission; FinalizeBlock is intentionally used for measurements.

| Operation | n | gasWanted range | gasUsed min | median | max observed | events typical | code(s) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| bank_send | 3 | 103590–103722 | 94169 | 94249 | 94289 | 12 | 0 |
| merchant_v1 | 3 | 81293–441763 | 73899 | 84159 | 401599 | 9 | 0 |
| merchant_v2 | 3 | 90330–461042 | 82115 | 101686 | 419126 | 9 | 0 |
| merchant_update | 3 | 79204–439674 | 72000 | 82260 | 399700 | 8 | 0 |
| merchant_delete | 3 | 71551–71551 | 65043 | 65043 | 65043 | 8 | 0 |
| lojas_transfer | 3 | 83850–83850 | 76224 | 76224 | 76224 | 9 | 0 |
| sale_cashback | 3 | 130647–130834 | 118767 | 118897 | 118937 | 14 | 0 |
| payment_create | 3 | 94152–423082 | 85589 | 94953 | 384617 | 9 | 0 |
| payment_pay | 3 | 122611–122611 | 111461 | 111461 | 111461 | 13 | 0 |
| payment_with_certificate | 3 | 141222–141222 | 128380 | 128380 | 128380 | 15 | 0 |
| ante_insufficient_funds | 3 | 2000000–2000000 | 11091 | 11091 | 11091 | 0 | 5 |
| certificate_issue | 3 | 130561–310807 | 118688 | 123828 | 282548 | 13 | 0 |
| certificate_transfer | 3 | 84512–84512 | 76826 | 76826 | 76826 | 9 | 0 |
| certificate_revoke | 3 | 78666–258912 | 71511 | 76651 | 235371 | 9 | 0 |
| certificate_service | 3 | 81506–261752 | 74093 | 79233 | 237953 | 9 | 0 |
| governance_submit | 3 | 151969–151969 | 138150 | 138150 | 138150 | 15 | 0 |
| feegrant_grant | 3 | 96425–96425 | 87656 | 87656 | 87656 | 9 | 0 |
| payment_expired | 3 | 2000000–2000000 | 70395 | 70395 | 70395 | 7 | 1102 |
| unauthorized | 3 | 2000000–2000000 | 63199 | 64499 | 104179 | 7 | 4 |
| certificate_invalid | 3 | 2000000–2000000 | 62998 | 62998 | 62998 | 7 | 18 |
| insufficient_funds | 3 | 2000000–2000000 | 67051 | 67051 | 67051 | 7 | 5 |
| invalid_address | 3 | 2000000–2000000 | 61965 | 61965 | 61965 | 7 | 7 |
| merchant_retry | 3 | 2000000–2000000 | 51630 | 53314 | 104898 | 8 | 0 |
| merchant_conflict | 3 | 2000000–2000000 | 50480 | 50480 | 50480 | 7 | 1103 |
| payment_retry | 3 | 73225–73225 | 66565 | 66565 | 66565 | 9 | 0 |
| params_unauthorized | 3 | 2000000–2000000 | 61915 | 61915 | 61915 | 7 | 1100 |
| out_of_gas | 3 | 1000–1000 | 1003 | 1003 | 1003 | 0 | 11 |

Machine-readable observations: [gas_policy_measurements.json](gas_policy_measurements.json). Successful governance parameter execution is not represented by the proposal-submission measurement. Do not extrapolate unmeasured SDK operations from it.

## PAYLOAD SIZE EFFECT

| Operation/field(s) | 1 byte gas | 128 bytes gas | 4096 bytes gas | Max status |
| --- | --- | --- | --- | --- |
| merchant_v1 | 73899 | 84159 | 401599 | No explicit field maximum |
| merchant_v2 | 82115 | 101686 | 419126 | No explicit field maximum |
| payment_create | 85589 | 94953 | 384617 | No explicit field maximum |
| certificate_issue | 118688 | 123828 | 282548 | No explicit field maximum |
| certificate_revoke | 71511 | 76651 | 235371 | No explicit field maximum |
| certificate_service | 74093 | 79233 | 237953 | No explicit field maximum |

Merchant experiment varies both name and address, so total input increases by twice the length. V2 request_id independently uses lengths 1,128,128; 128 is its actual ASCII maximum. Metadata in merchant name/address/KYC-ref, payment Msg memo and certificate notes/URI/image fields lacks a field-length cap in the audited handlers; 4096 bytes is a stress-free illustration, not “near max”. Outer signed tx memo has SDK auth max 256 characters, independent of embedded payment memo. Document hash, when provided, is 64 hexadecimal characters. Mempool default `max_tx_bytes=1048576` is node-local and is not a safe metadata allowance; block byte/gas constraints also apply. No near-1MiB processing was run. Unbounded metadata is an open policy/security consideration; this task does not add caps.

## FAILURE GAS

| Case | Stage | gasUsed range | Result code | ante fee collected (ubyx) |
| --- | --- | --- | --- | --- |
| invalid_address | message handler | 61965–61965 | 7 | 1000 |
| merchant_retry | successful idempotent message | 51630–104898 | 0 | 1000 |
| merchant_conflict | message handler | 50480–50480 | 1103 | 1000 |
| payment_retry | successful idempotent message | 66565–66565 | 0 | 1000 |
| payment_expired | message handler | 70395–70395 | 1102 | 1000 |
| unauthorized | message handler | 63199–104179 | 4 | 1000 |
| certificate_invalid | message handler | 62998–62998 | 18 | 1000 |
| insufficient_funds | message handler | 67051–67051 | 5 | 1000 |
| ante_insufficient_funds | ante | 11091–11091 | 5 | 0 |
| params_unauthorized | message handler | 61915–61915 | 1100 | 1000 |
| out_of_gas | ante | 1003–1003 | 11 | 0 |

Handler failures discard message writes but preserve successful ante fee deduction and sequence increment in an included transaction. Retry successes are charged again; merchant replay does not emit a second creation event, but ante events remain. Ante insufficient fee-payer balance collects zero; out-of-gas test fails before deduction at 1003 consumed vs 1000 wanted. Fee-too-low CheckTx rejection is not inclusion and does not permanently charge a fee; a different proposer can later include that same valid tx. Invalid recipient address here is message-stage rejection (valid signer); invalid signer/undecodable payload/signature is earlier and not measured. Handler insufficient funds means amount cannot be paid after an affordable ante fee, unlike fee-payer insufficiency. Expired payment remains rejected; no interpolation/reclassification.

## FEE FORMULA

Let decimal price `p = a/b` ubyx/gas, gas limit `L` a positive integer. `fee_ubyx = (L*a + b - 1) // b`; `fee_BYX = fee_ubyx / 1000000`. Adjustment `11/10` gives `L = (estimatedGas*11 + 9)//10`. Use big integers/rationals or bounded exact decimal (SDK precision 18 fractional digits), never binary float. Example `L=100001`, `p=0.02=1/50`: `ceil(2000.02)=2001ubyx=0.002001BYX`. Client-side ceilings may slightly increase realized price. This is the total network ante fee; payment principal, governance deposits, cashback and issuance charge are separate. Certificate issue additionally charges 1499ubyx=0.001499BYX to its module, not to the feesplit fee collector. Legacy source comment asserting fiat equivalence is not a monetary contract or price assumption and remains unchanged.

## GAS LIMIT STRATEGY

Fixed 200000 SDK default fails measured large metadata (e.g. V2 419126 gas), while fixed 300000 fails the large merchant case too. Always re-simulate the exact messages/memo/account/sequence state for future app TX; validate response, apply reviewed bounded adjustment, compute exact total fee, check balances/caps, confirm, then sign. Existing CLI adjustment uses float64 and truncation (`client/tx/tx.go:165`); it is not the desired exact arithmetic contract for the future app. Fixed fees combined with auto gas do not ensure minimum gas price. No per-Msg hardcoded fallback proposed.

## GAS ADJUSTMENT

Max observed execution/simulation ratio across successful non-replay cases: `0.9999928422991489493688100799515185062356` (execution is slightly lower, by 3 gas in this fixture). All 51 such cases executed successfully using 1.10× with integer ceiling. **Recommend 1.10× for a controlled testnet/client-design starting envelope, subject to review**, instead of copying existing 1.3 automatically. 1.2/1.3/1.5 are not empirically necessary here. This proves fixed-state sufficiency only: no concurrent request growth, realistic unsigned RPC simulation, multikey/multimsg, multisig, feegrant-funded execution or production state drift was measured. A production-wide “safe adjustment” is NOT ESTABLISHED. Refresh simulation on sequence/state changes; fail closed if a relevant state race cannot be bounded. Reserve a configurable reviewed margin; never silently increase it after failure.

## LOW/BASE/HIGH SCENARIOS

| Scenario | ubyx/gas | gas=100000 fee ubyx | BYX |
| --- | --- | --- | --- |
| LOW | 0.01 | 1000 | 0.001 |
| BASE | 0.02 | 2000 | 0.002 |
| HIGH | 0.05 | 5000 | 0.005 |

These are review candidates selected to bracket the validator-heterogeneity examples, not estimated market-clearing prices or proof of validator profitability. BASE=0.02 is a modest coordination candidate; existing 0.025 deployment policy is not overwritten. Monetary valuation, demand, operator costs and adversary budgets are unavailable.

## COST PER TX

| Operation | Case | gasUsed | gas limit tested (1.10×) | LOW ubyx / BYX | BASE ubyx / BYX | HIGH ubyx / BYX |
| --- | --- | --- | --- | --- | --- | --- |
| bank_send | typical | 94249 | 103678 | 1037 / 0.001037 | 2074 / 0.002074 | 5184 / 0.005184 |
| bank_send | largest observed payload | 94289 | 103722 | 1038 / 0.001038 | 2075 / 0.002075 | 5187 / 0.005187 |
| merchant_v2 | typical | 101686 | 111858 | 1119 / 0.001119 | 2238 / 0.002238 | 5593 / 0.005593 |
| merchant_v2 | largest observed payload | 419126 | 461042 | 4611 / 0.004611 | 9221 / 0.009221 | 23053 / 0.023053 |
| payment_create | typical | 94953 | 104452 | 1045 / 0.001045 | 2090 / 0.00209 | 5223 / 0.005223 |
| payment_create | largest observed payload | 384617 | 423082 | 4231 / 0.004231 | 8462 / 0.008462 | 21155 / 0.021155 |
| payment_pay | typical | 111461 | 122611 | 1227 / 0.001227 | 2453 / 0.002453 | 6131 / 0.006131 |
| payment_pay | largest observed payload | 111461 | 122611 | 1227 / 0.001227 | 2453 / 0.002453 | 6131 / 0.006131 |
| certificate_issue | typical | 123828 | 136215 | 1363 / 0.001363 | 2725 / 0.002725 | 6811 / 0.006811 |
| certificate_issue | largest observed payload | 282548 | 310807 | 3109 / 0.003109 | 6217 / 0.006217 | 15541 / 0.015541 |

Largest observed payload is a reasonable 4KiB illustration for these strings, not an upper bound or customer worst case. Bank/pay three cases have nearly identical size; their maxima do not cover worst-case recipient/account/merchant/request state. Issuance total user cost adds 0.001499BYX to each issue row; payment principal is excluded. Unbounded input makes a universal worst-case fee unavailable; future client size/gas caps must be reviewed explicitly.

## FIAT SENSITIVITY TABLE

| Typical operation | Scenario | Fee BYX | R$ if BYX=.01 | R$ if BYX=.10 | R$ if BYX=1 | R$ if BYX=10 |
| --- | --- | --- | --- | --- | --- | --- |
| bank_send | LOW | 0.001037 | 0.00001037 | 0.0001037 | 0.001037 | 0.01037 |
| bank_send | BASE | 0.002074 | 0.00002074 | 0.0002074 | 0.002074 | 0.02074 |
| bank_send | HIGH | 0.005184 | 0.00005184 | 0.0005184 | 0.005184 | 0.05184 |
| merchant_v2 | LOW | 0.001119 | 0.00001119 | 0.0001119 | 0.001119 | 0.01119 |
| merchant_v2 | BASE | 0.002238 | 0.00002238 | 0.0002238 | 0.002238 | 0.02238 |
| merchant_v2 | HIGH | 0.005593 | 0.00005593 | 0.0005593 | 0.005593 | 0.05593 |
| payment_create | LOW | 0.001045 | 0.00001045 | 0.0001045 | 0.001045 | 0.01045 |
| payment_create | BASE | 0.00209 | 0.0000209 | 0.000209 | 0.00209 | 0.0209 |
| payment_create | HIGH | 0.005223 | 0.00005223 | 0.0005223 | 0.005223 | 0.05223 |
| payment_pay | LOW | 0.001227 | 0.00001227 | 0.0001227 | 0.001227 | 0.01227 |
| payment_pay | BASE | 0.002453 | 0.00002453 | 0.0002453 | 0.002453 | 0.02453 |
| payment_pay | HIGH | 0.006131 | 0.00006131 | 0.0006131 | 0.006131 | 0.06131 |
| certificate_issue | LOW | 0.001363 | 0.00001363 | 0.0001363 | 0.001363 | 0.01363 |
| certificate_issue | BASE | 0.002725 | 0.00002725 | 0.0002725 | 0.002725 | 0.02725 |
| certificate_issue | HIGH | 0.006811 | 0.00006811 | 0.0006811 | 0.006811 | 0.06811 |

Hypothetical sensitivity only; no BYX price prediction/peg. For issuance, add separately R$0.00001499 / 0.0001499 / 0.001499 / 0.01499 for its module charge under these four assumptions.

## ANTI-SPAM TABLE

| Tx proxy | Scenario | fee ubyx/tx | 100 tx BYX | 1000 | 10000 | 100000 |
| --- | --- | --- | --- | --- | --- | --- |
| merchant_delete | LOW | 716 | 0.0716 | 0.716 | 7.16 | 71.6 |
| merchant_delete | BASE | 1432 | 0.1432 | 1.432 | 14.32 | 143.2 |
| merchant_delete | HIGH | 3578 | 0.3578 | 3.578 | 35.78 | 357.8 |
| bank_send | LOW | 1037 | 0.1037 | 1.037 | 10.37 | 103.7 |
| bank_send | BASE | 2074 | 0.2074 | 2.074 | 20.74 | 207.4 |
| bank_send | HIGH | 5184 | 0.5184 | 5.184 | 51.84 | 518.4 |

Merchant delete is a cheaper observed successful operation, but repeated deletes need distinct existing merchants; funding/preparation not included. Repeated MsgSend is the transferable spam proxy. The table prices successful transactions only, not an exhaustive minimum-cost attack. Fees do not protect decode/CheckTx/RPC work, invalid pre-ante transactions or an accommodating low-price proposer. Fee-only DDoS resistance and “economically useful” fiat costs cannot be concluded without value, resource limits and threat budgets.

## FEESPLIT ECONOMICS

| BASE typical tx | fee ubyx | distribution | treasury | burn | 2% community (decimal ubyx) | 98% reward pool |
| --- | --- | --- | --- | --- | --- | --- |
| bank_send | 2074 | 1245 | 622 | 207 | 24.9 | 1220.1 |
| merchant_v2 | 2238 | 1344 | 671 | 223 | 26.88 | 1317.12 |
| payment_create | 2090 | 1254 | 627 | 209 | 25.08 | 1228.92 |
| payment_pay | 2453 | 1473 | 735 | 245 | 29.46 | 1443.54 |
| certificate_issue | 2725 | 1636 | 817 | 272 | 32.72 | 1603.28 |

Actual keeper floors treasury30% and burn10%, leaving the remainder for distribution. The keeper applies this to the **aggregate fee-collector balance at BeginBlock**, not each tx independently: rows illustrate isolated aggregates. Distribution community tax 2% acts inside that remainder. In ideal divisible amounts, fees yield 30% treasury,10% burn,1.2% community,58.8% validator/delegator ecosystem before commission/power allocation; not 60% sent directly to a validator wallet. Commissions, voting participation, withdrawals/decimal dust and inflation can change realized individual rewards. Fee-only projections below exclude inflation and certificate module charges; mint executes before feesplit, so real fee-collector accounting must separate minted tokens. Existing conservation test proves 1000→600/300/100→12 community/588 rewards with one participating validator.

## ROUNDING

| Aggregate ubyx | treasury | burn | distribution remainder | community decimal | reward pool decimal |
| --- | --- | --- | --- | --- | --- |
| 1 | 0 | 0 | 1 | 0.02 | 0.98 |
| 2 | 0 | 0 | 2 | 0.04 | 1.96 |
| 3 | 0 | 0 | 3 | 0.06 | 2.94 |
| 4 | 1 | 0 | 3 | 0.06 | 2.94 |
| 9 | 2 | 0 | 7 | 0.14 | 6.86 |
| 10 | 3 | 1 | 6 | 0.12 | 5.88 |
| 11 | 3 | 1 | 7 | 0.14 | 6.86 |
| 100 | 30 | 10 | 60 | 1.2 | 58.8 |
| 1000 | 300 | 100 | 600 | 12 | 588 |

All aggregate splits above are checked against the actual keeper. Treasury first becomes nonzero at `ceil(10000/3000)=4ubyx`; burn at `ceil(10000/1000)=10ubyx`. Both nonzero requires aggregate ≥10ubyx. Exact integer 60/30/10 proportions occur at multiples of 10, not arbitrary fees. At 11, remainder differs from nominal60%. Many individually tiny fees can accumulate and split correctly; a per-tx floor is not required by the aggregate algorithm. A ≥10ubyx **aggregate rounding threshold** is mathematical, not a sufficient anti-spam/economic floor. No new floor applied. Decimal community rewards persist until withdrawal/truncation; do not round 2% immediately to an integer here.

## BLOCK CAPACITY

Historical LOCAL_QA genesis and CometBFT 0.38.17 defaults: max_bytes=22020096 (21MiB), max_gas=-1 (unlimited). Repo bootstrap p2p sets timeout_commit=4s; historical single-validator QA used2s; Comet default1s. Timeout is not an observed guaranteed block interval. No live network consensus parameters/latency accessed. Thus no finite **current gas-bound** tx/block estimate is possible. For a future reviewed gas budget G, proposer selection/ProcessProposal bounds sum(gasWanted); an execution-bound approximation uses gasUsed and must account for block overhead.

| Operation | typical gasUsed | typical gasWanted | signed tx bytes | byte-only optimistic ceiling floor(21MiB/txBytes) |
| --- | --- | --- | --- | --- |
| bank_send | 94249 | 103678 | 390 | 56461 |
| merchant_v2 | 101686 | 111858 | 732 | 30082 |
| payment_create | 94953 | 104452 | 485 | 45402 |
| payment_pay | 111461 | 122611 | 343 | 64198 |
| certificate_issue | 123828 | 136215 | 508 | 43346 |

Byte ceilings ignore header/commit/evidence/protobuf overhead and CPU/storage/latency; they are not throughput guarantees. Larger state/payload shrinks capacity. No stress or finite gas-limit recommendation derived from this test.

## THROUGHPUT SCENARIOS

Explicit scenario only: 4s/block, equal-count basket of the five typical main tx types, BASE0.02, average fee `2316ubyx/tx`. Fractional average models a mixed basket; not a fractional tx fee. Repeated unchanged 128-byte payloads, no inflation/module charges. Neither actual chain throughput nor capacity claim. Nominal allocations below ignore ≤1ubyx-per-split aggregate integer rounding; tax/reward decimal accounting remains as described.

| Usage | tx/block | tx/min | fee BYX/h | treasury/h | burn/h | distribution/h | community/h | reward pool/h | fee BYX/day | treasury/day | burn/day | distribution/day | community/day | reward pool/day |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| light | 1 | 15 | 2.0844 | 0.62532 | 0.20844 | 1.25064 | 0.0250128 | 1.2256272 | 50.0256 | 15.00768 | 5.00256 | 30.01536 | 0.6003072 | 29.4150528 |
| medium | 10 | 150 | 20.844 | 6.2532 | 2.0844 | 12.5064 | 0.250128 | 12.256272 | 500.256 | 150.0768 | 50.0256 | 300.1536 | 6.003072 | 294.150528 |
| high | 100 | 1500 | 208.44 | 62.532 | 20.844 | 125.064 | 2.50128 | 122.56272 | 5002.56 | 1500.768 | 500.256 | 3001.536 | 60.03072 | 2941.50528 |


## LOCAL_QA POLICY

Recommend 0ubyx only for disposable TEST ONLY fixtures that specifically isolate gas/feesplit/functionality, and a separate nonzero CheckTx test as executed here. Historical QA0.001 remains untouched. No zero copied into deployment/Keplr production defaults.

## DEVNET POLICY

Review candidate: 0.001ubyx/gas for a strictly private access-controlled developer net, inexpensive but exercises nonzero admission. 0 permitted only in clearly disposable QA, not as public endpoint policy. Existing private deployment examples remain0.025 until a separate authorized change/coordination. No assumption that private gate authorizes TX.

## PUBLIC TESTNET POLICY

Review candidate minimum0.02ubyx/gas, coordinated among ingress/proposers; default client Standard0.02. Fake test tokens and monitored faucet/access limits, not economic production evidence. LOW0.01 is comparison only and would fail a0.02 node; do not expose that incompatible LOW as an accepted public-testnet default. Keplr proposed0.02/0.025/0.05 so every step meets the coordinated minimum.

## FUTURE PRODUCTION POLICY

Candidate for review only: coordinated local minimum0.02ubyx/gas, Standard0.025, high0.05. Do not deploy until operator cost/value/security budgets, actual finite resource strategy and drift/simulation tests are reviewed. Validator profitability has NOT been established. If retaining today’s deployment minimum0.025, wallet low must be ≥0.025 (e.g.0.025/0.03/0.05); approval must choose one coherent network profile rather than mixing this alternative with0.02. No production floor, gas block limit or final economics chosen here.

## KEPLR LOW/AVG/HIGH

Proposed common-denom ubyx decimal strings: privateDEVNET0.001/0.002/0.005; publicTESTNET and proposedPRODUCTION0.02/0.025/0.05. The LOW/BASE/HIGH comparison0.01/0.02/0.05 is a sensitivity range, not the Keplr ladder. 6 coinDecimals changes display BYX, not price unit. Conversion must preserve exact decimal; CosmJS/Keplr adapter behavior should be tested before app TX. Existing zeros untouched.

## VALIDATOR CONFIG GUIDANCE

| tx price ubyx/gas | node min .01 | node min .02 | node min .05 |
| --- | --- | --- | --- |
| .01 | admit | reject | reject |
| .02 | admit | admit | reject |
| .05 | admit | admit | admit |

For a100000-gas tx, compare1000/2000/5000ubyx respectively (ceil for other limits). Divergent minima cause divergent mempools/rechecks and limited propagation: a high-min ingress node rejects before forwarding, whereas a low-min proposer may include a tx that all validators accept under consensus ante rules. Proposer mempool policies affect inclusion, not a new consensus threshold. High gas price may influence naive SDK priority but never guarantees prompt inclusion. Publish network/denom/version/activation height and validator acknowledgement for one off-chain operational baseline; retain independent node ownership. Monitor rejected fees; coordinate wallet changes before/minimum activation. Never imply the app can override validators.

## FEE UX CONTRACT

Future normalized errors: FEE_TOO_LOW (known CheckTx fee rejection), GAS_ESTIMATION_FAILED (invalid/offline/failed simulation), OUT_OF_GAS (included tx exceeds gas limit), INSUFFICIENT_FUNDS (fee and/or principal/module charge). Preserve internal codes and tx hash for support, display a concise translated message, never raw node errors. Standard default with Advanced gasWanted, price ubyx/gas, estimated/max network fee BYX and separate issuance charge/principal. Show6decimal fee precision; never round a nonzero fee to0.00. Explain protocol allocation60% staking ecosystem/30% treasury/10%burn, noting aggregate integer rounding and community tax inside distribution. No claim of a direct60% validator wallet transfer. No UI code added.

## MAX FEE SAFETY

Review-only starting model: final adjusted gas ≤2000000, automatic network fee ceiling50000ubyx=0.05BYX. Typical BASE fees are far below this; the largest observed V2 also fits (HIGH=23053ubyx, so the proposed fee cap is about2.17× that observation; gas cap about4.34× its tested limit). These are client-review caps, not empirically proven consensus/economic maxima. Above the automatic cap, fail closed and require a separate explicit advanced limit review/re-simulation/confirmation before signing; never silently raise it. Absolute client gas bound remains enforced. User sees maximum fixed network fee, principal and module charges before signing. Review production cap against token valuation/resource budgets. These constants exist only in a test-only model, not in the app/node.

## SIMULATION FAILURE POLICY

Offline, timeout, malformed/non-integer/negative/zero/absurd gas, unsupported denom or chain identity mismatch → GAS_ESTIMATION_FAILED, no signing/broadcast and no arbitrary per-Msg fallback. Refresh account number/sequence and exact payload, bind result to approved chain/node and short validity window; do not trust an adversarial node to set price/caps. Successful simulate is not guaranteed future execution: state can change. Validate bounded exact calculation and balances after final fee selection. A simulation of merchant replay must see the original creation; pre-creation estimation is not a replay estimate (replay simulation is deliberately unreported here).

## SIGNING DEPENDENCIES

For the SDK direct sign document: chain_id, account_number, serialized TxBody (messages/type URLs/fields, memo, timeout/extension options) and AuthInfo (signer public keys/modes/sequences and fee coins/gasLimit/payer/granter) affect signed bytes. Signature gas-price decision is represented by selected fee and gas limit, not a standalone price field. Resolve chain/account/sequence → simulate exact payload → validate bounded gas and final fee → user approval → sign → broadcast. Any material change requires updated review/signature; no signing integration implemented.

## IDEMPOTENCY / RETRY NOTES

Unknown broadcast/timeout: retain exact signed bytes/hash, sequence and opaque V2 request_id; reconcile committed tx hash, account sequence and chain results before retry decisions. Do not invent a new request_id or automatically sign/broadcast another transaction. Re-submitting identical bytes may encounter duplicate mempool/hash or consumed sequence; do not assume success/failure from timeout alone. If eventual retry needs a new sequence/signature, reuse V2 request_id and identical immutable payload; conflict1103 remains a conflict, and even successful replay charges another fee.

Payments create dedupes `(merchantID,amount,memo)` while the matching request is pending/unexpired; it has no V2-style client opaque ID and excludes expiry from its fingerprint. Reconcile the numeric request id/chain status before retry. After paid/expired a new create can produce a new request even with the same fields, so blindly resubmitting is unsafe. Payment pay/PayWithCertificate must reconcile payment/certificate status before any retry. No new retry behavior or contract changes.

## GAS PARAM OWNERSHIP / CHANGE MANAGEMENT

| Owner/layer | Values | Change mechanism |
| --- | --- | --- |
| Consensus/on-chain | block max_bytes/max_gas; auth gas costs/memo/signature limits; distribution tax; module params | Existing authority/governance routes, or upgrade where no route exists |
| Node-local | minimum-gas-prices, mempool max_tx_bytes, timeouts/endpoint/rate limits | Operator config coordination; process rollout separately authorized |
| App/client | reviewed price profile, simulation validity, exact adjustment, gas/fee caps, user approval | Versioned client config + explicit review |
| Wallet/Keplr | ubyx price steps and BYX decimals/chain identity | Aligned wallet suggestion/config rollout |
| Feesplit | on-chain keeper params, currently no Msg update RPC | Do not fake a governance setter; separate approved contract/upgrade work |

A network operational document coordinates independent values; it is not a fake single consensus source of truth. Off-chain minimum changes do not require/provide on-chain governance enforcement. On-chain parameters and app fee presentation must use their actual change authority. No configuration changed.

## SECURITY BOUNDS

SDK tx gas is uint64, bounded at MaxGasWanted=2^63−1 in `types/tx/types.go`, preventing the int64 gas conversion overflow in the default checker. A typed uint field does not replace rejecting negative textual/user inputs before conversion. Negative/null fees rejected by ValidateBasic; valid denomination/coins and payer/granter are checked. SDK integer math uses bounded big ints; client must bound inputs before multiplication, avoid uint overflow and binary floating point, ceiling exact decimal, permit only expected ubyx, and reject >18 decimal price precision.

Test-only model uses big.Int/big.Rat and explicit estimate/adjusted-gas/total-fee caps; zero price is only permitted for designated QA, not public profile. No universal global denom restriction can be inferred from local admission (zero fee/other coins may be consensus-valid), so app enforces its own reviewed profile. Malicious simulation cannot raise client caps; negative/NaN/exponent/rational-string formats must not reach signing. Unbounded metadata is not repaired here: future client per-field/serialized-size bounds are needed, and any on-chain cap requires separate authorization. Full SDK negative-fee/gas-maximum wire tests were not added; the local source behavior was audited.

## TESTS

Executed targeted Go tests: `GOMAXPROCS=2 nice -n 10 go test -mod=readonly -p 1 -count=1 -timeout=3m ./app -run '^Test(GasPolicy|FeesplitDistributionConservation)' -v`. Final targeted rerun: PASS, app package11.463s; no full suite. Measurements81; CheckTxzero/below/exact/above4 (all also finalized); tiny fees9 real-keeper checks; exact decimal/cap malformed/zero/huge/negative/denom/rounding/client-fee cases; existing real distribution conservation. Known handler failures/idempotent retries exercised with explicit result assertions. First draft failed because CheckTx state was not committed; fixture corrected with committed empty block before final measurement. No failed draft data used. No full Go suite, app UI, node/runtime QA, production deployment, scientific processing or real signing/keychain access.

## CODE CHANGED / FILES / COMMITS

Production CODE CHANGED=false. Added test-only `app/gas_policy_test.go`; documentation `docs/gas_policy_foundation.md`; synthetic observations `docs/gas_policy_measurements.json`. Existing unrelated modified/untracked files preserved. COMMITS=none; push=none. No node was started or left running. Policy/configs unapplied.

## DECISION OUTPUT

GAS POLICY: **READY_FOR_REVIEW** (price profiles/economics/client-design candidates, not an approved production policy).

TX APP ARCHITECTURE: **READY_TO_DESIGN** (fail-closed contracts and dependency order identified; no TX implementation/activation).

Remaining approval/data needs before production TX: choose coordinated network price/Keplr profile, caps and metadata limits; validate actual unsigned simulation/signing, multisig/feegrant/multimsg and state races; measure unenabled SDK mutations individually; review network resource ceiling and operator/adversary economics. Production gas-adjustment safety and validator profitability remain unestablished. Stop here; no application of final policy.

Measurement provenance: fixture time `1700000001` is synthetic, not network wall-clock state. Three controlled cases per operation do not establish production percentiles.
