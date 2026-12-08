package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Reacher-V-027/tevrion/internal/chain"
	"github.com/Reacher-V-027/tevrion/internal/p2p"
)

func main() {
	data := flag.String("data", "chain.jsonl", "chain file")
	listen := flag.String("listen", "127.0.0.1:9333", "address to listen on")
	peer := flag.String("peer", "", "addresses of nodes to sync from, separated by commas (at most 8)")
	miner := flag.String("miner", "", "address that receives mining rewards (empty = do not mine)")
	every := flag.Duration("every", 10*time.Second, "pause between rounds")
	threads := flag.Int("threads", 1, "number of mining threads (each uses about 64 MiB)")
	peersFile := flag.String("peers", "peers.json", "file where known peer addresses are saved")
	public := flag.String("public", "", "public address (IP:port) to announce to peers (empty = do not announce)")
	flag.Parse()

	if *miner != "" && !chain.IsValidAddress(*miner) {
		log.Fatal("invalid -miner address: it must be 40 or 64 lowercase hex characters")
	}
	if *threads < 1 {
		log.Fatal("-threads must be at least 1")
	}
	if *public != "" && !p2p.ValidPublicAddr(*public) {
		log.Fatal("invalid -public address: it must be a public IP:port")
	}
	chain.SetMiningThreads(*threads)

	var c *chain.Chain
	var err error
	if _, statErr := os.Stat(*data); statErr == nil {
		fixed, e := chain.RepairTornTail(*data)
		if e != nil {
			log.Fatal(e)
		}
		if fixed {
			fmt.Println("removed an incomplete last block from the chain file; it is kept in", *data+".torn")
		}
		c, err = chain.LoadChain(*data, chain.NetworkSetup)
	} else {
		c, err = chain.NewNetworkChain()
		if err == nil {
			err = c.Save(*data)
		}
	}
	if err != nil {
		log.Fatal(err)
	}
	store := chain.NewStore(*data, c)

	node := p2p.NewSyncNode(c)
	addr, err := node.Start(*listen)
	if err != nil {
		log.Fatal(err)
	}
	defer node.Stop()
	fmt.Println("node listening on", addr, "- chain length", c.Len())
		if err := node.LoadPeers(*peersFile); err != nil {
		fmt.Println("peers file:", err)
	}
	var lastAnnounce time.Time

	for _, p := range seeds {
		node.AddPeer(p)
	}
	// Save new blocks every two seconds, also while a mining round runs.
	go func() {
		for {
			time.Sleep(2 * time.Second)
			if n, e := store.Sync(c); e != nil {
				fmt.Println("save:", e)
			} else if n > 0 {
				fmt.Println("saved chain, length", c.Len())
			}
		}
	}()

	// On Ctrl+C or a stop signal, save what is new and leave.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		if _, e := store.Sync(c); e != nil {
			fmt.Println("save:", e)
		}
				node.SavePeers()
		node.Stop()
		os.Exit(0)
	}()

	for {
			if n, e := node.SyncRound(seeds, chain.NetworkSetup); e != nil {
			fmt.Println("sync:", e)
		} else if n > 0 {
			fmt.Println("synced", n, "blocks")
		}
		if e := node.SavePeers(); e != nil {
			fmt.Println("peers save:", e)
		}
		if *public != "" && time.Since(lastAnnounce) > 5*time.Minute {
			node.Announce(*public)
			lastAnnounce = time.Now()
		}
			var seeds []string
	for _, p := range strings.Split(*peer, ",") {
		if p = strings.TrimSpace(p); p != "" {
			seeds = append(seeds, p)
		}
	}
	if len(seeds) > 8 {
		log.Fatal("-peer accepts at most 8 addresses")
	}
		if *miner != "" {
			t := time.Now().Unix()
			if tip := c.Tip().Time; t < tip {
				t = tip
			}
			if b, e := node.MineBlock(*miner, t); e != nil {
				fmt.Println("mine:", e)
			} else {
				fmt.Println("mined block", b.Height, "with", len(b.Txs), "transactions")
			}
		}
		time.Sleep(*every)
	}
}
