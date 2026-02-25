package blockchain

import (
	usdteth "crypto-gambling-admin/abi/usdt-eth"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type IHoldTokenContract interface {
	BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error)
	Transfer(opts *bind.TransactOpts, toAddress common.Address, valueWei *big.Int) (*types.Transaction, error)
	Decimals(opts *bind.CallOpts) (uint8, error)
	GetDecimals() uint8
}

type ITokenContract interface {
	BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error)
	Transfer(opts *bind.TransactOpts, toAddress common.Address, valueWei *big.Int) (*types.Transaction, error)
	Decimals(opts *bind.CallOpts) (uint8, error)
}

type TokenContract struct {
	contract ITokenContract
	Decimal  uint8
}

func (contract *TokenContract) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	return contract.contract.BalanceOf(opts, account)
}

func (contract *TokenContract) Transfer(opts *bind.TransactOpts, toAddress common.Address, valueWei *big.Int) (*types.Transaction, error) {
	return contract.contract.Transfer(opts, toAddress, valueWei)
}

func (contract *TokenContract) Decimals(opts *bind.CallOpts) (uint8, error) {
	return contract.contract.Decimals(opts)
}

func (contract *TokenContract) GetDecimals() uint8 {
	return contract.Decimal
}

type UsdtEthContract struct {
	contract *usdteth.Usdteth
	Decimal  uint8
}

func (contract *UsdtEthContract) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	return contract.contract.BalanceOf(opts, account)
}

func (contract *UsdtEthContract) Transfer(opts *bind.TransactOpts, toAddress common.Address, valueWei *big.Int) (*types.Transaction, error) {
	return contract.contract.Transfer(opts, toAddress, valueWei)
}

func (contract *UsdtEthContract) Decimals(opts *bind.CallOpts) (uint8, error) {
	decimalsBigInt, err := contract.contract.Decimals(opts)
	if err != nil {
		return 0, err
	}
	if decimalsBigInt.Uint64() > 255 {
		return 0, fmt.Errorf("decimals value is too large: %v", decimalsBigInt)
	}
	return uint8(decimalsBigInt.Uint64()), nil
}

func (contract *UsdtEthContract) GetDecimals() uint8 {
	return contract.Decimal
}
