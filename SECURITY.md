# Security Policy

## Status

Tevrion is experimental software. It has not had an independent security audit. Do not hold value you cannot afford to lose.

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
- A wallet key file is protected by its password only while stored on disk. A lost key file or password cannot be recovered.
- Transactions are public. Addresses and amounts are visible.
- A young network with little mining power is easier to attack than a large one.
