# Tevrion (TEVR) Whitepaper

Version 0.1 - draft. Experimental software. Not launched.

## Abstract

Tevrion is an independent, decentralized digital currency with its own blockchain, written in Go. Mining uses Argon2id, a memory-hard function, so that ordinary computers and, over time, modern phones can take part. The supply is capped at 21,000,000 units and the monetary rules cannot be changed after launch. There is no founder allocation, no premine and no secret list.

## 1. Introduction

The goal is money that nobody controls: no one can issue extra coins, freeze a balance or reverse a payment. Anyone can send value directly to anyone else, with no intermediary.

As in Bitcoin, transactions are public. Addresses and amounts can be seen by everyone, while the identity behind an address is not recorded.

Status: Tevrion is experimental. The network is not launched yet. Nothing in this document is a promise of value, profit or security that cannot be broken. Section 8 lists the known limits.

## 2. Fair launch

- No founder allocation, no premine, no private sale and no hidden list of early holders.
- Every coin is created as a block reward, and the creator mines openly from the first block like any other miner.
- The creator's mining address will be published before launch. Coins mined to that address cannot be spent for about two years (until block 105,120). This is enforced by the consensus rules in the code, not by a promise, and anyone can verify it.
- The genesis block contains a news headline from launch day, which shows that no block was mined earlier.

Launch statement: No founder allocation. No secret list. No promises.

Three commitments anyone can verify:
1. The supply cap and reward schedule are fixed in the code.
2. The creator's mining address is public and time-locked by the rules.
3. All source code is open under the Apache-2.0 license.

## 3. Monetary policy

| Parameter | Value |
|---|---|
| Maximum supply | 21,000,000 TEVR |
| Divisibility | 8 decimal places |
| First block reward | 50 TEVR |
| Halving | every 210,000 blocks (about 4 years) |
| Target block time | 10 minutes |
| Reward maturity | 145 blocks before a reward can be spent |

All new coins come only from block rewards, so the total can never pass the cap. Miners also receive the transaction fees of the blocks they mine. These rules are final: they are written into the code and are not changed after launch.

## 4. Mining

### 4.1 Algorithm

Proof of work uses Argon2id with strong default settings: 64 MiB of memory, 2 passes, 1 thread. Because every attempt needs real memory, specialized chips and large GPU farms gain much less advantage than they do with plain SHA-256 mining. The memory setting will be tuned on the public test network and then fixed.

### 4.2 Mining on phones

The memory requirement fits ordinary computers and many phones, and the software is written in Go, which runs on many devices. We measured one old, low-end Android phone (32-bit ARM, one thread, running Termux). The raw proof-of-work benchmark (cmd/bench, 64 MiB, 2 passes) took about 1620 ms per attempt on that phone, against about 106 ms on one core of a cloud computer, so the phone was roughly 15 times slower. At a reduced test difficulty the phone mined blocks and synced them to another node over a tunnel. This is one device, not a general result, and we will publish more measurements from the public test network.

Honest expectations: a phone will be much slower than a computer, uses battery and gets warm. Phone mining is meant to let more people take part and keep the network spread out, not to earn a living.

### 4.3 Difficulty adjustment

Difficulty is adjusted every block by the ASERT algorithm with a half-life of 6 hours. It keeps the block time near 10 minutes and reacts smoothly when many miners join or leave. The starting difficulty is a network rule.

### 4.4 Fees and block space

Each block holds at most 2,000 transactions. Miners choose the transactions with the highest fees first, while keeping each sender's transactions in order. Nodes also refuse transactions with a fee below a minimum, which protects against spam.
## 5. Security and network protection

### 5.1 Cryptography
Transactions are signed with ECDSA on the secp256k1 curve, the same curve Bitcoin uses, and hashed with SHA-256. An address is 20 bytes written as 40 lowercase hex characters, and public keys are 33 bytes. The cryptography uses well-known standard algorithms, and no custom cryptography was invented.

### 5.2 Transactions
- Every transaction is signed by the sender, and nodes verify the signature themselves.
- The network identifier (chain ID) is part of the signed data, so a transaction made for one network cannot be replayed on another.
- Each account has a nonce, so the same transaction can never be applied twice.
- The sender pays amount plus fee. Amount and balance checks guard against overflow.
- Each block commits to its transactions with a Merkle root.

### 5.3 Rules every node enforces
No node trusts another node. Each one checks every block itself: the proof of work, the difficulty required at that height, the link to the previous block, the Merkle root, the block size, and that the block time is not more than 2 hours in the future. The chain with the most accumulated work wins.

Reorganization depth is limited to 144 blocks, about one day. A node will not accept a rewrite of history deeper than that. This protects holders and exchanges from deep rewrites. The trade-off is that if the network splits for longer than about a day, the two sides will not rejoin automatically and manual action is needed.

### 5.4 Protection against attacks
- Cheap checks run before the expensive Argon2id check, so invalid data is rejected cheaply.
- Only 2 Argon2id verifications run at the same time, so a node cannot be exhausted by a flood of blocks.
- Limits on message size, connection time, number of peers (32) and connections (64).
- Peers that send invalid blocks or flood the node are scored and banned for one hour. A block that is merely early because of a clock difference does not cause a ban.
- The transaction pool is limited (1,000 transactions, 16 per sender) and keeps the highest fees.

### 5.5 Safe storage
The chain is saved append-only. After a crash, a damaged tail is repaired and the damaged bytes are kept in a separate file. On loading, the node verifies the chain, including the proof of work of the most recent 144 blocks.

## 6. Wallet security

The private key is created and kept on the user's own device. There is no server and no account. The key file is encrypted with a password using Argon2id (64 MiB, 3 passes) and ChaCha20-Poly1305, with a random salt and nonce for every file. A wrong password is refused and reveals nothing. This is covered by automated tests.

Honest limits: the key file protection depends on the strength of the password and covers the file at rest only, not a device that is already infected. The 24 recovery words rebuild the wallet, so whoever sees them controls the coins. If both the words and the password are lost, the coins cannot be recovered.

## 7. Testing

- Automated tests in every package, including edge cases and malformed data, chain reorganization, saving and loading, corrupted files, fee ordering and peer banning.
- Live test: two nodes synchronized, and a node with less work moved to the heavier chain.
- Live mining test on a local node with strong Argon2id: 4 blocks mined and saved in about 3 minutes using 2 threads.
- Wallet tests: balance, sending with nonce handling across blocks, and key encryption with right and wrong passwords.
- The whole code base was reviewed file by file internally. There has been no independent audit yet, and independent review is welcome.
- A public test network is planned before launch.

## 8. Limits and risks

- Tevrion is experimental software. It cannot be guaranteed free of bugs or unbreakable.
- A young network has little mining power. A miner with the majority of it could reorganize recent blocks, and this risk shrinks as more people mine.
- Transactions are public. Addresses are pseudonyms, not anonymous, and there is no mixing feature.
- If both the recovery words and the password are lost, nobody can recover the coins.
- Phone mining was measured on one old Android phone only: about 1.6 seconds per Argon2id attempt, roughly 15 times slower than one cloud CPU core (about 106 ms). Other devices will differ.
- Argon2id memory settings and the starting difficulty may be tuned on the test network before launch. The monetary rules will not change.
- Tevrion makes no promise of price or profit. Laws differ between countries, and everyone is responsible for following the law where they live.

## 9. Roadmap

1. Public test network: a rehearsal chain that will be wiped. Tune the Argon2id settings and the starting difficulty, and measure phone mining.
2. Launch: the mainnet chain ID, the genesis message, and publication of the creator's mining address. The real network is never wiped.
3. Mining guides for computers and phones.
4. Later upgrades, installed by nodes and not a replacement chain, such as a simple shared wallet (2-of-3). Features like Lightning, SegWit and full scripting are not planned.
