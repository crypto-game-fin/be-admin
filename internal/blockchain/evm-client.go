package blockchain

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	_ "github.com/joho/godotenv/autoload"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type EvmClient struct {
	client    *ethclient.Client
	contracts map[Evm20Token]IHoldTokenContract
}

func (emvClient *EvmClient) GetContract(token Evm20Token) (IHoldTokenContract, bool) {
	contract, ok := emvClient.contracts[token]
	return contract, ok
}

// Gas
func (evmClient *EvmClient) BalanceGasInWei(addressInHex string, blockNumber *big.Int) (*big.Int, error) {
	balance, err := evmClient.client.BalanceAt(context.Background(), common.HexToAddress(addressInHex), blockNumber)
	if err != nil {
		return nil, err
	}
	return balance, nil
}

func (evmClient *EvmClient) SendGas(privKeySenderHex string, toAddressHex string, valueWei *big.Int, gasLimit uint64) (string, error) {
	if privKeySenderHex[:2] == "0x" {
		privKeySenderHex = privKeySenderHex[2:]
	}

	privateKey, err := crypto.HexToECDSA(privKeySenderHex)
	if err != nil {
		return "", fmt.Errorf("private key invalid: %v", err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return "", fmt.Errorf("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := evmClient.client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return "", fmt.Errorf("cannot get nonce: %v", err)
	}

	gasPrice, err := evmClient.client.SuggestGasPrice(context.Background())
	if err != nil {
		return "", fmt.Errorf("suggest gas price casuse error: %v", err)
	}

	toAddress := common.HexToAddress(toAddressHex)
	var data []byte
	tx := types.NewTransaction(nonce, toAddress, valueWei, gasLimit, gasPrice, data)

	chainID, err := evmClient.client.ChainID(context.Background())
	if err != nil {
		return "", fmt.Errorf("cannot get chain id: %v", err)
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return "", err
	}

	err = evmClient.client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		return "", fmt.Errorf("cannot send transaction: %v", err)
	}

	return signedTx.Hash().Hex(), nil
}

func (evmClient *EvmClient) BalPendingGasInWei(addressInHex string) (*big.Int, error) {
	balance, err := evmClient.client.PendingBalanceAt(context.Background(), common.HexToAddress(addressInHex))
	if err != nil {
		return nil, err
	}
	return balance, nil
}

// Token
func (evmClient *EvmClient) BalanceTokenInWei(addressInHex string, tokenType Evm20Token) (*big.Int, error) {
	contract, isExist := evmClient.contracts[tokenType]
	if !isExist {
		return nil, fmt.Errorf("contract for token %s is not initialized", tokenType)
	}
	balance, err := contract.BalanceOf(&bind.CallOpts{}, common.HexToAddress(addressInHex))
	if err != nil {
		return nil, err
	}
	return balance, nil
}

func (evmClient *EvmClient) SendToken(privKeySenderHex string, toAddressHex string, valueWei *big.Int, tokenType Evm20Token) (string, error) {
	if privKeySenderHex[:2] == "0x" {
		privKeySenderHex = privKeySenderHex[2:]
	}
	privateKey, err := crypto.HexToECDSA(privKeySenderHex)
	if err != nil {
		return "", fmt.Errorf("SendToken failed private key invalid: %v", err)
	}

	publicKeyECDSA, ok := privateKey.Public().(*ecdsa.PublicKey)
	if !ok {
		return "", fmt.Errorf("SendToken failed cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	// cal nonce
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := evmClient.client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return "", fmt.Errorf("SendToken failed cannot get nonce: %v", err)
	}

	// cal gas price
	gasPrice, err := evmClient.client.SuggestGasPrice(context.Background())
	if err != nil {
		return "", fmt.Errorf("SendToken failed suggest gas price casuse error: %v", err)
	}

	chainID, err := evmClient.client.ChainID(context.Background())
	if err != nil {
		return "", fmt.Errorf("SendToken failed cannot get chain id: %v", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		return "", fmt.Errorf("SendToken failed cannot create auth: %v", err)
	}

	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)
	auth.GasLimit = uint64(BaseGasLimitForErc20Transfer)
	auth.GasPrice = gasPrice

	contract, ok := evmClient.contracts[tokenType]
	if !ok {
		return "", fmt.Errorf("SendToken failed contract for token %s is not initialized", tokenType)
	}

	tx, err := contract.Transfer(auth, common.HexToAddress(toAddressHex), valueWei)
	if err != nil {
		return "", fmt.Errorf("cannot send token: %v", err)
	}

	return tx.Hash().Hex(), nil
}

// Utils
func (evmClient *EvmClient) EsFeeToSendGas(toAddressHex string) (*big.Int, error) {
	client := evmClient.client

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		return nil, fmt.Errorf("cannot get gas price: %v", err)
	}

	toAddress := common.HexToAddress(toAddressHex)

	gasLimit, err := client.EstimateGas(context.Background(), ethereum.CallMsg{
		To:   &toAddress,
		Data: []byte{},
	})
	if err != nil {
		return nil, fmt.Errorf("cannot estimate gas: %v", err)
	}

	fee := new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(gasLimit))

	return fee, nil
}

func (evmClient *EvmClient) EsFeeToSendErc() *big.Int {
	feeInt := FeeToSendErc20InWei[Eth]
	return new(big.Int).SetUint64(feeInt)
}

func (evmClient *EvmClient) GetTxReceipt(txHashInHex string) (*types.Receipt, error) {
	client := evmClient.client

	txHash := common.HexToHash(txHashInHex)

	receipt, err := client.TransactionReceipt(context.Background(), txHash)
	if err != nil {
		return nil, fmt.Errorf("cannot get transaction receipt: %v", err)
	}

	return receipt, nil
} // test ky lai ham nay vao ngay mai
