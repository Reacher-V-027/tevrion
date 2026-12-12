# Tevrion (TEVR)

Tevrion and its logo are trademarks of the Tevrion project. The code is licensed under Apache-2.0, which does not grant rights to use the name or logo. See TRADEMARK.md.

POWER BEYOND BOUNDARIES

**Status: NOT LAUNCHED. Experimental software. No public network exists yet.**

Tevrion is an independent proof-of-work digital currency with its own blockchain, written in Go. It follows the Bitcoin model: a fixed supply, open mining, public rules that anyone can verify, and nobody able to create extra coins or freeze anyone's funds.

No founder allocation. No secret list. No promises.

## Design

| Item | Value |
| --- | --- |
| Consensus | Proof of work, the chain with the most work wins |
| Mining algorithm | Argon2id (64 MiB memory, 2 passes), so ordinary computers can mine |
| Signatures | ECDSA secp256k1 |
| Hashing | SHA-256 (block hashes, Merkle roots) |
| Supply cap | 21,000,000 coins, 8 decimals |
| Block reward | 50 coins, halves every 210,000 blocks |
| Block time | 10 minutes target, ASERT difficulty adjustment |
| Reward maturity | Rewards can be spent after 145 blocks |
| Reorg limit | 144 blocks (about one day) |
| Block size | At most 2,000 transactions |
| Fees | Paid by the sender, collected by the miner |
| Privacy | Transactions are public (addresses and amounts). Identities are not recorded. |
| License | Apache-2.0 |

## Fair launch

- No premine and no founder share. Every coin comes from block rewards.
- The monetary policy above is final and cannot change after launch.
- The creator mines in the open from the first block to one declared address. The address is published before launch, and its rewards are locked by the consensus rules for two years.

## Build

```bash
go build ./...
go test ./...
```

## Run a node

```bash
go run ./cmd/node -data chain.jsonl -miner YOUR_ADDRESS -threads 2
```

Flags: `-data` chain file, `-listen` address to listen on (default 127.0.0.1:9333), `-peer` node to sync from, `-miner` address that receives rewards (empty means do not mine), `-threads` mining threads (each uses about 64 MiB).

## Wallet

```bash
go run ./cmd/wallet new
go run ./cmd/wallet new --classic
go run ./cmd/wallet restore
go run ./cmd/wallet words
go run ./cmd/wallet address
go run ./cmd/wallet balance NODE_ADDRESS
go run ./cmd/wallet send NODE_ADDRESS TO_ADDRESS AMOUNT
```
AMOUNT is in whole TEVR: for example, 10 sends 10 TEVR.
The key file path is set with the TEVRION_KEY environment variable. The command "new" shows 24 recovery words once. Write them on paper and keep them offline. They rebuild the wallet on any device with "restore". Anyone who sees the words controls the coins. If both the words and the password are lost, the coins cannot be recovered.

Other wallet commands: "words" asks for your password and shows the 24 recovery words again, so you can check your paper backup (run it only where nobody can see your screen). "new --classic" creates a normal type 1 address instead of the quantum-resistant type 2 address, and "restore --classic" rebuilds a type 1 wallet from its words. "address --only" prints the address alone.

## Limits

- This software has not had an independent security audit.
- Wallet safety depends on you: the password protects the key file on disk, and the 24 recovery words must be kept on paper, offline.
- Nothing here is a promise of value, profit or support.

See ARCHITECTURE.md for how the code is organized.
