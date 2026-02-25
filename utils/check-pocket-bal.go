package utils

import (
	"crypto-gambling-admin/internal/blockchain"
	"crypto-gambling-admin/internal/gorm/models"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"fmt"
	"math/big"
	"strings"

	"github.com/google/uuid"
)

func GetNetworkLineByPocket(pocket *models.CryptoPocket) (blockchain.EvmNetworkLine, error) {
	if pocket.IsMainnet {
		switch pocket.Network {
		case "eth":
			return blockchain.EthMainnet, nil
		case "bnb":
			return blockchain.BnbMainnet, nil
		case "pol":
			return blockchain.PolMainnet, nil
		case "avax":
			return blockchain.AvaxMainnet, nil
		default:
			return "", fmt.Errorf("cannot parse network %s", pocket.Network)
		}
	} else {
		switch pocket.Network {
		case "eth":
			return blockchain.EthTestnet, nil
		case "bnb":
			return blockchain.BnbTestnet, nil
		case "pol":
			return blockchain.PolTestnet, nil
		case "avax":
			return blockchain.AvaxTestnet, nil
		default:
			return "", fmt.Errorf("cannot parse network %s", pocket.Network)
		}
	}
}

func GetClientByNetworkLine(networkLine blockchain.EvmNetworkLine) (*blockchain.EvmClient, error) {
	client, err := blockchain.EvmManager.GetEvmClient(networkLine)
	if err != nil {
		return nil, fmt.Errorf("cannot get evm client for %s Error: %s", networkLine, err)
	}
	return client, nil
}

func GetClientbyPocket(pocket *models.CryptoPocket) (*blockchain.EvmClient, error) {
	networkLine, err := GetNetworkLineByPocket(pocket)
	if err != nil {
		return nil, err
	}
	evmClient, err := GetClientByNetworkLine(networkLine)
	if err != nil {
		return nil, err
	}
	return evmClient, nil
}

func isErcBalSignificant(balanceInWei *big.Int, erc20 blockchain.Evm20Token, contract blockchain.IHoldTokenContract) (bool, error) {
	sigBalToken, ok := blockchain.SignificantErc20Balance[erc20]
	if !ok {
		sigBalToken = 0
	}
	sigBalWei, err := blockchain.Erc20TokenToWei(new(big.Float).SetPrec(2048).SetFloat64(sigBalToken), contract)
	if err != nil {
		return false, fmt.Errorf("Cannot convert token to wei: %s", err)
	}

	return balanceInWei.Cmp(sigBalWei) > 0, nil
}

func isGasBalSignificant(balWei *big.Int, gas blockchain.EvmNetwork) bool {
	sigBalGas, ok := blockchain.SignificantGasBalance[gas]
	if !ok {
		sigBalGas = 0
	}
	bfSigBalGas := new(big.Float).SetPrec(2048).SetFloat64(sigBalGas)
	sigBalWei := blockchain.GasToWei(bfSigBalGas, gas)

	return balWei.Cmp(sigBalWei) > 0
}

func GetPocketBalanceByFundWalletDTO(fundwallet dtos.FundWallet) (*big.Float, error) {
	var networkLine blockchain.EvmNetworkLine

	if fundwallet.IsMainnet {
		switch fundwallet.Network {
		case "eth":
			networkLine = blockchain.EthMainnet
		case "bnb":
			networkLine = blockchain.BnbMainnet
		case "pol":
			networkLine = blockchain.PolMainnet
		case "avax":
			networkLine = blockchain.AvaxMainnet
		default:
			return nil, fmt.Errorf("Cannot parse network %s", fundwallet.Network)
		}
	} else {
		switch fundwallet.Network {
		case "eth":
			networkLine = blockchain.EthTestnet
		case "bnb":
			networkLine = blockchain.BnbTestnet
		case "pol":
			networkLine = blockchain.PolTestnet
		case "avax":
			networkLine = blockchain.AvaxTestnet
		default:
			return nil, fmt.Errorf("Cannot parse network %s", fundwallet.Network)
		}
	}

	evmClient, err := GetClientByNetworkLine(networkLine)
	if err != nil {
		return nil, fmt.Errorf("Cannot get evm client for %s Error: %s", networkLine, err)
	}

	_, isGas := blockchain.ParseEvmNetwork(fundwallet.TokenName)
	evm20Token, isErc := blockchain.ParseEvm20Token(fundwallet.TokenName)
	if isGas {
		balInWei, err := evmClient.BalanceGasInWei(fundwallet.Address, nil)
		if err != nil {
			return nil, fmt.Errorf("cannot get gas balance: %v", err)
		}
		balInSantard := blockchain.WeiToGas(balInWei, blockchain.EvmNetwork(strings.ToUpper(fundwallet.Network)))
		return balInSantard, nil
	} else if isErc {
		balInWei, err := evmClient.BalanceTokenInWei(fundwallet.Address, evm20Token)
		if err != nil {
			return nil, fmt.Errorf("cannot get token balance: %v", err)
		}
		contract, ok := evmClient.GetContract(blockchain.Evm20Token(evm20Token))
		if !ok {
			return nil, fmt.Errorf("contract not found for token: %v", fundwallet.TokenName)
		}
		balInSantard, err := blockchain.WeiToErc20Token(balInWei, contract)
		if err != nil {
			return nil, fmt.Errorf("cannot convert token to wei: %v", err)
		}
		return balInSantard, nil
	} else {
		return nil, fmt.Errorf("unsupported token: %s", fundwallet.TokenName)
	}
} // get balance of fund wallet dto in standard

// check pocket db balance
func CheckPocketDb(pocket models.CryptoPocket) (bool, error) {
	evmNetWork, ok := blockchain.ParseEvmNetwork(pocket.Network)
	if !ok {
		return false, fmt.Errorf("cannot parse network: %s", pocket.Network)
	}

	evmGasToken, isGas := blockchain.ParseEvmNetwork(pocket.TokenName)
	evm20Token, isErc := blockchain.ParseEvm20Token(pocket.TokenName)

	if isGas {
		err, balInWei := blockchain.StringGasToWei(pocket.Balance, evmNetWork)
		if err != nil {
			return false, fmt.Errorf("cannot get gas balance: %v", err)
		}
		if isGasBalSignificant(balInWei, evmGasToken) {
			return true, nil
		}
	} else if isErc {
		networkLine, err := GetNetworkLineByPocket(&pocket)
		if err != nil {
			return false, fmt.Errorf("cannot get network line: %v", err)
		}

		evmClient, err := GetClientByNetworkLine(networkLine)
		if err != nil {
			return false, fmt.Errorf("cannot get client by network line: %v", err)
		}

		contract, ok := evmClient.GetContract(blockchain.Evm20Token(evm20Token))
		if !ok {
			return false, fmt.Errorf("contract not found for token: %v", pocket.TokenName)
		}

		err, balInWei := blockchain.StringErcToWei(pocket.Balance, contract)
		if err != nil {
			return false, fmt.Errorf("cannot get token balance: %v", err)
		}
		isSig, err := isErcBalSignificant(balInWei, evm20Token, contract)
		if err != nil {
			return false, fmt.Errorf("error checking ERC balance: %v", err)
		}
		if isSig {
			return true, nil
		}
	} else {
		return false, fmt.Errorf("unsupported token: %s", pocket.TokenName)
	}
	return false, nil
}

// CheckPocket check pocket balance
func CheckPocket(pocket models.CryptoPocket) (bool, error) {
	networkLine, err := GetNetworkLineByPocket(&pocket)
	if err != nil {
		return false, fmt.Errorf("cannot get network line: %v", err)
	}

	evmClient, err := GetClientByNetworkLine(networkLine)
	if err != nil {
		return false, fmt.Errorf("cannot get client by network line: %v", err)
	}

	evmGasToken, isGas := blockchain.ParseEvmNetwork(pocket.TokenName)
	evm20Token, isErc := blockchain.ParseEvm20Token(pocket.TokenName)

	if isGas {
		balInWei, err := evmClient.BalanceGasInWei(pocket.AddressWallet, nil)
		if err != nil {
			return false, fmt.Errorf("cannot get gas balance: %v", err)
		}
		if isGasBalSignificant(balInWei, evmGasToken) {
			return true, nil
		}
	} else if isErc {
		balInWei, err := evmClient.BalanceTokenInWei(pocket.AddressWallet, evm20Token)
		if err != nil {
			return false, fmt.Errorf("cannot get token balance: %v", err)
		}
		contract, ok := evmClient.GetContract(evm20Token)
		if !ok {
			return false, fmt.Errorf("contract not found for token: %v", evm20Token)
		}
		isSig, err := isErcBalSignificant(balInWei, evm20Token, contract)
		if err != nil {
			return false, fmt.Errorf("error checking ERC balance: %v", err)
		}
		if isSig {
			return true, nil
		}
	} else {
		return false, fmt.Errorf("unsupported token: %s", pocket.TokenName)
	}
	return false, nil
}

// check pocket balance in concurrent mode
type AddPocketByPaymentId struct {
	Pocket    models.CryptoPocket
	PaymentID uuid.UUID
}

func CheckPocketCon(paymentId uuid.UUID, pocket models.CryptoPocket, chanAddPocket chan *AddPocketByPaymentId, chanErrors chan error) {
	defer func() {
		if r := recover(); r != nil {
			chanErrors <- fmt.Errorf("error while processing pocket %s: %v", pocket.ID, r)
		}
	}()

	networkLine, err := GetNetworkLineByPocket(&pocket)
	if err != nil {
		chanErrors <- fmt.Errorf("cannot get network line: %v", err)
		return
	}

	evmClient, err := GetClientByNetworkLine(networkLine)
	if err != nil {
		chanErrors <- fmt.Errorf("cannot get client by network line: %v", err)
		return
	}

	evmGasToken, isGas := blockchain.ParseEvmNetwork(pocket.TokenName)
	evm20Token, isErc := blockchain.ParseEvm20Token(pocket.TokenName)

	if isGas {
		balInWei, err := evmClient.BalanceGasInWei(pocket.AddressWallet, nil)
		if err != nil {
			chanErrors <- fmt.Errorf("cannot get gas balance: %v", err)
			return
		}
		if isGasBalSignificant(balInWei, evmGasToken) {
			chanAddPocket <- &AddPocketByPaymentId{PaymentID: paymentId, Pocket: pocket}
		}
	} else if isErc {
		balInWei, err := evmClient.BalanceTokenInWei(pocket.AddressWallet, evm20Token)
		if err != nil {
			chanErrors <- fmt.Errorf("cannot get token balance: %v", err)
			return
		}
		contract, ok := evmClient.GetContract(evm20Token)
		if !ok {
			chanErrors <- fmt.Errorf("contract not found for token: %v", evm20Token)
			return
		}
		isSig, err := isErcBalSignificant(balInWei, evm20Token, contract)
		if err != nil {
			chanErrors <- fmt.Errorf("error checking ERC balance: %v", err)
			return
		}
		if isSig {
			chanAddPocket <- &AddPocketByPaymentId{PaymentID: paymentId, Pocket: pocket}
		}
	} else {
		chanErrors <- fmt.Errorf("unsupported token: %s", pocket.TokenName)
		return
	}
}
