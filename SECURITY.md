# Security Policy

## Status

Tevrion is experimental software. It has not had an independent security audit. Do not hold value you cannot afford to lose.
## Quantum protection

Tevrion is designed to resist quantum computers from the first block.

- The default wallet address (type 2, 64 hex characters) uses a hybrid signature: ECDSA secp256k1 together with ML-DSA-65, a post-quantum signature scheme standardized by NIST. A transaction from a type 2 address is valid only if BOTH signatures verify. An attacker would need to break both schemes at once.
- The address type is part of the signed bytes, so a signature cannot be reused under a different address type.
- Type 2 is optional at the protocol level. Type 1 addresses (40 hex characters, ECDSA only) are still accepted and are cheaper to use. They do not have quantum protection. Coins can move from type 1 to type 2 with an ordinary transaction.
- The block header has a Version field, so signature algorithms can be upgraded later without restarting the network.

What this does not claim: no cryptography is unbreakable, ML-DSA is newer than ECDSA and has had less real-world testing, and type 2 transactions are larger (about 5.5 KB) and cost higher fees.
## Reporting a vulnerability

Please do not open a public issue for a security problem.

Use GitHub private vulnerability reporting: open the Security tab of this repository and choose "Report a vulnerability". Include what you found, how to reproduce it, and the version or commit. You may report under a pseudonym.

This project is maintained by one person. Replies are best effort, and we aim to acknowledge a report within a week.

## Supported versions

Only the latest release and the main branch receive security fixes.

## What we check

Every change is checked with gofmt, go vet, go test and go test -race. We also run govulncheck, which finds known vulnerabilities in the Go toolchain and in our dependencies. It cannot find unknown bugs in our own code.

## Staying up to date

The go line in go.mod sets the minimum Go version needed to build Tevrion. When a Go security fix is released, we raise it and publish a new release. Node operators should rebuild from the latest release; an old binary is not updated by itself.

Changes to consensus rules will be announced in this repository before they take effect.

## Known limits

- Type 1 addresses (40 hex characters) use ECDSA only and carry the same quantum risk as Bitcoin addresses. Type 2 addresses (64 hex characters) require both ECDSA and ML-DSA signatures.
- A wallet key file is protected by its password only while stored on disk. The 24 recovery words rebuild the wallet and must be kept on paper, offline. If both the words and the password are lost, the coins cannot be recovered.
- Transactions are public. Addresses and amounts are visible.
- A young network with little mining power is easier to attack than a large one.
