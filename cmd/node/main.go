package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Reacher-V-027/tevrion/internal/chain"
	"github.com/Reacher-V-027/tevrion/internal/p2p"
)

// validAddress reports whether s is exactly 40 lowercase hex characters.
func validAddress(s string) bool {
	if len(s) != 40 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9') && !(c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func main() {
	data := flag.String("data", "chain.jsonl", "chain file")
	listen := flag.String("listen", "127.0.0.1:9333", "address to listen on")
	peer := flag.String("peer", "", "address of a node to sync from")
	miner := flag.String("miner", "", "address that receives mining rewards (empty = do not mine)")
	every := flag.Duration("every", 10*time.Second, "pause between rounds")
	threads := flag.Int("threads", 1, "number of mining threads (each uses about 64 MiB)")
	flag.Parse()

	if *miner != "" && !validAddress(*miner) {
		log.Fatal("invalid -miner address: it must be 40 lowercase hex characters")
	}
	if *threads < 1 {
		log.Fatal("-threads must be at least 1")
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

	if *peer != "" {
		node.AddPeer(*peer)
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
		node.Stop()
		os.Exit(0)
	}()

	for {
		if *peer != "" {
			if n, e := node.SyncWithReorg(*peer, chain.NetworkSetup); e != nil {
				fmt.Println("sync:", e)
			} else if n > 0 {
				fmt.Println("synced", n, "blocks")
			}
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
