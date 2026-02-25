package blockchain

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// convert gas
func WeiToGas(wei *big.Int, network EvmNetwork) *big.Float {
	decimals := EvmGasDecimals[network]
	decimalValue := new(big.Float).SetPrec(2048).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
	fWei := new(big.Float).SetPrec(2048).SetInt(wei)
	return new(big.Float).Quo(fWei, decimalValue)
}

func GasToWei(gas *big.Float, network EvmNetwork) *big.Int {
	decimals := EvmGasDecimals[network]
	decimalValue := new(big.Float).SetPrec(2048).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
	fWei := new(big.Float).SetPrec(2048).Mul(gas, decimalValue)
	wei, _ := fWei.Int(nil)
	return wei
}

func StringGasToWei(stringGas string, network EvmNetwork) (error, *big.Int) {
	decimals := EvmGasDecimals[network]

	// SetPrec sets the precision to make sure the result is correct
	// Chuyển đổi số lượng chữ số thập phân thành giá trị big.Float (10^decimals)
	fDecimals := new(big.Float).SetPrec(2048).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))

	fGasToSend := new(big.Float).SetPrec(2048)
	if _, ok := fGasToSend.SetString(stringGas); !ok {
		return errors.New("cannot convert gas to big.Float"), nil
	}

	fWei := new(big.Float).Mul(fGasToSend, fDecimals)

	fWeiInt := new(big.Int)
	fWei.Int(fWeiInt)

	return nil, fWeiInt
}

// convert erc20
func WeiToErc20Token(wei *big.Int, contract IHoldTokenContract) (*big.Float, error) {
	decimals := contract.GetDecimals()
	decimalValue := new(big.Float).SetPrec(2048).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
	fWei := new(big.Float).SetPrec(2048).SetInt(wei)
	return new(big.Float).Quo(fWei, decimalValue), nil
}

func Erc20TokenToWei(token *big.Float, contract IHoldTokenContract) (*big.Int, error) {
	decimals := contract.GetDecimals()
	decimalValue := new(big.Float).SetPrec(2048).SetInt(big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
	fWei := new(big.Float).Mul(token, decimalValue)
	wei, _ := fWei.Int(nil)
	return wei, nil
}

func StringErcToWei(stringWei string, contract IHoldTokenContract) (error, *big.Int) {
	decimals := contract.GetDecimals()

	decimalValue := new(big.Float).SetPrec(2048).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))

	fTokenToSend := new(big.Float).SetPrec(2048)
	if _, ok := fTokenToSend.SetString(stringWei); !ok {
		return errors.New("cannot convert token to big.Float"), nil
	}

	fWei := new(big.Float).Mul(fTokenToSend, decimalValue)

	weiToSend := new(big.Int)
	fWei.Int(weiToSend)

	return nil, weiToSend
}

// parse
func ParseEvmNetworkFromNetworkLine(networkLine EvmNetworkLine) (EvmNetwork, bool) {
	var network = EvmNetwork(networkLine[:3])
	if networkLine[:4] == "AVAX" {
		network = EvmNetwork(networkLine[:4])
	}
	switch network {
	case Eth, Bnb, Pol, Avax:
		return network, true
	}
	return "", false
}

func ParseEvmNetwork(network string) (EvmNetwork, bool) {
	network = strings.ToUpper(network)

	if network == "MATIC" {
		network = "POL"
	}

	switch EvmNetwork(network) {
	case Eth, Bnb, Pol, Avax:
		return EvmNetwork(network), true
	}
	return "", false
}

func ParseEvm20Token(token string) (Evm20Token, bool) {
	token = strings.ToUpper(token)

	switch Evm20Token(token) {
	case USDT, USDC:
		return Evm20Token(token), true
	}
	return "", false
}

// wait for transaction
func WaitForTransactionSuccess(ctx context.Context, evmClient *EvmClient, txHashHex string) (*types.Receipt, error) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, errors.New("context deadline exceeded while waiting for transaction")

		case <-ticker.C:
			txReceipt, err := evmClient.GetTxReceipt(txHashHex)
			if err != nil {
				fmt.Printf("Error fetching transaction receipt: %s\n", err)
				continue
			}

			if txReceipt != nil {
				return txReceipt, nil
			}
		}
	}
}
