# Running a Tevrion node

Tevrion is experimental software. The public test network can be wiped at any time and test coins have no value. Use this guide to help us find bugs.

## 1. Requirements

- A computer with Go installed (see go.dev/dl).
- About 64 MiB of memory for each mining thread, plus a little extra.
- A correct clock. Blocks with a time more than 2 hours in the future are rejected, so keep your system time synchronized.

## 2. Get and build the code

    git clone https://github.com/Reacher-V-027/tevrion
    cd tevrion
    go build -o tevrion-node ./cmd/node
    go build -o tevrion-wallet ./cmd/wallet

Optional: run the tests with `go test ./...`

## 3. Create a wallet

    ./tevrion-wallet new

You will be asked for a password. The key file is encrypted with it and saved at ~/.tevrion/wallet.key. To use another location, set the TEVRION_KEY environment variable.

Show your address:

    ./tevrion-wallet address

Warnings:
- Write the 24 recovery words on paper when they are shown. Never type them online or send them to anyone.
- Anyone who has the words controls the coins.
- If you lose the key file or the password, "./tevrion-wallet restore" rebuilds the wallet from the words. If you lose the words and the password, nobody can recover the coins.
- Back up the key file somewhere safe.

To rebuild a wallet on a new device, run `./tevrion-wallet restore` and enter the 24 words.

To see your 24 words again, run `./tevrion-wallet words`. It asks for your password. Run it only where nobody can see your screen.

## 4. Run a node

    ./tevrion-node -peer PEER_ADDRESS -listen 0.0.0.0:9333

Options:

| Option | Meaning |
|---|---|
| -data | chain file (default chain.jsonl) |
| -listen | address to listen on (default 127.0.0.1:9333, local only) |
| -peer | address of a node to sync from |
| -miner | address that receives mining rewards (empty = do not mine) |
| -threads | number of mining threads, each uses about 64 MiB (default 1) |
| -every | pause between rounds (default 10s) |

Test network peer address: to be announced.

To accept connections from other nodes, listen on 0.0.0.0 and allow the port through your firewall. By default the node listens only on your own machine. Press Ctrl+C to stop, and the node saves the chain before it exits.

## 5. Mine

Use your own address from step 3:

    ./tevrion-node -peer PEER_ADDRESS -miner YOUR_ADDRESS -threads 2

Mining uses Argon2id, so it needs memory as well as processor time. Start with 1 or 2 threads. Mining rewards can be spent only after 145 more blocks have been mined on top of them.

## 6. Check balance and send

Balance and send talk to a running node:

    ./tevrion-wallet balance NODE_ADDRESS
    ./tevrion-wallet send NODE_ADDRESS TO_ADDRESS AMOUNT

AMOUNT is in whole TEVR: for example, 10 sends 10 TEVR.
NODE_ADDRESS is the host and port of a node, for example 127.0.0.1:9333 for your own node.

## 7. Phones

Phone mining works, but it is slow. We tested it on one old, low-end
Android phone (Motorola moto e7 power, 32-bit ARM, running Termux) with
one thread. It mined blocks and synced them to another node over a
tunnel. A raw benchmark of the proof of work (cmd/bench, 64 MiB, 2
passes) took about 1620 ms per attempt on that phone, against about 106
ms on one Codespaces core, so the phone is roughly 15 times slower. This
is one device, not a general result. A phone is slower than a computer,
uses battery and gets warm.

## 8. Report bugs

Please report problems in the repository's issue tracker. Include your operating system, the command you ran, and the exact error text.

## 9. Test network rules

- It may be wiped at any time. When we say so, delete your chain file and start again.
- It runs for two weeks at most. After that the real network launches with a fresh genesis block.
