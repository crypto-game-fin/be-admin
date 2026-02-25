package main

import (
	"fmt"
	"log"

	"crypto-gambling-admin/cmd"
	"crypto-gambling-admin/internal/blockchain/bitcoin"
)

func testBtc(toAddress string) {
	fromAddress := "myNeUWabCGwNHsLFfof3CJyCigmRpWYAiN"
	privateKey := "aa5b18308f8576d4520559649d95c1cd7ab4d22e48415cb0d891ad78cf296dd2"

	// Initialize Bitcoin client for testnet (since these are testnet addresses)
	client := bitcoin.GetBitcoinClient(bitcoin.Testnet)

	// Get balance
	balance, err := client.GetAddressBalance(fromAddress)
	if err != nil {
		log.Fatalf("Error getting balance: %v", err)
	}

	fmt.Printf("Address: %s\n", balance.Address)
	fmt.Printf("Balance: %f BTC\n", balance.BalanceBTC)
	fmt.Printf("Balance in satoshis: %d\n", balance.BalanceSats)

	// Only proceed with sending if we have some balance
	if balance.BalanceSats > 0 {
		// Create transaction builder
		builder := bitcoin.NewTransactionBuilder(client)

		// Send a small amount (0.0001 BTC)
		txid, err := builder.SendBitcoin(
			fromAddress,
			toAddress,
			0.0001,      // amount in BTC
			fromAddress, // using from address as change address
			privateKey,
		)
		if err != nil {
			log.Fatalf("Error sending Bitcoin: %v", err)
		}

		fmt.Printf("Transaction sent successfully! TXID: %s\n", txid)

		// Get updated balance
		newBalance, err := client.GetAddressBalance(fromAddress)
		if err != nil {
			log.Fatalf("Error getting updated balance: %v", err)
		}

		fmt.Printf("New balance: %f BTC\n", newBalance.BalanceBTC)
	} else {
		fmt.Println("No balance available to send transaction")
	}

}

func main() {
	// testBtc("")
	cmd.Execute()
}
