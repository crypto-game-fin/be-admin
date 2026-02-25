package bitcoin

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Network string

const (
	Mainnet Network = "mainnet"
	Testnet Network = "testnet"
)

type BitcoinClient struct {
	network Network
	baseURL string
}

type AddressInfo struct {
	Address      string  `json:"address"`
	ChainStats   Stats   `json:"chain_stats"`
	MempoolStats Stats   `json:"mempool_stats"`
	BalanceSats  int64   `json:"balance_sats"`
	BalanceBTC   float64 `json:"balance_btc"`
}

type Stats struct {
	FundedTxoCount int64 `json:"funded_txo_count"`
	FundedTxoSum   int64 `json:"funded_txo_sum"`
	SpentTxoCount  int64 `json:"spent_txo_count"`
	SpentTxoSum    int64 `json:"spent_txo_sum"`
}

type UTXO struct {
	TxID  string `json:"txid"`
	Vout  int    `json:"vout"`
	Value int64  `json:"value"`
}

// NewBitcoinClient creates a new Bitcoin client instance
func NewBitcoinClient(network Network) *BitcoinClient {
	baseURL := "https://blockstream.info/api"
	if network == Testnet {
		baseURL = "https://blockstream.info/testnet/api"
	}

	return &BitcoinClient{
		network: network,
		baseURL: baseURL,
	}
}

// GetAddressBalance retrieves the balance of a Bitcoin address
func (c *BitcoinClient) GetAddressBalance(address string) (*AddressInfo, error) {
	url := fmt.Sprintf("%s/address/%s", c.baseURL, address)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error fetching address info: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("error response from API: %s", string(body))
	}

	var addressStats struct {
		ChainStats   Stats `json:"chain_stats"`
		MempoolStats Stats `json:"mempool_stats"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&addressStats); err != nil {
		return nil, fmt.Errorf("error decoding response: %v", err)
	}

	// Calculate total balance
	chainBalance := addressStats.ChainStats.FundedTxoSum - addressStats.ChainStats.SpentTxoSum
	mempoolBalance := addressStats.MempoolStats.FundedTxoSum - addressStats.MempoolStats.SpentTxoSum
	totalBalanceSats := chainBalance + mempoolBalance

	// Convert satoshis to BTC
	balanceBTC := float64(totalBalanceSats) / 100000000.0

	return &AddressInfo{
		Address:      address,
		ChainStats:   addressStats.ChainStats,
		MempoolStats: addressStats.MempoolStats,
		BalanceSats:  totalBalanceSats,
		BalanceBTC:   balanceBTC,
	}, nil
}

// GetRecommendedFee gets the recommended fee rate in sat/vB
func (c *BitcoinClient) GetRecommendedFee() (float64, error) {
	url := fmt.Sprintf("%s/fee-estimates", c.baseURL)

	resp, err := http.Get(url)
	if err != nil {
		return 0, fmt.Errorf("error fetching fee estimates: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("error response from API: %s", string(body))
	}

	var feeEstimates map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&feeEstimates); err != nil {
		return 0, fmt.Errorf("error decoding response: %v", err)
	}

	// Get the 6-block target fee rate (about 1 hour confirmation time)
	if fee, ok := feeEstimates["6"]; ok {
		return fee, nil
	}

	return 0, fmt.Errorf("could not get recommended fee rate")
}

// GetTransactionHex retrieves the raw transaction hex for a given txid
func (c *BitcoinClient) GetTransactionHex(txid string) (string, error) {
	url := fmt.Sprintf("%s/tx/%s/hex", c.baseURL, txid)

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("error fetching transaction hex: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("error response from API: %s", string(body))
	}

	hexBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response: %v", err)
	}

	return string(hexBytes), nil
}

// BroadcastTransaction broadcasts a signed transaction to the network
func (c *BitcoinClient) BroadcastTransaction(txHex string) (string, error) {
	url := fmt.Sprintf("%s/tx", c.baseURL)

	resp, err := http.Post(url, "text/plain", strings.NewReader(txHex))
	if err != nil {
		return "", fmt.Errorf("error broadcasting transaction: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("error response from API: %s", string(body))
	}

	txid, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response: %v", err)
	}

	return string(txid), nil
}

// GetAddressUTXOs retrieves the unspent transaction outputs for a Bitcoin address
func (c *BitcoinClient) GetAddressUTXOs(address string) ([]UTXO, error) {
	url := fmt.Sprintf("%s/address/%s/utxo", c.baseURL, address)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error fetching UTXOs: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("error response from API: %s", string(body))
	}

	var utxos []struct {
		TxID   string `json:"txid"`
		Vout   int    `json:"vout"`
		Value  int64  `json:"value"`
		Status struct {
			Confirmed bool `json:"confirmed"`
		} `json:"status"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&utxos); err != nil {
		return nil, fmt.Errorf("error decoding response: %v", err)
	}

	// Convert to our UTXO type and only include confirmed UTXOs
	result := make([]UTXO, 0)
	for _, utxo := range utxos {
		if utxo.Status.Confirmed {
			result = append(result, UTXO{
				TxID:  utxo.TxID,
				Vout:  utxo.Vout,
				Value: utxo.Value,
			})
		}
	}

	return result, nil
}
