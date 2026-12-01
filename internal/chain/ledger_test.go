package chain

import "testing"

func TestLedgerTransfer(t *testing.T) {
	ledger := NewLedger()

	if err := ledger.CreateAccount(testAlice); err != nil {
		t.Fatal(err)
	}

	if err := ledger.CreateAccount(testBob); err != nil {
		t.Fatal(err)
	}

	// transfer from the sender account in the test
	ledger.mu.Lock()
	ledger.accounts[testAlice].Balance = 1000
	ledger.mu.Unlock()

	tx := Transaction{
		From:   testAlice,
		To:     testBob,
		Amount: 250,
		Nonce:  1,
	}

	if err := ledger.Transfer(tx); err != nil {
		t.Fatal(err)
	}

	alice, _ := ledger.GetAccount(testAlice)
	bob, _ := ledger.GetAccount(testBob)

	if alice.Balance != 750 {
		t.Errorf("expected Alice balance 750, got %d", alice.Balance)
	}

	if bob.Balance != 250 {
		t.Errorf("expected Bob balance 250, got %d", bob.Balance)
	}

	if alice.Nonce != 1 {
		t.Errorf("expected nonce 1, got %d", alice.Nonce)
	}
}

func TestLedgerRejectsInsufficientBalance(t *testing.T) {
	ledger := NewLedger()

	_ = ledger.CreateAccount(testAlice)
	_ = ledger.CreateAccount(testBob)

	tx := Transaction{
		From:   testAlice,
		To:     testBob,
		Amount: 100,
		Nonce:  1,
	}

	if err := ledger.Transfer(tx); err == nil {
		t.Fatal("expected insufficient balance error")
	}
}

func TestLedgerRejectsDuplicateAccount(t *testing.T) {
	ledger := NewLedger()

	if err := ledger.CreateAccount(testAlice); err != nil {
		t.Fatal(err)
	}

	if err := ledger.CreateAccount(testAlice); err == nil {
		t.Fatal("expected duplicate account error")
	}
}
