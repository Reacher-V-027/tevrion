# Tevrion Architecture

Status: experimental software. The network has not been launched. Nothing here is a promise, and nothing here is guaranteed to be unbreakable.

## Overview

Tevrion is an independent proof-of-work blockchain and digital coin written in Go. It does not use Cosmos SDK, CometBFT, validators, staking or on-chain governance. Anyone can run a node, mine, and send transactions.

## Monetary policy

- Supply cap: 21,000,000 coins, 8 decimals.
- First block reward: 50 coins, halving every 210,000 blocks.
- Target block time: 10 minutes.
- Fair launch: no founder allocation, no premine, no secret list. All coins come from block rewards.
- Mining rewards become spendable only after 145 blocks (maturity).
- The monetary policy is final after launch and cannot be changed.

## Cryptography

- Signatures: ECDSA on secp256k1 (compressed 33-byte public keys).
- Hashing: SHA-256 for blocks, transactions and the Merkle root.
- Addresses: 40 lowercase hex characters.
- Every transaction signs a chain ID, so a transaction made for one network cannot be replayed on another.

## Ledger model

- Account model with a nonce per account (replay protection) and overflow guards.
- A transaction pays Amount + Fee. Block fees go to the miner and mature like the block reward.
- Block size is limited to 2000 transactions.

## Proof of work

- Mining uses Argon2id (64 MiB memory, 2 passes, 1 thread by default), so ordinary computers can mine without specialized hardware advantage.
- Difficulty adjusts every block with the ASERT algorithm (half-life 6 hours) toward the 10 minute target.
- The chain with the most accumulated work wins.
- Reorganizations deeper than 144 blocks (about one day) are refused. Trade-off: a network split lasting longer than about a day will not rejoin automatically.

## Block validation

Cheap checks run before the expensive Argon2id check: height, link to the previous block, time (not more than 2 hours in the future), difficulty, Merkle root, hash, then proof of work.

## Peer-to-peer network

- Limits on message size, timeouts, peers (32) and connections (64).
- Transaction pool: up to 1000 transactions, 16 per sender, balance and nonce checked on entry, lowest fee replaced first, minimum relay fee as a pool rule.
- Peers that send forged blocks are banned for one hour. Honest mistakes such as a wrong clock or a different fork are not punished.
- Limit of 30 blocks per minute per address, and at most 2 concurrent Argon2id verifications.

## Storage

- The chain is saved to an append-only file and synced to disk.
- After a reorganization the file is rewritten. A torn write at the end of the file is repaired on start, and the torn bytes are kept in a separate file.
- On load, Argon2id is verified only for the last 144 blocks.

## Components

- internal/sig: signatures.
- internal/chain: ledger, blocks, proof of work, difficulty, rewards, maturity, forks, storage.
- internal/p2p: networking, sync, transaction pool, peer banning.
- cmd/node: the node (flags: -data, -listen, -peer, -miner, -every, -threads).
- cmd/wallet: address, balance and send.

## Known limits

- No Lightning, SegWit or full scripting. A simple shared wallet may come later.
- Transactions are public, like Bitcoin: addresses and amounts are visible.
- The software has had limited outside review. Treat it as experimental.
