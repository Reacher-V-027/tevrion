Tevrion (TEVR) Whitepaper

Version 0.2 - draft for the public test network. Experimental software. Not launched.

Where this document and the source code disagree, the source code is the truth. Please report any difference.

Abstract

Tevrion is an independent, decentralized digital currency with its own blockchain, written in Go. It is built around four ideas:

1. A verifiable fair launch: no founder allocation, no premine, no secret list. The creator mines openly like everyone else, from a single published address that the consensus rules lock for about two years.
2. Quantum-resistant addresses from day one. The wallet creates by default a hybrid address that needs two signatures, one classic (ECDSA) and one post-quantum (ML-DSA). An attacker would have to break both.
3. Memory-hard mining with Argon2id, so that ordinary computers and, over time, modern phones can take part.
4. A fixed, final monetary policy: a cap of 21,000,000 TEVR that cannot change after launch.

Every feature in this paper is explained the same way: what it gives you, why it exists, which attack it answers, how it was tested, and how to use it. Nothing here is a promise of value, profit, or security that cannot be broken. Section 8 lists the known limits.

1. Introduction

1.1 Goals

The goal is money that nobody controls: no one can issue extra coins, freeze a balance, or reverse a payment. Anyone can send value directly to anyone else with no intermediary.

Transactions are public. Addresses and amounts can be seen by everyone, while the identity behind an address is not recorded. This is pseudonymity, not anonymity (see Section 8).

1.2 What makes Tevrion different

• Quantum protection is the wallet default, not an optional extra (Section 5.2).
• The block format and transaction format carry version information, so cryptography can be upgraded by nodes installing a new version, without relaunching the network (Section 5.10).
• The launch can be checked by anyone: the supply rules are in the code, the creator's address is public and locked by the rules, and the genesis block carries a news headline of launch day (Section 2).
• Mining uses Argon2id with real memory per attempt (Section 4).
• The project is open source and every claim in this paper is meant to be checked against the code.

Tevrion does not claim to be the first or the only project with any single one of these properties. Section 9 compares it honestly with related projects.

1.3 Status

Tevrion is experimental. The real network is not launched yet. A public test network comes first, and the real network is launched only if the test finds no flaw that makes launch irresponsible. There has been no independent security audit. Independent review is welcome.

2. Fair launch

• No founder allocation, no premine, no private sale, and no hidden list of early holders.
• Every coin is created as a block reward. The creator mines openly from the first block like any other miner.
• The creator's mining address is published before launch. Coins that arrive at that address cannot be spent for about two years (about block 105,120 at the target pace). This is enforced by the consensus rules in the code, not by a promise, and anyone can verify it.
• The lock covers that one address only. Anything sent to it by anyone is locked too, so nobody should send coins there.
• The creator's address is a quantum-resistant (hybrid) address, so the locked coins are protected too.
• The genesis block contains a news headline from launch day, which shows that no block was mined earlier.

Launch statement: No founder allocation. No secret list. No promises.

Three commitments anyone can verify:

1. The supply cap and reward schedule are fixed in the code.
2. The creator's mining address is public and time-locked by the rules.
3. All source code is open under the Apache-2.0 license.

Benefit: you can check the fairness yourself instead of trusting words.
Why: the biggest doubt about any new coin is who got coins before everyone else.
Attack answered: hidden premine and insider selling.
Test: the lock rule has automated tests that show the locked address cannot spend before the end of the lock, other addresses are unaffected, and spending is free after the lock ends. This was tested for the hybrid address type too.
How to check: read the lock rule in the chain package and compare the published address with the one in the code.

Note on the name and logo: the code is free to use under Apache-2.0, but the name Tevrion and its logo are not licensed to other networks (see TRADEMARK.md). Anyone may fork the code, but a fork is a different network with its own genesis and its own chain ID.

3. Monetary policy

Parameter	Value
Maximum supply	21,000,000 TEVR
Divisibility	8 decimal places
First block reward	50 TEVR
Halving	every 210,000 blocks (about 4 years)
Target block time	10 minutes
Reward maturity	145 blocks before a reward can be spent

All new coins come only from block rewards, so the total can never pass the cap. Miners also receive the transaction fees of the blocks they mine. The payout is clipped so that it can never exceed the cap. These rules are final: they are written into the code and are not changed after launch.

4. Mining

4.1 Algorithm

Proof of work uses Argon2id with strong default settings: 64 MiB of memory, 2 passes, 1 thread. Because every attempt needs real memory, specialized chips and large GPU farms gain much less advantage than they do with plain SHA-256 mining. This reduces the advantage of specialized hardware but does not remove it. Block and transaction hashing elsewhere uses SHA-256. The memory setting will be tuned on the public test network and then fixed.

4.2 Mining on phones

The memory requirement fits ordinary computers and many phones, and the software is written in Go, which runs on many devices. We measured one old, low-end Android phone (32-bit ARM, one thread, running Termux). The raw proof-of-work benchmark (cmd/bench, 64 MiB, 2 passes) took about 1620 ms per attempt on that phone, against about 106 ms on one core of a cloud computer, so the phone was roughly 15 times slower. At a reduced test difficulty the phone mined blocks and synced them to another node over a tunnel.

This is one device, not a general result, and we will publish more measurements from the public test network.

Honest expectations: a phone will be much slower than a computer, uses battery, and gets warm. Phone mining is meant to let more people take part and keep the network spread out, not to earn a living.

How to use: see Appendix A.

4.3 Difficulty adjustment

Difficulty is adjusted every block by the ASERT algorithm with a half-life of 6 hours. It keeps the block time near 10 minutes and reacts smoothly when many miners join or leave. Difficulty is stored in fine steps, so the adjustment is smooth. The starting difficulty is a network rule. It will be fixed from test network measurements, and it stays adjustable only until the end of the public test network.

Benefit: a stable block time whether ten people or ten thousand mine.
Attack answered: sudden miner changes (a large miner leaving cannot freeze the chain for days).
Test: automated tests with expected values computed from the half-life.

4.4 Fees and block space

Each block holds at most 2,000 transactions and at most 2 MB. Miners choose the transactions with the highest fees first, while keeping each sender's transactions in order. Nodes also refuse to relay transactions with a fee below a minimum (0.00001 TEVR), which protects against spam. The minimum is a relay rule of nodes, not a consensus rule.

4.5 Threads and memory

Each mining thread needs about 64 MiB. The node option -threads sets how many threads mine. The search runs outside the chain lock and stops at once when a new block arrives, so mining does not freeze the node.

5. Security and network protection

5.1 Cryptography

Transactions are signed with ECDSA on the secp256k1 curve and hashed with SHA-256. A classic (type 1) address is 20 bytes written as 40 lowercase hex characters, and its public key is 33 bytes. The cryptography uses well-known standard algorithms, and no custom cryptography was invented.

5.2 Quantum protection

Quantum computers, if they become powerful enough, are expected to break ECDSA. Tevrion adds protection now, before launch.

Design: a type 2 address is 64 hex characters (the full 32-byte hash of both public keys, with a domain label). It is a hybrid: a transaction must carry two valid signatures, one ECDSA and one ML-DSA-65 (the post-quantum signature standardized as FIPS 204). Both must verify. An attacker must break both. If a flaw is found in ML-DSA, ECDSA still holds. If quantum computers break ECDSA, ML-DSA still holds. The address type is part of the signed bytes.

Benefit: coins in a type 2 address stay protected even if one of the two algorithms fails.
Why: a currency should not wait for the danger before it prepares for it.
Attack answered: forging a signature to steal coins (including a future quantum attack on ECDSA).
Cost: type 2 transactions are bigger (about 5.5 KB, because the ML-DSA public key is 1,952 bytes and the signature about 3.3 KB), so their fee is higher. The wallet creates type 2 by default. A wallet created with --classic makes a cheaper type 1 address. This is a wallet choice, not a network rule, and the protocol accepts both. Coins move from type 1 to type 2 by an ordinary transaction.
Test: automated tests for the hybrid signature, the address rules, and the mining lock on a type 2 address. Live test on a local node: mining to a type 2 address, and sends in every combination (type 2 to type 1, type 2 to type 2, type 1 to type 2), each confirmed in the next block. A wrong password was refused.
Honest limits: type 1 addresses carry the same quantum risk as any ECDSA address. We do not claim that Tevrion mining is quantum-hybrid: only the signatures are. Nothing is unbreakable.
How to use: wallet new (type 2 by default) or wallet new --classic.

5.3 Transactions

• Every transaction is signed by the sender, and nodes verify the signature themselves.
• The network identifier (chain ID) is part of the signed data, so a transaction made for one network cannot be replayed on another.
• Each account has a nonce, so the same transaction can never be applied twice.
• The sender pays amount plus fee. Amount and balance checks guard against overflow.
• The maximum transaction size is 8 KB. A hybrid (type 2) transaction is about 5.5 KB, so it fits.
• Each block commits to its transactions with a Merkle root.

Merkle hardening: leaves and inner nodes carry different labels, and when a level has an odd number of elements the last one is carried up instead of duplicated. This closes the known trick where two different lists of transactions could give the same root.
Test: four dedicated Merkle tests plus tests for the byte limits.

5.4 Rules every node enforces

No node trusts another node. Each one checks every block itself: the proof of work, the difficulty required at that height, the link to the previous block, the Merkle root, the block size and transaction count, the block time rule (Section 5.5), and that the block time is not more than 2 hours in the future. The chain with the most accumulated work wins.

Blocks have a Version field and the block hash carries a version label, as does the transaction signing data.

5.5 Time rule

A block time must be strictly greater than the median time of the previous 11 blocks, and not more than 2 hours in the future.

Why this rule: an earlier version of the rule said a block could not be earlier than the previous block. That is a real stall attack: one miner stamps a block 2 hours ahead, and honest miners with correct clocks cannot mine until that time passes. We found this during our own review, replaced the rule with the median rule, and added a regression test.
Benefit: honest miners are never blocked by one block with a wrong or hostile time.
Test: an honest block after a future-stamped block is accepted, and a block at or below the median is refused. The difficulty algorithm uses only two blocks, so one odd timestamp moves the next block by a bounded amount.

5.6 Reorganization depth and reward maturity

Reorganization depth is limited to 144 blocks, about one day. A node will not accept a rewrite of history deeper than that. This protects holders and exchanges from deep rewrites. The trade-off is that if the network splits for longer than about a day, the two sides will not rejoin automatically and manual action is needed.

Reward maturity is the reorganization limit plus one, which is 145 blocks. A reward cannot be spent until a rewrite that could remove it is no longer accepted by any node. This is derived from the limit in the code, so the two numbers cannot drift apart.

Test: automated tests for the depth limit, the cheap depth check before any heavy work, and for maturity. In the live send test, a new miner's balance was zero until its first reward matured.

5.7 Protection against attacks on nodes

• Cheap checks run before the expensive Argon2id check, so invalid data is rejected cheaply.
• Only 2 Argon2id verifications run at the same time, so a node cannot be exhausted by a flood of blocks.
• Limits on message size, connection time, number of peers (32) and connections (64), and on blocks per minute from one peer.
• Peers that send invalid blocks or flood the node are scored and banned for one hour. A block that is merely early because of a clock difference does not cause a ban.
• The transaction pool is limited (1,000 transactions, 16 per sender) and keeps the highest fees. Each transaction is checked for signature, nonce, and balance before it enters the pool.
• Replies are limited to a total size budget, and no reply can exceed it.

Test: automated tests for malformed messages, fuzz and edge cases, peer banning, the pool limits, and fee ordering.

5.8 Peer exchange and protection against isolation (eclipse)

A node needs honest neighbours. An attacker who surrounds a node with its own fake peers can show it a false chain. Tevrion limits this:

• Each node keeps an address book saved to a file, with two tables: tried addresses (we connected and synced ourselves) and new addresses (only heard of).
• An announced address must match the sender's own host and is probed before it is kept.
• Only public IP addresses are shared, and only addresses a node connected to itself are passed on.
• Limits per source and per address group (a /24 range for IPv4, a /48 range for IPv6), so one attacker with many addresses in one place cannot fill the book.
• Old good addresses are never pushed out by new ones.
• Each round a node syncs with its seeds (several seeds are allowed, up to 8) plus 3 random addresses from the book, never two from the same group in one round.
• A node may announce its own address with the -public option.

Benefit: a new node finds many peers from one seed, and no single seed is a point of control.
Honest limit: no design removes eclipse risk completely. A node with only one honest connection is only as safe as that connection.
Test: automated tests of the address book, the announce rules, and distinct-group selection. A live test on the real network code path (build option tevtest, three nodes on one machine): one node announces its address, another verifies it and keeps it, and a third node that asks a node that has tried it receives the address. The option that allows local addresses exists only in test builds. In the real program it is a fixed constant that is off.
How to use: -peer SEED1,SEED2 and -peers FILE. See Appendix A.

5.9 Safe storage

The chain is saved append-only. After a crash, a damaged tail is repaired and the damaged bytes are kept in a separate file. After a reorganization the file is rewritten in full. On loading, the node verifies the chain, including the proof of work of the most recent 144 blocks.

Test: tests for saving, loading, torn tails and corrupted files.

5.10 Upgrade path

Later versions are upgrades that nodes install, not a replacement chain. The block Version field and the version labels in the signed data leave room for new algorithms without relaunching. A future change of a hash or signature algorithm is a published upgrade rule, not a surprise. No change to the monetary policy is possible by this path or any other.

6. Wallet

The private key is created and kept on the user's own device. There is no server and no account.

Commands: wallet new [--classic], wallet restore [--classic], wallet words, wallet address [--only], wallet balance NODE_ADDRESS, wallet send NODE_ADDRESS TO_ADDRESS AMOUNT. The amount is in whole TEVR.

6.1 Key file

The key file is encrypted with a password using Argon2id (64 MiB, 3 passes) and ChaCha20-Poly1305, with a random salt and nonce for every file. A wrong password is refused and reveals nothing. This is covered by automated tests.

6.2 The 24 recovery words

A new wallet shows 24 words from a standard word list. The words rebuild the wallet: from one seed, the two keys of a type 2 address are derived in separate, deterministic ways.

Benefit: if the device or the key file is lost, the words bring the wallet back on any device.
Why: a lost file should not mean lost money.
Attack answered: loss, damage, and theft of the one key file.
Test: automated tests of the word list, the checksum, wrong and unknown words, and the derivation (deterministic and separated). End-to-end test: wallet new, then wallet restore from the 24 words into another file, and both gave the same address.
How to use: write the 24 words on paper when wallet new shows them. Never type them into a website or chat, and never store a photo of them. To restore: wallet restore.
Honest limits: whoever sees the words controls the coins. The password protects only the file at rest, and depends on its strength. It does not protect a device that is already infected. If both the words and the password are lost, nobody can recover the coins.

7. Testing and results

7.1 Automated tests

Every package has automated tests, including edge cases and malformed data, chain reorganization, saving and loading, corrupted files, fee ordering, peer banning, hybrid signatures, the time rule, Merkle hardening, byte limits, the mining lock, and the wallet. All tests pass, and they also pass with the race detector turned on (no data race found).

7.2 Live tests

• Two nodes synchronized, and a node with less work moved to the heavier chain.
• Mining with strong Argon2id on a local node: 4 blocks mined and saved in about 3 minutes using 2 threads.
• Wallet sends: balance, sending with nonce handling across blocks, fee paid to the miner, and a new miner's balance staying zero until maturity. Sends worked from type 2 to type 1, type 2 to type 2, and type 1 to type 2, each in the next block.
• 24-word wallet: create, restore, same address.
• Key encryption: right password accepted, wrong password refused.
• Peer exchange: announce, verify, keep, and pass on (Section 5.8).

7.3 Phone test

One old Android phone mined blocks at a reduced test difficulty and a second node synced them over a tunnel (the two chains had equal length). The benchmark gave about 1620 ms per attempt against about 106 ms on one cloud core. See Section 4.2.

7.4 Problems we found and fixed

Finding problems and saying so is part of the method. Found by our own review and live tests, then fixed and re-tested:

• The strict block-time rule allowed a stall attack (Section 5.5). Fixed with the median rule.
• An honest peer on another fork could have been banned for a wrong-difficulty error, because the checks ran in the wrong order. The link to the previous block is now checked first.
• A node could ban a peer only because its block time looked early (a clock difference). That error no longer causes a ban.
• The miner address option was not validated at start. A live test showed it, and the node now refuses an invalid address.
• Fee ordering could break the nonce order of one sender. Miners now order by fee while keeping each sender's order.
• A vulnerability scan found a memory-use issue in the Go standard library JSON decoder that our code could reach. The required Go version was raised to the fixed release.

7.5 Code health

• Dependencies are pinned by go.mod and go.sum.
• The vulnerability scanner (govulncheck) reports no known vulnerability in the code or in imported modules.
• The code is formatted and checked with the standard tools (gofmt, go vet).
• SECURITY.md describes how to report a problem privately.

7.6 What is not tested

There has been no independent audit. The whole code base was reviewed file by file internally, which is not the same. The network has not yet run with many independent nodes and miners. This is exactly what the public test network is for.

8. Limits and risks

• Tevrion is experimental software. It cannot be guaranteed free of bugs or unbreakable.
• A young network has little mining power. A miner with the majority of it could reorganize recent blocks, and this risk shrinks as more people mine.
• Argon2id reduces but does not remove the advantage of specialized hardware.
• Transactions are public. Addresses are pseudonyms, not anonymous, and there is no mixing feature. Running a node can reveal your network address; hiding it is your responsibility (a VPN today, Tor support is planned).
• Type 1 addresses are not quantum-resistant. Use type 2 for long-term holdings.
• If both the recovery words and the password are lost, nobody can recover the coins.
• Phone mining was measured on one old Android phone only: about 1.6 seconds per Argon2id attempt, roughly 15 times slower than one cloud CPU core (about 106 ms). Other devices will differ.
• Argon2id memory settings and the starting difficulty may be tuned on the test network before launch. The monetary rules will not change.
• If the network splits for longer than about a day, the two sides will not rejoin by themselves (Section 5.6).
• Tevrion makes no promise of price or profit. Laws differ between countries, and everyone is responsible for following the law where they live.

9. Related projects

Several projects use memory-hard or CPU-oriented mining, and several are fair launches. Monero's RandomX is the best-known memory-hard CPU algorithm. Tevrion does not claim to be the first, the only, or the strongest. What it offers is a particular combination, all of it open to checking: a verifiable fair launch with a locked, public creator address, quantum-resistant addresses by default, Argon2id mining that is designed to reach ordinary devices, a small and readable code base in Go, and a method that records the problems found and fixed.

10. Roadmap

1. Public test network (one week, up to two weeks): a rehearsal chain that may be wiped. Tune the Argon2id settings and the starting difficulty, and measure phone mining. Volunteers who can run a node with a stable address are welcome (no payment is offered and no personal information is needed).
2. Fix what the test finds. Fix the Argon2id settings and the starting difficulty.
3. Launch: the mainnet chain ID, a fresh genesis with the news headline, and publication of the creator's mining address (a quantum-resistant, locked address). The real network is never wiped.
4. Mining guides for computers and phones.
5. Optional Tor support, so that nodes can reach each other without exposing their addresses. It is an optional extra and not the only way to connect. It is planned, not built yet.
6. After launch: a simple block explorer.
7. Later upgrades, installed by nodes and not a replacement chain, such as a simple shared wallet (2-of-3). Features like Lightning, SegWit and full scripting are not planned.

Appendix A. How to use (beginner guide)

Everything here is also in RUNNING.md in the repository. The link to the repository is in the announcement.

1. Install Go (the version in go.mod or newer).
2. Download the code and build two programs: go build -o node ./cmd/node and go build -o wallet ./cmd/wallet.
3. Create a wallet: wallet new. Write the 24 words on paper. Choose a strong password. The key file is saved in your home folder under .tevrion.
4. Show your address: wallet address --only.
5. Start mining and syncing: node -miner YOUR_ADDRESS -peer SEED_HOST:PORT -threads 1. Use the seed address from the announcement. You can give several seeds separated by commas.
6. Check your balance: wallet balance NODE_ADDRESS (the address of a node, for example 127.0.0.1:9333 for your own node).
7. Send: wallet send NODE_ADDRESS TO_ADDRESS AMOUNT. The amount is in whole TEVR. A small fee is paid automatically.

Node options:

Option	Meaning
-data	chain file (default chain.jsonl)
-listen	address to accept connections (default 127.0.0.1:9333)
-peer	one or more seed addresses, comma separated (up to 8)
-peers	address book file (default peers.json)
-public	announce this node's public address to others
-miner	address that receives mining rewards
-threads	number of mining threads (about 64 MiB each)
-every	sync interval (default 10 seconds)

Good to know:

• A reward can be spent after 145 blocks.
• By default a node listens only on your own computer. To accept incoming connections you need a reachable address; see RUNNING.md.
• Phones: use Termux on Android, keep the screen awake with a wake lock, and allow Termux to run in the background in the battery settings. Expect slow mining and a warm phone. There is no iPhone version.
• Never send your key file, your password or your 24 words to anyone, including the people who run Tevrion.

Appendix B. Parameters

Item	Value
Ticker	TEVR
Maximum supply	21,000,000
Decimals	8
First reward	50
Halving interval	210,000 blocks
Target block time	10 minutes
Reward maturity	145 blocks
Maximum reorganization depth	144 blocks
Creator address lock	about two years (about block 105,120)
Proof of work	Argon2id, 64 MiB, 2 passes, 1 thread
Difficulty adjustment	ASERT, half-life 6 hours
Maximum transactions per block	2,000
Maximum block size	2 MB
Maximum transaction size	8 KB
Time rule	later than the median of the last 11 blocks, at most 2 hours in the future
Classic address	40 hex characters, ECDSA secp256k1
Hybrid address	64 hex characters, ECDSA secp256k1 and ML-DSA-65
Minimum relay fee	0.00001 TEVR (a node rule)
License	Apache-2.0
