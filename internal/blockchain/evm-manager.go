package blockchain

import (
	"fmt"
)

type EvmMananger struct {
	evmClients map[EvmNetworkLine]*EvmClient
}

func (manager *EvmMananger) CheckEvmManagerStatus() string {
	// Kiểm tra nếu EvmMananger hoặc evmClients là nil
	if manager == nil || manager.evmClients == nil {
		return "EvmManager or evmClients is nil"
	}

	// Kiểm tra trạng thái của từng EvmClient
	status := ""
	for network, client := range manager.evmClients {
		// Kiểm tra nếu EvmClient là nil hoặc chưa kết nối
		if client == nil || client.client == nil {
			status += fmt.Sprintf("Client for network %s is not connected.\n", network)
		} else {
			status += fmt.Sprintf("Client for network %s is connected.\n", network)
		}

		// Kiểm tra xem hợp đồng có được khởi tạo cho từng token không
		if client.contracts == nil || len(client.contracts) == 0 {
			status += fmt.Sprintf("No contracts initialized for network %s.\n", network)
		} else {
			status += fmt.Sprintf("Contracts initialized for network %s: %d contracts.\n", network, len(client.contracts))
		}
	}

	if status == "" {
		return "All EVM clients are properly connected and contracts initialized."
	}
	return status
}

func (evmManager *EvmMananger) GetEvmClient(network EvmNetworkLine) (*EvmClient, error) {
	if _, ok := (evmManager.evmClients)[network]; !ok {
		return nil, fmt.Errorf("cannot find evm client for %s", network)
	}
	return (evmManager.evmClients)[network], nil
}
