package payments_exc

import (
	"crypto-gambling-admin/internal/blockchain"
	payments_service "crypto-gambling-admin/internal/service-control/payments-service"
	"crypto-gambling-admin/internal/service-control/payments-service/gathers"

	_ "github.com/joho/godotenv/autoload"

	"crypto-gambling-admin/internal/gorm/models"
	"crypto-gambling-admin/utils"
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/google/uuid"
)

type wallet struct {
	PrivateKey string `json:"privateKey"`
	Address    string `json:"address"`
}

func parseWallet(data interface{}) (*wallet, error) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	var wallet wallet
	err = json.Unmarshal(jsonBytes, &wallet)
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

type withdraw struct {
	gasBal           *big.Int
	tokenBal         *big.Int
	amountToWithdraw *big.Int
	fee              *big.Int
}

func calAmountToWithdraw(pocket *models.CryptoPocket, evmClient *blockchain.EvmClient) (*withdraw, error) {
	_, isGas := blockchain.ParseEvmNetwork(pocket.TokenName)
	evm20Token, isErc := blockchain.ParseEvm20Token(pocket.TokenName)
	var withdraw = &withdraw{}

	gasBalanceInWei, err := evmClient.BalanceGasInWei(pocket.AddressWallet, nil)
	if err != nil {
		return nil, err
	}
	withdraw.gasBal = gasBalanceInWei

	if isGas {
		withdraw.tokenBal = gasBalanceInWei
		feeInWei, err := evmClient.EsFeeToSendGas(payments_service.EvmAddressDes)
		if err != nil {
			return nil, err
		}
		mulFeeInWei := utils.MulBigIntFloatInAccurate(feeInWei, payments_service.MulFee)
		withdraw.fee = mulFeeInWei
		amountToWithdraw := new(big.Int).Sub(withdraw.tokenBal, withdraw.fee)
		if amountToWithdraw.Cmp(big.NewInt(0)) < 0 {
			return nil, fmt.Errorf("amount to withdraw is less than 0")
		}
		withdraw.amountToWithdraw = amountToWithdraw
	} else if isErc {
		tokenBalanceInWei, err := evmClient.BalanceTokenInWei(pocket.AddressWallet, evm20Token)
		if err != nil {
			return nil, err
		}
		feeInWei := evmClient.EsFeeToSendErc()
		mulFeeInWei := utils.MulBigIntFloatInAccurate(feeInWei, payments_service.MulFee)
		withdraw.fee = mulFeeInWei
		withdraw.tokenBal = tokenBalanceInWei
		withdraw.amountToWithdraw = tokenBalanceInWei
	} else {
		return nil, fmt.Errorf("cannot parse token name: %s", pocket.TokenName)
	}

	return withdraw, nil
}

func withdrawToDes(pocket *models.CryptoPocket, evmClient *blockchain.EvmClient, withdraw *withdraw) (string, error) {
	var txHash string
	var err error

	if withdraw.amountToWithdraw.Cmp(big.NewInt(0)) > 0 {
		fmt.Printf("gasBal: %s, fee: %s, amouthWithdraw: %s\n", withdraw.gasBal, withdraw.fee, withdraw.amountToWithdraw)
		if withdraw.gasBal.Cmp(withdraw.fee) <= 0 {
			gasFeeTxHash, err := evmClient.SendGas(payments_service.EvmFundGasFeePrivateKey, pocket.AddressWallet, withdraw.fee, uint64(42000))
			if err != nil {
				return "", fmt.Errorf("send gas fee on network %s for token %s error: %s", pocket.Network, pocket.TokenName, err)
			}
			fmt.Printf("Send gas fee on network %s for token %s successfully. TxHash: %s\n", pocket.Network, pocket.TokenName, gasFeeTxHash)
		}

		walletInterface, errDecrypt := utils.DecryptByPrivateKey(pocket.CryptedWallet)
		err = errDecrypt

		wallet, errPasrse := parseWallet(walletInterface)
		err = errPasrse

		_, isGas := blockchain.ParseEvmNetwork(pocket.TokenName)
		evm20Token, isErc := blockchain.ParseEvm20Token(pocket.TokenName)

		if isGas {
			txHash, err = evmClient.SendGas(wallet.PrivateKey, payments_service.EvmAddressDes, withdraw.amountToWithdraw, uint64(42000))
		} else if isErc {
			txHash, err = evmClient.SendToken(wallet.PrivateKey, payments_service.EvmAddressDes, withdraw.amountToWithdraw, evm20Token)
		} else {
			err = fmt.Errorf("cannot parse token name: %s", pocket.TokenName)
		}
		if txHash != "" {
			fmt.Printf("TxHash: %s\n", txHash)
		}
	} else {
		err = fmt.Errorf("amount to withdraw is less than 0")
	}
	return txHash, err
}

func gatherPocket(pocket *models.CryptoPocket, evmClient *blockchain.EvmClient) (*models.Gather, error) {
	var newGather *models.Gather
	var err error

	fmt.Printf("Withdraw on network %s for token %s\n", pocket.Network, pocket.TokenName)
	withdraw, err := calAmountToWithdraw(pocket, evmClient)
	if err != nil {
		return newGather, err
	}
	txHash, err := withdrawToDes(pocket, evmClient, withdraw)
	if err != nil {
		return newGather, err
	}
	newGather, err = gathers.InsertGather(pocket, txHash)
	return newGather, err
}

func GatherPaymentsHasBal(payments map[uuid.UUID][]*models.CryptoPocket) map[uuid.UUID][]*models.Gather {
	var gatherByPaymentId = make(map[uuid.UUID][]*models.Gather)
	for paymentId, pockets := range payments {
		fmt.Printf("Withdraw from Payment ID: %s\n", paymentId)

		for _, pocket := range pockets {
			evmClient, err := utils.GetClientbyPocket(pocket)
			if err != nil {
				fmt.Printf("Cannot get client on network %s for token %s Error: %s\n", pocket.Network, pocket.TokenName, err)
				continue
			}
			newGather, err := gatherPocket(pocket, evmClient)
			if err != nil {
				fmt.Printf("Cannot gather pocket on network %s for token %s Error: %s\n", pocket.Network, pocket.TokenName, err)
				continue
			}
			gatherByPaymentId[paymentId] = append(gatherByPaymentId[paymentId], newGather)
		}
	}
	return gatherByPaymentId
}
