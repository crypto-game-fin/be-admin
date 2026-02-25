package bitcoin

import (
	"bytes"
	"encoding/hex"
	"fmt"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
)

type TransactionBuilder struct {
	client *BitcoinClient
	params *chaincfg.Params
}

// NewTransactionBuilder creates a new transaction builder
func NewTransactionBuilder(client *BitcoinClient) *TransactionBuilder {
	params := &chaincfg.MainNetParams
	if client.network == Testnet {
		params = &chaincfg.TestNet3Params
	}

	return &TransactionBuilder{
		client: client,
		params: params,
	}
}

// ValidateAddress checks if a Bitcoin address is valid for the current network
func (tb *TransactionBuilder) ValidateAddress(address string) error {
	addr, err := btcutil.DecodeAddress(address, tb.params)
	if err != nil {
		return fmt.Errorf("invalid address format: %v", err)
	}

	if !addr.IsForNet(tb.params) {
		return fmt.Errorf("address %s is not valid for the current network", address)
	}

	return nil
}

// CreateTransaction creates a Bitcoin transaction
func (tb *TransactionBuilder) CreateTransaction(
	fromAddress string,
	toAddress string,
	amount int64,
	changeAddress string,
	privateKeyHex string,
) (string, error) {
	// Validate addresses
	if err := tb.ValidateAddress(fromAddress); err != nil {
		return "", fmt.Errorf("invalid from address: %v", err)
	}
	if err := tb.ValidateAddress(toAddress); err != nil {
		return "", fmt.Errorf("invalid to address: %v", err)
	}
	if err := tb.ValidateAddress(changeAddress); err != nil {
		return "", fmt.Errorf("invalid change address: %v", err)
	}

	// Get recommended fee rate
	feeRate, err := tb.client.GetRecommendedFee()
	if err != nil {
		// If we can't get recommended fee, use a safe default of 5 sat/byte
		feeRate = 5
	}

	// Decode private key
	privateKeyBytes, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		return "", fmt.Errorf("error decoding private key: %v", err)
	}

	privateKey, publicKey := btcec.PrivKeyFromBytes(privateKeyBytes)

	// Create address from public key
	pubKeyHash := btcutil.Hash160(publicKey.SerializeCompressed())
	fromAddr, err := btcutil.NewAddressPubKeyHash(pubKeyHash, tb.params)
	if err != nil {
		return "", fmt.Errorf("error creating address from public key: %v", err)
	}

	// Verify the from address matches the private key
	if fromAddr.EncodeAddress() != fromAddress {
		return "", fmt.Errorf("private key does not correspond to from address")
	}

	// Get UTXOs for the from address
	utxos, err := tb.client.GetAddressUTXOs(fromAddress)
	if err != nil {
		return "", fmt.Errorf("error getting UTXOs: %v", err)
	}

	// Create new transaction
	tx := wire.NewMsgTx(wire.TxVersion)

	// Add inputs
	var totalInput int64
	for _, utxo := range utxos {
		txHash, err := chainhash.NewHashFromStr(utxo.TxID)
		if err != nil {
			continue
		}

		outpoint := wire.NewOutPoint(txHash, uint32(utxo.Vout))
		tx.AddTxIn(wire.NewTxIn(outpoint, nil, nil))
		totalInput += utxo.Value

		// Estimate if we have enough inputs for amount + fees
		estimatedSize := (len(tx.TxIn) * 148) + (2 * 34) + 10 // rough size estimation
		estimatedFee := int64(float64(estimatedSize) * feeRate)

		if totalInput >= (amount + estimatedFee) {
			break
		}
	}

	// Calculate actual fee based on final estimated size
	estimatedSize := (len(tx.TxIn) * 148) + (2 * 34) + 10
	fee := int64(float64(estimatedSize) * feeRate)

	if totalInput < (amount + fee) {
		return "", fmt.Errorf("insufficient funds for amount + fee (need %d, have %d)", amount+fee, totalInput)
	}

	// Add output for recipient
	recipientAddr, err := btcutil.DecodeAddress(toAddress, tb.params)
	if err != nil {
		return "", fmt.Errorf("error decoding recipient address: %v", err)
	}

	recipientScript, err := txscript.PayToAddrScript(recipientAddr)
	if err != nil {
		return "", fmt.Errorf("error creating recipient script: %v", err)
	}

	tx.AddTxOut(wire.NewTxOut(amount, recipientScript))

	// Add change output if necessary
	change := totalInput - amount - fee
	if change > 546 { // Only create change output if it's more than dust amount
		changeAddr, err := btcutil.DecodeAddress(changeAddress, tb.params)
		if err != nil {
			return "", fmt.Errorf("error decoding change address: %v", err)
		}

		changeScript, err := txscript.PayToAddrScript(changeAddr)
		if err != nil {
			return "", fmt.Errorf("error creating change script: %v", err)
		}

		tx.AddTxOut(wire.NewTxOut(change, changeScript))
	}

	// Sign each input
	for i := range tx.TxIn {
		// Create P2PKH script for the input
		inputScript, err := txscript.PayToAddrScript(fromAddr)
		if err != nil {
			return "", fmt.Errorf("error creating input script: %v", err)
		}

		// Sign the input
		sig, err := txscript.SignatureScript(tx, i, inputScript, txscript.SigHashAll, privateKey, true)
		if err != nil {
			return "", fmt.Errorf("error signing input %d: %v", i, err)
		}
		tx.TxIn[i].SignatureScript = sig
	}

	// Serialize transaction
	var signedTx bytes.Buffer
	if err := tx.Serialize(&signedTx); err != nil {
		return "", fmt.Errorf("error serializing transaction: %v", err)
	}

	return hex.EncodeToString(signedTx.Bytes()), nil
}

// SendBitcoin sends Bitcoin from one address to another
func (tb *TransactionBuilder) SendBitcoin(
	fromAddress string,
	toAddress string,
	amountBTC float64,
	changeAddress string,
	privateKeyHex string,
) (string, error) {
	// Convert BTC to satoshis
	amountSats := int64(amountBTC * 100000000)

	// Create and sign transaction
	txHex, err := tb.CreateTransaction(fromAddress, toAddress, amountSats, changeAddress, privateKeyHex)
	if err != nil {
		return "", fmt.Errorf("error creating transaction: %v", err)
	}

	// Broadcast transaction
	txid, err := tb.client.BroadcastTransaction(txHex)
	if err != nil {
		return "", fmt.Errorf("error broadcasting transaction: %v", err)
	}

	return txid, nil
}
