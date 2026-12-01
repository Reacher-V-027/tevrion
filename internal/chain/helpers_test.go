package chain

func testChainWithStep(start int, step int64, n int) *Chain {
	c := &Chain{bits: start}
	for i := 0; i < n; i++ {
		c.blocks = append(c.blocks, Block{Height: uint64(i), Time: int64(i) * step, Bits: start})
	}
	return c
}
