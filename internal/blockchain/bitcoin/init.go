package bitcoin

import (
	"sync"
)

var (
	mainnetClient *BitcoinClient
	testnetClient *BitcoinClient
	once          sync.Once
)

// InitBitcoinClients initializes both mainnet and testnet Bitcoin clients
func InitBitcoinClients() {
	once.Do(func() {
		mainnetClient = NewBitcoinClient(Mainnet)
		testnetClient = NewBitcoinClient(Testnet)
	})
}

// GetMainnetClient returns the Bitcoin mainnet client instance
func GetMainnetClient() *BitcoinClient {
	if mainnetClient == nil {
		InitBitcoinClients()
	}
	return mainnetClient
}

// GetTestnetClient returns the Bitcoin testnet client instance
func GetTestnetClient() *BitcoinClient {
	if testnetClient == nil {
		InitBitcoinClients()
	}
	return testnetClient
}

// GetBitcoinClient returns the appropriate Bitcoin client based on the network
func GetBitcoinClient(network Network) *BitcoinClient {
	if network == Testnet {
		return GetTestnetClient()
	}
	return GetMainnetClient()
}
