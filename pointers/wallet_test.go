package main

import (
	"testing"
)

func TestWallet(t *testing.T) {
	assetBalance := func(t testing.TB, wallet Wallet, want Bitcoin) {
		t.Helper()
		got := wallet.Balance()

		if got != want {
			t.Errorf("got %s want %s", got, want)
		}
	}
	t.Run("Wallet deposit", func(t *testing.T) {
		wallet := Wallet{}

		wallet.Deposit(Bitcoin(10))

		assetBalance(t, wallet, Bitcoin(10))
	})
	t.Run("Wallet withdrawal", func(t *testing.T) {
		wallet := Wallet{balance: Bitcoin(20)}

		wallet.Withdraw(Bitcoin(10))

		assetBalance(t, wallet, Bitcoin(10))
	})
}
