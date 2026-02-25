package fundwalletsoucre

import (
	fundwallet "crypto-gambling-admin/internal/service-control/payments-service/fund-wallet"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type FundWallet struct {
	Wallet    fundwallet.FundWalletJson  `json:"wallet"`
	TokenName fundwallet.TSupportedToken `json:"tokenName"`
	Network   fundwallet.TSupportNetwork `json:"network"`
	IsMainnet bool                       `json:"isMainnet"`
}

func GetFundWallets() ([]FundWallet, error) {
	data, err := os.ReadFile(filepath.Join("fund-wallet", "json-wallets", "private-wallets.json"))
	if err != nil {
		return nil, fmt.Errorf("không thể đọc file: %v", err)
	}

	var fundWallets []FundWallet
	if err := json.Unmarshal(data, &fundWallets); err != nil {
		return nil, fmt.Errorf("không thể parse JSON: %v", err)
	}

	return fundWallets, nil
}
