package chain

import "testing"

func TestRewardAt(t *testing.T) {
	if RewardAt(0) != InitialReward {
		t.Fatal("wrong first reward")
	}
	if RewardAt(HalvingInterval-1) != InitialReward {
		t.Fatal("reward changed too early")
	}
	if RewardAt(HalvingInterval) != InitialReward/2 {
		t.Fatal("first halving wrong")
	}
	if RewardAt(2*HalvingInterval) != InitialReward/4 {
		t.Fatal("second halving wrong")
	}
	if RewardAt(64*HalvingInterval) != 0 {
		t.Fatal("reward must end at zero")
	}

	var total int64
	for h := int64(0); h < 64*HalvingInterval; h += HalvingInterval {
		total += RewardAt(h) * HalvingInterval
	}
	if total > MaxSupply {
		t.Fatal("rewards exceed the maximum supply")
	}
	// Fair launch: all coins come from rewards, so they must add up
	// to the full cap (within one coin of rounding).
	if total < MaxSupply-Unit {
		t.Fatal("rewards fall short of the maximum supply")
	}
}
