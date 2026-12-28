
# ZITLAB Network

ZITLAB (ZLB) is an independent blockchain project currently under development.

## Project Goals

Build an independent blockchain network with peer-to-peer communication, block validation, persistent storage, and a reliable foundation for future decentralization.

## Technology

- Programming Language: Go
- Blockchain Architecture: Independent blockchain prototype
- Network Protocol: TCP
- Message Format: JSON
- Consensus: Under development

## Project Structure

```text
zitlab-network/
├── cmd/
│   ├── zitlabd/
│   └── blocktest/
├── data/
└── x/
    └── zitlab/
        ├── chain/
        ├── network/
        └── types/
```

## Stage 4: Network & P2P

### Stage 4.5 — Block Propagation

Implementation and local integration testing:

- Node-to-node block transmission.
- Block message validation.
- Block reception by another node.
- Block acceptance confirmation (`block_accepted`).
- Persistent block storage.
- Previous hash verification.
- Block hash verification.

### Test Results

Direct local block propagation test:

- Sender node successfully created a block.
- Receiver accepted the block.
- Receiver persisted the block.
- Block height: 1.
- Previous hash matched the Genesis Block.
- Stored block hash matched the transmitted hash.
- `go test -race -count=1 ./...` passed.

### Current Limitations

- Localhost testing only; public network testing remains outstanding.
- Peer authentication requires further hardening.
- Multi-node synchronization is still under development.
- Production security audit has not been completed.

## Development Status

ZITLAB is a prototype under active development.

Successful local tests do not imply production or mainnet readiness.

Further stages will cover synchronization, disconnection handling, multi-node testing, consensus, and security.

## Stage 4.5 Audit Summary

Implementation and local integration testing are complete for the current prototype scope.

### Verified
- Received blocks are checked for expected height and previous hash.
- Transaction data is validated.
- Block hashes are recalculated and compared.
- Accepted blocks are persisted before the receiver sends `block_accepted`.
- Direct localhost block propagation succeeded.
- The persisted block hash matched the transmitted hash.
- `go test -race -count=1 ./...` passed.

### Outstanding Limitations
- Peer IDs are format-validated but not authenticated.
- Sender identity is not verified against a trusted peer registry.
- Client-side response identity verification is not implemented.
- Public or multi-host network testing remains outstanding.
- Graceful disconnect and reconnect handling remain for later development.
- This audit is not a production security audit and does not certify mainnet readiness.
