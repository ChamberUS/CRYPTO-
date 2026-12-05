# BYX GAS POLICY — FINAL TECHNICAL CLOSURE

2026-10-07. Documentation only. No production/config/test source change, signing, TX integration, node, stress or push. The approved foundation and its measurements remain unchanged. Monetary unit: 1000000ubyx=1BYX.

## FEE ROUNDING RULE

**CEIL**, applied to the exact product `gasLimit × gasPrice`, in both Cosmos SDK0.53.3 client `client/tx/factory.go:352–358` and default CheckTx fee checker `x/auth/ante/validator_tx_fee.go:39–43`. The final `RoundInt()` operates on an already integral `Ceil()` result, so it introduces no banker’s/floor rounding. Explicit `--fees` supplies an already integral amount; it does not automatically repair an underpayment.

An ephemeral offline Go probe actually called SDK `Factory.WithGasPrices(...).BuildUnsignedTx` using a synthetic MsgSend and compared the returned fee to the installed checker’s decimal expression in30 cases. It constructed unsigned bytes only: no signer, wallet, node, broadcast or chain writes. Examples: `94249×0.020=1884.98→1885ubyx`; `94249×0.025=2356.225→2357`; `94249×0.050=4712.45→4713`. Price0.020 vs0.02 is identical. Raising gas after setting an explicit fixed fee can trigger FEE_TOO_LOW.

With price `a/b` ubyx/gas and limitL, `fee=(L*a+b−1)//b`. Positive integer arithmetic and bounded exact decimal with at most18 fractional digits reproduce the SDK for these profiles. Never calculate fee from gasUsed when the signed gasLimit is larger. There is no automatic fee refund for unused gas in the current default ante handler.

## CORRECTED FEE TABLE

Reference cost comparison requested over the measured typical gasUsed. **Here “gas” is hypothetically the fee-setting gasLimit with exactly that value**, not the recommended signing limit. These15 products are included in the real SDK client probe.

| Operation | gas reference | Mode | ubyx/gas | raw decimal ubyx | integer ubyx | BYX display |
| --- | --- | --- | --- | --- | --- | --- |
| MsgSend | 94249 | LOW | 0.020 | 1884.98 | 1885 | 0.001885 |
| MsgSend | 94249 | STANDARD | 0.025 | 2356.225 | 2357 | 0.002357 |
| MsgSend | 94249 | HIGH | 0.050 | 4712.45 | 4713 | 0.004713 |
| CreateMerchantV2 | 101686 | LOW | 0.020 | 2033.72 | 2034 | 0.002034 |
| CreateMerchantV2 | 101686 | STANDARD | 0.025 | 2542.15 | 2543 | 0.002543 |
| CreateMerchantV2 | 101686 | HIGH | 0.050 | 5084.3 | 5085 | 0.005085 |
| CreatePayment | 94953 | LOW | 0.020 | 1899.06 | 1900 | 0.001900 |
| CreatePayment | 94953 | STANDARD | 0.025 | 2373.825 | 2374 | 0.002374 |
| CreatePayment | 94953 | HIGH | 0.050 | 4747.65 | 4748 | 0.004748 |
| PayPayment | 111461 | LOW | 0.020 | 2229.22 | 2230 | 0.002230 |
| PayPayment | 111461 | STANDARD | 0.025 | 2786.525 | 2787 | 0.002787 |
| PayPayment | 111461 | HIGH | 0.050 | 5573.05 | 5574 | 0.005574 |
| IssueCertificate | 123828 | LOW | 0.020 | 2476.56 | 2477 | 0.002477 |
| IssueCertificate | 123828 | STANDARD | 0.025 | 3095.7 | 3096 | 0.003096 |
| IssueCertificate | 123828 | HIGH | 0.050 | 6191.4 | 6192 | 0.006192 |

The foundation already used ceil; this closure aligns the price columns with approved Keplr candidates and makes decimal/integer values explicit. The prior LOW/BASE/HIGH0.01/0.02/0.05 sensitivity remains a historical comparison, not the new wallet ladder.

Actual 1.10× signed limits from the existing controlled run were based on simulationGas, slightly above gasUsed. Their fee products are also verified by the SDK probe:

| Operation | gasLimit measured | LOW raw → integer / BYX | STANDARD raw → integer / BYX | HIGH raw → integer / BYX |
| --- | --- | --- | --- | --- |
| MsgSend | 103678 | 2073.56 → 2074 / 0.002074 | 2591.95 → 2592 / 0.002592 | 5183.9 → 5184 / 0.005184 |
| CreateMerchantV2 | 111858 | 2237.16 → 2238 / 0.002238 | 2796.45 → 2797 / 0.002797 | 5592.9 → 5593 / 0.005593 |
| CreatePayment | 104452 | 2089.04 → 2090 / 0.002090 | 2611.3 → 2612 / 0.002612 | 5222.6 → 5223 / 0.005223 |
| PayPayment | 122611 | 2452.22 → 2453 / 0.002453 | 3065.275 → 3066 / 0.003066 | 6130.55 → 6131 / 0.006131 |
| IssueCertificate | 136215 | 2724.3 → 2725 / 0.002725 | 3405.375 → 3406 / 0.003406 | 6810.75 → 6811 / 0.006811 |

Network fee only. IssueCertificate additionally charges1499ubyx=0.001499BYX to its module; payment principal, governance deposit and other business charges remain separate. These fees are not a fiat price/peg.

## MAX FEE ANALYSIS

`2000000×0.050=100000ubyx=0.100000BYX`, so a2M gas ceiling and0.05BYX fee ceiling cannot both be reachable at every mode. They can coexist as independent constraints; they are not permission to spend their unconstrained product.

| Alternative | Result | Trade-off |
| --- | --- | --- |
| A: absolute network fee cap0.10BYX | 2M gas permitted at HIGH | Doubles user exposure vs earlier0.05 proposal; cannot justify merely to fit gas cap |
| B: price-dependent maxGas | min(globalGasCap,floor(feeCap/price)) | Makes budget ceiling visible; still must reject if required adjusted gas exceeds it |
| C: fixed0.05BYX fee dominates + global2M gas cap | HIGH effective limit1M; STANDARD2M; LOW2M | Preserves both independent safety bounds; recommended |
| D: personal budget ≤ reviewed global automatic budget | Same rule asC, user may choose a lower fee cap | Useful extension; no node-response override or automatic cap escalation |


## MAX FEE RECOMMENDATION

**RecommendC with optional lower user budgetD**, as a proposed app safety contract, not an applied/approved production constant. Automatic maximum network fee50000ubyx=0.050000BYX; global adjusted-gas ceiling2000000.

| Mode | price ubyx/gas | fee-cap-derived gas | effective max gas | fee at effective ceiling |
| --- | --- | --- | --- | --- |
| LOW | 0.020 | 2500000 | 2000000 | 0.040000 |
| STANDARD | 0.025 | 2000000 | 2000000 | 0.050000 |
| HIGH | 0.050 | 1000000 | 1000000 | 0.050000 |

If the adjusted limit does not fit, stop before signing. Do not clamp it downward, reduce adjustment silently, raise fee cap, change mode or broadcast a guessed fallback. Offer an explicit revised lower-price mode that still meets minimum, or a separate advanced-budget review under an approved policy; re-simulate/review before signing. The largest observed4KiB V2 case fits all three modes with1.10×; unknown larger metadata/state may not. Above-cap workflow is not authorized by this report.

## MAX FEE SAFETY MODEL

The future algorithm is fail closed:

1. Resolve approved chain/node/denom, typed messages/memo, account number and sequence. Reject unsupported modes, oversized/unbounded user inputs beyond a separately reviewed client policy, malformed data or mismatched chain.
2. Simulate the exact intended transaction using the intended signer/payer/granter shape. `estimatedGas=E` is a positive bounded integer; offline/error/zero/malformed/negative/absurd response stops the flow. It is not the signed limit.
3. Read approved adjustment `a/b`; compute `gasLimit=L=ceil(E*a/b)` with checked big integers. Enforce globalL≤2000000. Estimate bound alone is insufficient: adjustedL must fit.
4. Choose exact priceP from the approved LOW/STANDARD/HIGH profile before signing. PublicP≥0.020ubyx/gas; reject arbitrary/high/malicious-node supplied price. Choose approved user maximumM≤50000ubyx for the automatic flow.
5. Compute `allowedGas=min(2000000,floor(M/P))`, `EstimatedFee=ceil(L*P)`. RequireL≤allowedGas and fee≤M; otherwise stop. Never clamp L below the required adjusted result. At P=0 only designated LOCAL_QA skips division and charges0; public profiles reject it.
6. Check spendable bank balance against fixed network fee plus payment principal/module charge as applicable. Keep `MaximumFee=M` distinct from the selected fee. Present exact maximum exposure and business charges before approval.
7. Refresh simulation/account data if state/sequence/payload has changed or validity cannot be established. Bind user approval to chain/messages/memo/account/sequence/gas/fee/payer/granter. Any material revision invalidates the prior approval/signature.
8. Sign only after all checks/approval. Included tx normally charges the fixed selected network fee on successful ante, even when later message execution fails or uses less gas. `maxFeeUserWillPay` is an enforced client budget, not a field guaranteeing network inclusion or refund.

No backend/wallet can supply an unreviewed override. If configured adjustment/caps/size/validity-window policy is absent, the implementation must remain fail closed.

## GAS ADJUSTMENT TABLE

Arithmetic comparison over the measured gasUsed, as requested. Actual implementation estimates from simulationGas; the prior run’s simulation was3gas above actual consumption, so its1.10× signed limits differ by3–4gas from this reference table. Headroom is gasLimit−gasUsed; fees are fixed Standard0.025 costs with ceil. No new execution benchmark or adjustment sweep was run.

| Operation | gasUsed | adjustment | gasLimit | absolute headroom gas | STANDARD fee ubyx | BYX |
| --- | --- | --- | --- | --- | --- | --- |
| MsgSend | 94249 | 1.10 | 103674 | 9425 | 2592 | 0.002592 |
| MsgSend | 94249 | 1.15 | 108387 | 14138 | 2710 | 0.002710 |
| MsgSend | 94249 | 1.20 | 113099 | 18850 | 2828 | 0.002828 |
| MsgSend | 94249 | 1.25 | 117812 | 23563 | 2946 | 0.002946 |
| MsgSend | 94249 | 1.30 | 122524 | 28275 | 3064 | 0.003064 |
| CreateMerchantV2 | 101686 | 1.10 | 111855 | 10169 | 2797 | 0.002797 |
| CreateMerchantV2 | 101686 | 1.15 | 116939 | 15253 | 2924 | 0.002924 |
| CreateMerchantV2 | 101686 | 1.20 | 122024 | 20338 | 3051 | 0.003051 |
| CreateMerchantV2 | 101686 | 1.25 | 127108 | 25422 | 3178 | 0.003178 |
| CreateMerchantV2 | 101686 | 1.30 | 132192 | 30506 | 3305 | 0.003305 |
| CreatePayment | 94953 | 1.10 | 104449 | 9496 | 2612 | 0.002612 |
| CreatePayment | 94953 | 1.15 | 109196 | 14243 | 2730 | 0.002730 |
| CreatePayment | 94953 | 1.20 | 113944 | 18991 | 2849 | 0.002849 |
| CreatePayment | 94953 | 1.25 | 118692 | 23739 | 2968 | 0.002968 |
| CreatePayment | 94953 | 1.30 | 123439 | 28486 | 3086 | 0.003086 |
| PayPayment | 111461 | 1.10 | 122608 | 11147 | 3066 | 0.003066 |
| PayPayment | 111461 | 1.15 | 128181 | 16720 | 3205 | 0.003205 |
| PayPayment | 111461 | 1.20 | 133754 | 22293 | 3344 | 0.003344 |
| PayPayment | 111461 | 1.25 | 139327 | 27866 | 3484 | 0.003484 |
| PayPayment | 111461 | 1.30 | 144900 | 33439 | 3623 | 0.003623 |
| IssueCertificate | 123828 | 1.10 | 136211 | 12383 | 3406 | 0.003406 |
| IssueCertificate | 123828 | 1.15 | 142403 | 18575 | 3561 | 0.003561 |
| IssueCertificate | 123828 | 1.20 | 148594 | 24766 | 3715 | 0.003715 |
| IssueCertificate | 123828 | 1.25 | 154785 | 30957 | 3870 | 0.003870 |
| IssueCertificate | 123828 | 1.30 | 160977 | 37149 | 4025 | 0.004025 |


## GAS ADJUSTMENT RECOMMENDATION

**TESTNET candidate1.10×**: the prior controlled actual execution demonstrated this margin for all its successful non-replay cases, including large illustrative payloads. Retain only in a limited supported message/signer envelope with exact-payload simulation, state refresh and the fail-closed caps. This is a recommendation awaiting approval, not a calibration of production concurrency.

**PRODUCTION experimental candidate1.20× for POST-CAPTURE QA**, not an approved or proven safe multiplier. It budgets20% over estimate rather than10%; the comparison shows that extra reserve without choosing it solely to minimize fees. There is no evidence that1.15/1.20/1.25/1.30 are statistically safer under actual chain drift;1.20 is an explicit trial reserve, to be accepted/rejected from drift tests. A definitive production-safe adjustment remains unestablished.

State changes can enlarge stored records/index scans, consume sale limits, expire/pay requests, invalidate ownership or make a simulated success fail. Higher gas does not fix changed authorization/status. Ante differs for signed vs unsigned simulation, public-key initialization, account sequence, multiple signers/multisig, fee payer/granter and multi-message TX. Payload variation must be present in the simulation; simulation of one payload cannot authorize another. No finite percentage is proof against unbounded metadata/state change. The same caps apply at every multiplier: refusal is safer than silent fallback. Reconcile timeout/unknown inclusion before retry and preserve the same V2 request_id.

## CURRENT BLOCK GAS SEMANTICS

| Layer | Audited behavior | Does not imply |
| --- | --- | --- |
| Block bytes | CometBFT0.38.17/default and historical QA snapshot22020096bytes (21MiB); header/commit/evidence subtract available tx budget | A CPU/gas bound or guaranteed block latency |
| CometBFT consensus parameters | block max_gas=-1 in current documented snapshot/default; consensus parameter when finite | Validator minimum-gas-prices is on-chain |
| Application block gas | SDK BaseApp.GetMaximumBlockGas maps−1 to0 sentinel; getBlockGasMeter returns infinite meter | Individual tx gas is unlimited |
| Individual application gas | signed gasLimit constrains ante/message gas; SDK rejects gas above2^63−1 and normally requires positive gas | Small bytes means small execution cost |
| Proposal gas, when finite | default ProcessProposal sums declared gasWanted; rejects sum above configured positive max_gas; selector respects gas limits too | Capacity should use gasUsed alone |
| Mempool | node-local tx bytes/admission/priority settings; default max_tx_bytes1MiB | A consensus metadata-length cap |
| minimum-gas-prices | CheckTx-only local threshold ceil(gasLimit×price) | An application block execution ceiling or universal fee floor |

With−1 there is no configured finite block gas budget to prevent a byte-valid block from imposing excessive execution work. Byte limits still apply; signatures/per-tx limits still apply; consensus validation does not disappear. Cheap admission prices do not bound the work that an accepted high-gas tx can request. Setting a finite limit is a separate on-chain/consensus-parameter change requiring its actual authority/change process and review, not a node price tweak. Current values were read from existing code/defaults and historical QA metadata; no live chain was started or queried. Actual block interval is not established by timeout_commit (bootstrap4s, earlier QA2s).

## FINITE BLOCK GAS OPTIONS

Three **unapplied conceptual experiment budgets**:10M /25M /50M gas per block. They bracket roughly100 /250 /500 typical100k-gas executions, rounded to easy experimental profiles. This is a rationale for comparison, not proof of safe hardware throughput.25M can be the middle profile for post-capture comparison; no candidate selected for activation.

| Operation | gasUsed typical | gasWanted measured1.10× | 10M: used-only / wanted | 25M: used-only / wanted | 50M: used-only / wanted |
| --- | --- | --- | --- | --- | --- |
| MsgSend | 94249 | 103678 | 106 / 96 | 265 / 241 | 530 / 482 |
| CreateMerchantV2 | 101686 | 111858 | 98 / 89 | 245 / 223 | 491 / 446 |
| CreatePayment | 94953 | 104452 | 105 / 95 | 263 / 239 | 526 / 478 |
| PayPayment | 111461 | 122611 | 89 / 81 | 224 / 203 | 448 / 407 |
| IssueCertificate | 123828 | 136215 | 80 / 73 | 201 / 183 | 403 / 367 |

The requested used-only theoretical count is floor(G/gasUsed), with no overhead. The second number uses floor(G/gasWanted), which is the more relevant homogeneous admission/proposal ceiling for the measured1.10× shape. Mixed classes reserve sum of **declared limits**; block hooks, other tx classes, state/payload growth and byte budget may reduce practical capacity. Larger client gas limits reduce proposer capacity even when actual consumption is lower. No tx/min or latency guarantee is inferred. **POST-CAPTURE QA REQUIRED after the important capture window through10/10**: validate execution latency/memory/I/O, unsigned simulation drift, mixed payloads and validators before approving a finite gas policy; no saturation/stress now.

## BLOCK BYTE INTERACTION

Use original synthetic signed tx sizes, not guessed payload bytes. Current fee amounts/gas-limit encodings and signer structure can change serialized size; these are representative, not exact future app byte counts. For typical343–732byte txs, actual Comet `ComputeProtoSizeForTxs` adds3bytes (protobuf tag/length). The offline probe also verifies representative framing lengths without reading any raw sessions.

| Operation | signed tx bytes | framed tx bytes | optimistic21MiB tx ceiling | gasWanted at that byte ceiling |
| --- | --- | --- | --- | --- |
| MsgSend | 390 | 393 | 56030 | 5809078340 |
| CreateMerchantV2 | 732 | 735 | 29959 | 3351153822 |
| CreatePayment | 485 | 488 | 45123 | 4713187596 |
| PayPayment | 343 | 346 | 63641 | 7803086651 |
| IssueCertificate | 508 | 511 | 43092 | 5869776780 |
| CreateMerchantV2:4KiB fields | 8668 | 8671 | 2539 | 1170585638 |

These are optimistic ceilings using the entire21MiB as tx budget; real header/commit/evidence reduces it. The gas/byte crossover is approximately `availableTxBytes × gasWanted / framedBytes`. At the10M/25M/50M candidates, the studied shapes hit declared gas well before the optimistic byte ceiling; at−1 there is no finite gas ceiling, so bytes can be the first formal block cap (execution can bottleneck much earlier). At sufficiently large G, lower-gas large-byte transactions, evidence-heavy blocks or future different shapes, bytes can bind first. Do not generalize “gas always first” from these fixtures. Original1MiB mempool max_tx_bytes is an independent local per-tx limit.

## PUBLIC TESTNET FINAL CANDIDATE

| Setting | Value | Approval status / applied |
| --- | --- | --- |
| minimum-gas-prices | 0.02ubyx | Provisional decision APPROVED by user / NOT APPLIED |
| Keplr LOW/STANDARD/HIGH | 0.020 /0.025 /0.050 ubyx/gas | Candidate APPROVED by user / NOT APPLIED |
| gasAdjustment | 1.10 exact=11/10 | Recommended / PENDING approval |
| maximum network fee | 50000ubyx=0.050000BYX, fee cap dominates | Recommended / PENDING approval |
| absolute adjusted-gas cap | 2000000, mode-dependent effective bound | Recommended / PENDING approval |
| block max_gas | PENDING;10M/25M/50M experiment candidates | POST-CAPTURE QA REQUIRED / unchanged−1 |

LOCAL_QA0ubyx/gas TEST ONLY and PRIVATE DEVNET0.001ubyx/gas are approved conceptual profiles and remain unapplied. PUBLIC TESTNET full policy is still PENDING because the additional caps/adjustment/block choices were not included in that approval. “FINAL CANDIDATE” is the completed proposal, not final deployment authorization.

## PRODUCTION PROVISIONAL POLICY

Price0.02ubyx/gas is **PROVISIONAL_CANDIDATE**, never final. Wallet0.020/0.025/0.050 is a corresponding hypothetical profile only. Adjustment1.20 is an experimental post-capture candidate; the fail-closed maximum-fee model is proposed. Reasons: future BYX economic value unknown; anti-spam economics depend on token value; validator operating cost uncalibrated; real throughput/stress unvalidated. Passing exact arithmetic and local fixture checks does not settle these economic/resource questions. No production policy deployment is authorized.

## VALIDATOR GUIDANCE

For PUBLIC TESTNET recommend every ingress/validator operator use the coordinated local `minimum-gas-prices=0.02ubyx` when a separate deployment is authorized. Publish network, denom, decimal value, rollout timing/version and operator acknowledgements. Set wallet steps to meet that baseline before the coordinated rollout.

Divergence example: a0.01 node admits LOW0.020; a0.05 node rejects LOW0.020 and STANDARD0.025; HIGH0.050 meets all these local minima when integer fee is ceiled. Rejection at ingress prevents that ingress from forwarding the tx; lower-min nodes/proposers may still include it. ProcessProposal/Finalize consensus rules do not reject a block solely because an included fee is below another validator’s local CheckTx minimum. Same-minimum recommendation is an operational contract, not a newly created consensus floor. Validator freedom and heterogeneous UX risk remain; no automatic client escalation on raw node error.

## FUTURE APP GAS TYPES

| Concept | Exact representation | Invariant |
| --- | --- | --- |
| GasEstimate | bounded positive integer, validated uint64 or BigInteger | E from exact-payload simulate; zero/error/overflow refused |
| GasLimit | bounded positive integer | L=ceil(E*a/b); adjusted cap and price-dependent budget checked |
| GasAdjustment | positive reviewed rational numerator/denominator | TESTNET candidate11/10; no float/double |
| GasPrice | ubyx/gas fixed decimal or rational,≤18 fractional digits | String parsed exactly; approved mode mapping and minimum |
| EstimatedFee | integer ubyx calculated ceil(L*P) | Candidate fixed network fee, not fee from E alone |
| MaximumFee / maxFeeUserWillPay | integer ubyx budget M | Selected fee≤M; automatic M≤50000; not silent permission to charge M |
| FeeMode | LOW / STANDARD / HIGH enum | 0.020 /0.025 /0.050 exact profile values |
| BYX display | exact integer scale6 / BigDecimal(scale6) | Keep nonzero fee visible; no double/float conversion |

In a future Java implementation, BigInteger for intermediate multiply/divide/ceil and exact string BigDecimal for price/display are suitable; positive long can store already-bounded gas if every overflow conversion is checked. UI approval binds the chosen **integer fee and gasLimit**, plus signed dependencies; gas price is represented in those decisions, not an extra SDK signature field. Define principal/module charges separately from network MaximumFee. Policy inputs missing/unapproved for runtime deployment must block TX; architecture/types can be designed without enabling it.

## VALIDATION / CODE CHANGED / FILES

Executed:30 SDK-client unsigned fee constructions with exact comparison against the SDK checker expression;6 small Comet protobuf-size calculations; rational table/cap arithmetic assertions. Probe used `GOMAXPROCS=2 nice -n10 go run -mod=readonly -p1` from a temporary file outside the repo, no key or network operation. No rerun of81 signed measurements: existing synthetic dataset reused unchanged. No full tests, stress/saturation, node, app TX, scientific processing or production edits.

CODE CHANGED=false. Only new repository file: `docs/gas_policy_technical_closure.md`. Prior foundation/test/measurements and unrelated changes preserved. No commit or push. Source dataset SHA256: `104d7d4dd907904bd5ddae197c9abe928679a8ef0a19913cf510d0f9a3a08a0b`. Temporary SDK probe/results and report arithmetic lived under `/tmp/byx-gas-*`, not production homes.

## CAPTURE HEALTH

Start: supervisor10657 and collector96558 identity verified; active `.part` +40952bytes/3s, last-write age0.587s. End: same supervisor/collector valid; naturally rotated to events-00004.jsonl.gz.part, +116706bytes/3s, age0.020s. Capture RUNNING/writing. Metadata-only observations; recorder/launcher/campaign/raw data untouched. No auxiliary node, saturation or scientific processing.

## FINAL DECISION MATRIX

| Policy | Classification | Reason |
| --- | --- | --- |
| LOCAL_QA POLICY | APPROVED | 0ubyx TEST ONLY; unapplied |
| DEVNET POLICY | APPROVED | 0.001ubyx private; unapplied |
| PUBLIC TESTNET POLICY | PENDING (partially APPROVED) | minimum/Keplr candidate approved; caps/adjustment/block approval pending |
| PRODUCTION POLICY | PROVISIONAL | 0.02 candidate; economic/resource calibration absent |
| BLOCK GAS POLICY | POST_CAPTURE_QA_REQUIRED | −1 unchanged; finite candidates only |
| TX APP GAS CONTRACT | READY_TO_IMPLEMENT | Exact integer semantics and fail-closed dependency/cap model specified; this does not authorize implementation or TX activation |

**GAS POLICY TECHNICAL STATUS: READY_FOR_TX_ARCHITECTURE.**

Runtime deployment remains blocked until required policy choices and post-capture resource checks are approved. No application of policy, stress, TX integration or push follows this report.


Arithmetic validation: 37 deterministic assertions PASS. Real SDK probe:30 fee cases PASS;6 framing examples PASS.
