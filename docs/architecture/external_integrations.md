## External integrations

PIX is not part of the current BYX blockchain core repository.

The BYX chain is responsible for:

- BYX payment requests
- QR/query/payment flows in BYX
- on-chain event emission
- webhook-triggered settlement visibility
- on-chain settlement and state transitions

PIX, banking rails, exchange connectivity, wallet-side payment adapters, website checkout adapters, and certificate issuance remain out of scope for the current core repo.

If PIX is introduced later, it should live as an external integration layer such as a wallet, website, exchange, or separate financial backend that consumes BYX chain APIs/events without becoming a core chain feature.
