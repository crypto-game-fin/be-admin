// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package usdtavax

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// UsdtavaxMetaData contains all meta data concerning the Usdtavax contract.
var UsdtavaxMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"}],\"name\":\"BlockPlaced\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"}],\"name\":\"BlockReleased\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_blockedUser\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_balance\",\"type\":\"uint256\"}],\"name\":\"DestroyedBlockedFunds\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_destination\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_contract\",\"type\":\"address\"}],\"name\":\"NewPrivilegedContract\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"Redeem\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_contract\",\"type\":\"address\"}],\"name\":\"RemovedPrivilegedContract\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_trustedDeFiContract\",\"type\":\"address\"}],\"name\":\"addPrivilegedContract\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"}],\"name\":\"addToBlockedList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_blockedUser\",\"type\":\"address\"}],\"name\":\"destroyBlockedFunds\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_symbol\",\"type\":\"string\"},{\"internalType\":\"uint8\",\"name\":\"_decimals\",\"type\":\"uint8\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isBlocked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isTrusted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_destination\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_recipients\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_values\",\"type\":\"uint256[]\"}],\"name\":\"multiTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"redeem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"}],\"name\":\"removeFromBlockedList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_trustedDeFiContract\",\"type\":\"address\"}],\"name\":\"removePrivilegedContract\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// UsdtavaxABI is the input ABI used to generate the binding from.
// Deprecated: Use UsdtavaxMetaData.ABI instead.
var UsdtavaxABI = UsdtavaxMetaData.ABI

// Usdtavax is an auto generated Go binding around an Ethereum contract.
type Usdtavax struct {
	UsdtavaxCaller     // Read-only binding to the contract
	UsdtavaxTransactor // Write-only binding to the contract
	UsdtavaxFilterer   // Log filterer for contract events
}

// UsdtavaxCaller is an auto generated read-only Go binding around an Ethereum contract.
type UsdtavaxCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UsdtavaxTransactor is an auto generated write-only Go binding around an Ethereum contract.
type UsdtavaxTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UsdtavaxFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type UsdtavaxFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UsdtavaxSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type UsdtavaxSession struct {
	Contract     *Usdtavax         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// UsdtavaxCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type UsdtavaxCallerSession struct {
	Contract *UsdtavaxCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// UsdtavaxTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type UsdtavaxTransactorSession struct {
	Contract     *UsdtavaxTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// UsdtavaxRaw is an auto generated low-level Go binding around an Ethereum contract.
type UsdtavaxRaw struct {
	Contract *Usdtavax // Generic contract binding to access the raw methods on
}

// UsdtavaxCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type UsdtavaxCallerRaw struct {
	Contract *UsdtavaxCaller // Generic read-only contract binding to access the raw methods on
}

// UsdtavaxTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type UsdtavaxTransactorRaw struct {
	Contract *UsdtavaxTransactor // Generic write-only contract binding to access the raw methods on
}

// NewUsdtavax creates a new instance of Usdtavax, bound to a specific deployed contract.
func NewUsdtavax(address common.Address, backend bind.ContractBackend) (*Usdtavax, error) {
	contract, err := bindUsdtavax(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Usdtavax{UsdtavaxCaller: UsdtavaxCaller{contract: contract}, UsdtavaxTransactor: UsdtavaxTransactor{contract: contract}, UsdtavaxFilterer: UsdtavaxFilterer{contract: contract}}, nil
}

// NewUsdtavaxCaller creates a new read-only instance of Usdtavax, bound to a specific deployed contract.
func NewUsdtavaxCaller(address common.Address, caller bind.ContractCaller) (*UsdtavaxCaller, error) {
	contract, err := bindUsdtavax(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &UsdtavaxCaller{contract: contract}, nil
}

// NewUsdtavaxTransactor creates a new write-only instance of Usdtavax, bound to a specific deployed contract.
func NewUsdtavaxTransactor(address common.Address, transactor bind.ContractTransactor) (*UsdtavaxTransactor, error) {
	contract, err := bindUsdtavax(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &UsdtavaxTransactor{contract: contract}, nil
}

// NewUsdtavaxFilterer creates a new log filterer instance of Usdtavax, bound to a specific deployed contract.
func NewUsdtavaxFilterer(address common.Address, filterer bind.ContractFilterer) (*UsdtavaxFilterer, error) {
	contract, err := bindUsdtavax(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &UsdtavaxFilterer{contract: contract}, nil
}

// bindUsdtavax binds a generic wrapper to an already deployed contract.
func bindUsdtavax(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := UsdtavaxMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Usdtavax *UsdtavaxRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Usdtavax.Contract.UsdtavaxCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Usdtavax *UsdtavaxRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usdtavax.Contract.UsdtavaxTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Usdtavax *UsdtavaxRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Usdtavax.Contract.UsdtavaxTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Usdtavax *UsdtavaxCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Usdtavax.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Usdtavax *UsdtavaxTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usdtavax.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Usdtavax *UsdtavaxTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Usdtavax.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Usdtavax *UsdtavaxCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Usdtavax.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Usdtavax *UsdtavaxSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _Usdtavax.Contract.DOMAINSEPARATOR(&_Usdtavax.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Usdtavax *UsdtavaxCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _Usdtavax.Contract.DOMAINSEPARATOR(&_Usdtavax.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address _owner, address _spender) view returns(uint256)
func (_Usdtavax *UsdtavaxCaller) Allowance(opts *bind.CallOpts, _owner common.Address, _spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Usdtavax.contract.Call(opts, &out, "allowance", _owner, _spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address _owner, address _spender) view returns(uint256)
func (_Usdtavax *UsdtavaxSession) Allowance(_owner common.Address, _spender common.Address) (*big.Int, error) {
	return _Usdtavax.Contract.Allowance(&_Usdtavax.CallOpts, _owner, _spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address _owner, address _spender) view returns(uint256)
func (_Usdtavax *UsdtavaxCallerSession) Allowance(_owner common.Address, _spender common.Address) (*big.Int, error) {
	return _Usdtavax.Contract.Allowance(&_Usdtavax.CallOpts, _owner, _spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_Usdtavax *UsdtavaxCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Usdtavax.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_Usdtavax *UsdtavaxSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _Usdtavax.Contract.BalanceOf(&_Usdtavax.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_Usdtavax *UsdtavaxCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _Usdtavax.Contract.BalanceOf(&_Usdtavax.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Usdtavax *UsdtavaxCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _Usdtavax.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Usdtavax *UsdtavaxSession) Decimals() (uint8, error) {
	return _Usdtavax.Contract.Decimals(&_Usdtavax.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Usdtavax *UsdtavaxCallerSession) Decimals() (uint8, error) {
	return _Usdtavax.Contract.Decimals(&_Usdtavax.CallOpts)
}

// IsBlocked is a free data retrieval call binding the contract method 0xfbac3951.
//
// Solidity: function isBlocked(address ) view returns(bool)
func (_Usdtavax *UsdtavaxCaller) IsBlocked(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _Usdtavax.contract.Call(opts, &out, "isBlocked", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsBlocked is a free data retrieval call binding the contract method 0xfbac3951.
//
// Solidity: function isBlocked(address ) view returns(bool)
func (_Usdtavax *UsdtavaxSession) IsBlocked(arg0 common.Address) (bool, error) {
	return _Usdtavax.Contract.IsBlocked(&_Usdtavax.CallOpts, arg0)
}

// IsBlocked is a free data retrieval call binding the contract method 0xfbac3951.
//
// Solidity: function isBlocked(address ) view returns(bool)
func (_Usdtavax *UsdtavaxCallerSession) IsBlocked(arg0 common.Address) (bool, error) {
	return _Usdtavax.Contract.IsBlocked(&_Usdtavax.CallOpts, arg0)
}

// IsTrusted is a free data retrieval call binding the contract method 0x96d64879.
//
// Solidity: function isTrusted(address ) view returns(bool)
func (_Usdtavax *UsdtavaxCaller) IsTrusted(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _Usdtavax.contract.Call(opts, &out, "isTrusted", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTrusted is a free data retrieval call binding the contract method 0x96d64879.
//
// Solidity: function isTrusted(address ) view returns(bool)
func (_Usdtavax *UsdtavaxSession) IsTrusted(arg0 common.Address) (bool, error) {
	return _Usdtavax.Contract.IsTrusted(&_Usdtavax.CallOpts, arg0)
}

// IsTrusted is a free data retrieval call binding the contract method 0x96d64879.
//
// Solidity: function isTrusted(address ) view returns(bool)
func (_Usdtavax *UsdtavaxCallerSession) IsTrusted(arg0 common.Address) (bool, error) {
	return _Usdtavax.Contract.IsTrusted(&_Usdtavax.CallOpts, arg0)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Usdtavax *UsdtavaxCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Usdtavax.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Usdtavax *UsdtavaxSession) Name() (string, error) {
	return _Usdtavax.Contract.Name(&_Usdtavax.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Usdtavax *UsdtavaxCallerSession) Name() (string, error) {
	return _Usdtavax.Contract.Name(&_Usdtavax.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_Usdtavax *UsdtavaxCaller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Usdtavax.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_Usdtavax *UsdtavaxSession) Nonces(owner common.Address) (*big.Int, error) {
	return _Usdtavax.Contract.Nonces(&_Usdtavax.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_Usdtavax *UsdtavaxCallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _Usdtavax.Contract.Nonces(&_Usdtavax.CallOpts, owner)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Usdtavax *UsdtavaxCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Usdtavax.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Usdtavax *UsdtavaxSession) Owner() (common.Address, error) {
	return _Usdtavax.Contract.Owner(&_Usdtavax.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Usdtavax *UsdtavaxCallerSession) Owner() (common.Address, error) {
	return _Usdtavax.Contract.Owner(&_Usdtavax.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Usdtavax *UsdtavaxCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Usdtavax.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Usdtavax *UsdtavaxSession) Symbol() (string, error) {
	return _Usdtavax.Contract.Symbol(&_Usdtavax.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Usdtavax *UsdtavaxCallerSession) Symbol() (string, error) {
	return _Usdtavax.Contract.Symbol(&_Usdtavax.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Usdtavax *UsdtavaxCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Usdtavax.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Usdtavax *UsdtavaxSession) TotalSupply() (*big.Int, error) {
	return _Usdtavax.Contract.TotalSupply(&_Usdtavax.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Usdtavax *UsdtavaxCallerSession) TotalSupply() (*big.Int, error) {
	return _Usdtavax.Contract.TotalSupply(&_Usdtavax.CallOpts)
}

// AddPrivilegedContract is a paid mutator transaction binding the contract method 0x5546efd8.
//
// Solidity: function addPrivilegedContract(address _trustedDeFiContract) returns()
func (_Usdtavax *UsdtavaxTransactor) AddPrivilegedContract(opts *bind.TransactOpts, _trustedDeFiContract common.Address) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "addPrivilegedContract", _trustedDeFiContract)
}

// AddPrivilegedContract is a paid mutator transaction binding the contract method 0x5546efd8.
//
// Solidity: function addPrivilegedContract(address _trustedDeFiContract) returns()
func (_Usdtavax *UsdtavaxSession) AddPrivilegedContract(_trustedDeFiContract common.Address) (*types.Transaction, error) {
	return _Usdtavax.Contract.AddPrivilegedContract(&_Usdtavax.TransactOpts, _trustedDeFiContract)
}

// AddPrivilegedContract is a paid mutator transaction binding the contract method 0x5546efd8.
//
// Solidity: function addPrivilegedContract(address _trustedDeFiContract) returns()
func (_Usdtavax *UsdtavaxTransactorSession) AddPrivilegedContract(_trustedDeFiContract common.Address) (*types.Transaction, error) {
	return _Usdtavax.Contract.AddPrivilegedContract(&_Usdtavax.TransactOpts, _trustedDeFiContract)
}

// AddToBlockedList is a paid mutator transaction binding the contract method 0x3c7c9b90.
//
// Solidity: function addToBlockedList(address _user) returns()
func (_Usdtavax *UsdtavaxTransactor) AddToBlockedList(opts *bind.TransactOpts, _user common.Address) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "addToBlockedList", _user)
}

// AddToBlockedList is a paid mutator transaction binding the contract method 0x3c7c9b90.
//
// Solidity: function addToBlockedList(address _user) returns()
func (_Usdtavax *UsdtavaxSession) AddToBlockedList(_user common.Address) (*types.Transaction, error) {
	return _Usdtavax.Contract.AddToBlockedList(&_Usdtavax.TransactOpts, _user)
}

// AddToBlockedList is a paid mutator transaction binding the contract method 0x3c7c9b90.
//
// Solidity: function addToBlockedList(address _user) returns()
func (_Usdtavax *UsdtavaxTransactorSession) AddToBlockedList(_user common.Address) (*types.Transaction, error) {
	return _Usdtavax.Contract.AddToBlockedList(&_Usdtavax.TransactOpts, _user)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_Usdtavax *UsdtavaxTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_Usdtavax *UsdtavaxSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.Approve(&_Usdtavax.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_Usdtavax *UsdtavaxTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.Approve(&_Usdtavax.TransactOpts, spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_Usdtavax *UsdtavaxTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_Usdtavax *UsdtavaxSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.DecreaseAllowance(&_Usdtavax.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_Usdtavax *UsdtavaxTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.DecreaseAllowance(&_Usdtavax.TransactOpts, spender, subtractedValue)
}

// DestroyBlockedFunds is a paid mutator transaction binding the contract method 0x0e27a385.
//
// Solidity: function destroyBlockedFunds(address _blockedUser) returns()
func (_Usdtavax *UsdtavaxTransactor) DestroyBlockedFunds(opts *bind.TransactOpts, _blockedUser common.Address) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "destroyBlockedFunds", _blockedUser)
}

// DestroyBlockedFunds is a paid mutator transaction binding the contract method 0x0e27a385.
//
// Solidity: function destroyBlockedFunds(address _blockedUser) returns()
func (_Usdtavax *UsdtavaxSession) DestroyBlockedFunds(_blockedUser common.Address) (*types.Transaction, error) {
	return _Usdtavax.Contract.DestroyBlockedFunds(&_Usdtavax.TransactOpts, _blockedUser)
}

// DestroyBlockedFunds is a paid mutator transaction binding the contract method 0x0e27a385.
//
// Solidity: function destroyBlockedFunds(address _blockedUser) returns()
func (_Usdtavax *UsdtavaxTransactorSession) DestroyBlockedFunds(_blockedUser common.Address) (*types.Transaction, error) {
	return _Usdtavax.Contract.DestroyBlockedFunds(&_Usdtavax.TransactOpts, _blockedUser)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_Usdtavax *UsdtavaxTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_Usdtavax *UsdtavaxSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.IncreaseAllowance(&_Usdtavax.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_Usdtavax *UsdtavaxTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.IncreaseAllowance(&_Usdtavax.TransactOpts, spender, addedValue)
}

// Initialize is a paid mutator transaction binding the contract method 0x1624f6c6.
//
// Solidity: function initialize(string _name, string _symbol, uint8 _decimals) returns()
func (_Usdtavax *UsdtavaxTransactor) Initialize(opts *bind.TransactOpts, _name string, _symbol string, _decimals uint8) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "initialize", _name, _symbol, _decimals)
}

// Initialize is a paid mutator transaction binding the contract method 0x1624f6c6.
//
// Solidity: function initialize(string _name, string _symbol, uint8 _decimals) returns()
func (_Usdtavax *UsdtavaxSession) Initialize(_name string, _symbol string, _decimals uint8) (*types.Transaction, error) {
	return _Usdtavax.Contract.Initialize(&_Usdtavax.TransactOpts, _name, _symbol, _decimals)
}

// Initialize is a paid mutator transaction binding the contract method 0x1624f6c6.
//
// Solidity: function initialize(string _name, string _symbol, uint8 _decimals) returns()
func (_Usdtavax *UsdtavaxTransactorSession) Initialize(_name string, _symbol string, _decimals uint8) (*types.Transaction, error) {
	return _Usdtavax.Contract.Initialize(&_Usdtavax.TransactOpts, _name, _symbol, _decimals)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address _destination, uint256 _amount) returns()
func (_Usdtavax *UsdtavaxTransactor) Mint(opts *bind.TransactOpts, _destination common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "mint", _destination, _amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address _destination, uint256 _amount) returns()
func (_Usdtavax *UsdtavaxSession) Mint(_destination common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.Mint(&_Usdtavax.TransactOpts, _destination, _amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address _destination, uint256 _amount) returns()
func (_Usdtavax *UsdtavaxTransactorSession) Mint(_destination common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.Mint(&_Usdtavax.TransactOpts, _destination, _amount)
}

// MultiTransfer is a paid mutator transaction binding the contract method 0x1e89d545.
//
// Solidity: function multiTransfer(address[] _recipients, uint256[] _values) returns()
func (_Usdtavax *UsdtavaxTransactor) MultiTransfer(opts *bind.TransactOpts, _recipients []common.Address, _values []*big.Int) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "multiTransfer", _recipients, _values)
}

// MultiTransfer is a paid mutator transaction binding the contract method 0x1e89d545.
//
// Solidity: function multiTransfer(address[] _recipients, uint256[] _values) returns()
func (_Usdtavax *UsdtavaxSession) MultiTransfer(_recipients []common.Address, _values []*big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.MultiTransfer(&_Usdtavax.TransactOpts, _recipients, _values)
}

// MultiTransfer is a paid mutator transaction binding the contract method 0x1e89d545.
//
// Solidity: function multiTransfer(address[] _recipients, uint256[] _values) returns()
func (_Usdtavax *UsdtavaxTransactorSession) MultiTransfer(_recipients []common.Address, _values []*big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.MultiTransfer(&_Usdtavax.TransactOpts, _recipients, _values)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usdtavax *UsdtavaxTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usdtavax *UsdtavaxSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usdtavax.Contract.Permit(&_Usdtavax.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Usdtavax *UsdtavaxTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Usdtavax.Contract.Permit(&_Usdtavax.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Redeem is a paid mutator transaction binding the contract method 0xdb006a75.
//
// Solidity: function redeem(uint256 _amount) returns()
func (_Usdtavax *UsdtavaxTransactor) Redeem(opts *bind.TransactOpts, _amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "redeem", _amount)
}

// Redeem is a paid mutator transaction binding the contract method 0xdb006a75.
//
// Solidity: function redeem(uint256 _amount) returns()
func (_Usdtavax *UsdtavaxSession) Redeem(_amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.Redeem(&_Usdtavax.TransactOpts, _amount)
}

// Redeem is a paid mutator transaction binding the contract method 0xdb006a75.
//
// Solidity: function redeem(uint256 _amount) returns()
func (_Usdtavax *UsdtavaxTransactorSession) Redeem(_amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.Redeem(&_Usdtavax.TransactOpts, _amount)
}

// RemoveFromBlockedList is a paid mutator transaction binding the contract method 0x1a14f449.
//
// Solidity: function removeFromBlockedList(address _user) returns()
func (_Usdtavax *UsdtavaxTransactor) RemoveFromBlockedList(opts *bind.TransactOpts, _user common.Address) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "removeFromBlockedList", _user)
}

// RemoveFromBlockedList is a paid mutator transaction binding the contract method 0x1a14f449.
//
// Solidity: function removeFromBlockedList(address _user) returns()
func (_Usdtavax *UsdtavaxSession) RemoveFromBlockedList(_user common.Address) (*types.Transaction, error) {
	return _Usdtavax.Contract.RemoveFromBlockedList(&_Usdtavax.TransactOpts, _user)
}

// RemoveFromBlockedList is a paid mutator transaction binding the contract method 0x1a14f449.
//
// Solidity: function removeFromBlockedList(address _user) returns()
func (_Usdtavax *UsdtavaxTransactorSession) RemoveFromBlockedList(_user common.Address) (*types.Transaction, error) {
	return _Usdtavax.Contract.RemoveFromBlockedList(&_Usdtavax.TransactOpts, _user)
}

// RemovePrivilegedContract is a paid mutator transaction binding the contract method 0xde355a3c.
//
// Solidity: function removePrivilegedContract(address _trustedDeFiContract) returns()
func (_Usdtavax *UsdtavaxTransactor) RemovePrivilegedContract(opts *bind.TransactOpts, _trustedDeFiContract common.Address) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "removePrivilegedContract", _trustedDeFiContract)
}

// RemovePrivilegedContract is a paid mutator transaction binding the contract method 0xde355a3c.
//
// Solidity: function removePrivilegedContract(address _trustedDeFiContract) returns()
func (_Usdtavax *UsdtavaxSession) RemovePrivilegedContract(_trustedDeFiContract common.Address) (*types.Transaction, error) {
	return _Usdtavax.Contract.RemovePrivilegedContract(&_Usdtavax.TransactOpts, _trustedDeFiContract)
}

// RemovePrivilegedContract is a paid mutator transaction binding the contract method 0xde355a3c.
//
// Solidity: function removePrivilegedContract(address _trustedDeFiContract) returns()
func (_Usdtavax *UsdtavaxTransactorSession) RemovePrivilegedContract(_trustedDeFiContract common.Address) (*types.Transaction, error) {
	return _Usdtavax.Contract.RemovePrivilegedContract(&_Usdtavax.TransactOpts, _trustedDeFiContract)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Usdtavax *UsdtavaxTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Usdtavax *UsdtavaxSession) RenounceOwnership() (*types.Transaction, error) {
	return _Usdtavax.Contract.RenounceOwnership(&_Usdtavax.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Usdtavax *UsdtavaxTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _Usdtavax.Contract.RenounceOwnership(&_Usdtavax.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _recipient, uint256 _amount) returns(bool)
func (_Usdtavax *UsdtavaxTransactor) Transfer(opts *bind.TransactOpts, _recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "transfer", _recipient, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _recipient, uint256 _amount) returns(bool)
func (_Usdtavax *UsdtavaxSession) Transfer(_recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.Transfer(&_Usdtavax.TransactOpts, _recipient, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _recipient, uint256 _amount) returns(bool)
func (_Usdtavax *UsdtavaxTransactorSession) Transfer(_recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.Transfer(&_Usdtavax.TransactOpts, _recipient, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _sender, address _recipient, uint256 _amount) returns(bool)
func (_Usdtavax *UsdtavaxTransactor) TransferFrom(opts *bind.TransactOpts, _sender common.Address, _recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "transferFrom", _sender, _recipient, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _sender, address _recipient, uint256 _amount) returns(bool)
func (_Usdtavax *UsdtavaxSession) TransferFrom(_sender common.Address, _recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.TransferFrom(&_Usdtavax.TransactOpts, _sender, _recipient, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _sender, address _recipient, uint256 _amount) returns(bool)
func (_Usdtavax *UsdtavaxTransactorSession) TransferFrom(_sender common.Address, _recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _Usdtavax.Contract.TransferFrom(&_Usdtavax.TransactOpts, _sender, _recipient, _amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Usdtavax *UsdtavaxTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _Usdtavax.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Usdtavax *UsdtavaxSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Usdtavax.Contract.TransferOwnership(&_Usdtavax.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Usdtavax *UsdtavaxTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Usdtavax.Contract.TransferOwnership(&_Usdtavax.TransactOpts, newOwner)
}

// UsdtavaxApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the Usdtavax contract.
type UsdtavaxApprovalIterator struct {
	Event *UsdtavaxApproval // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *UsdtavaxApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdtavaxApproval)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(UsdtavaxApproval)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *UsdtavaxApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdtavaxApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdtavaxApproval represents a Approval event raised by the Usdtavax contract.
type UsdtavaxApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_Usdtavax *UsdtavaxFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*UsdtavaxApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _Usdtavax.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &UsdtavaxApprovalIterator{contract: _Usdtavax.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_Usdtavax *UsdtavaxFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *UsdtavaxApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _Usdtavax.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdtavaxApproval)
				if err := _Usdtavax.contract.UnpackLog(event, "Approval", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_Usdtavax *UsdtavaxFilterer) ParseApproval(log types.Log) (*UsdtavaxApproval, error) {
	event := new(UsdtavaxApproval)
	if err := _Usdtavax.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdtavaxBlockPlacedIterator is returned from FilterBlockPlaced and is used to iterate over the raw logs and unpacked data for BlockPlaced events raised by the Usdtavax contract.
type UsdtavaxBlockPlacedIterator struct {
	Event *UsdtavaxBlockPlaced // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *UsdtavaxBlockPlacedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdtavaxBlockPlaced)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(UsdtavaxBlockPlaced)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *UsdtavaxBlockPlacedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdtavaxBlockPlacedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdtavaxBlockPlaced represents a BlockPlaced event raised by the Usdtavax contract.
type UsdtavaxBlockPlaced struct {
	User common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterBlockPlaced is a free log retrieval operation binding the contract event 0x406bbf2d8d145125adf1198d2cf8a67c66cc4bb0ab01c37dccd4f7c0aae1e7c7.
//
// Solidity: event BlockPlaced(address indexed _user)
func (_Usdtavax *UsdtavaxFilterer) FilterBlockPlaced(opts *bind.FilterOpts, _user []common.Address) (*UsdtavaxBlockPlacedIterator, error) {

	var _userRule []interface{}
	for _, _userItem := range _user {
		_userRule = append(_userRule, _userItem)
	}

	logs, sub, err := _Usdtavax.contract.FilterLogs(opts, "BlockPlaced", _userRule)
	if err != nil {
		return nil, err
	}
	return &UsdtavaxBlockPlacedIterator{contract: _Usdtavax.contract, event: "BlockPlaced", logs: logs, sub: sub}, nil
}

// WatchBlockPlaced is a free log subscription operation binding the contract event 0x406bbf2d8d145125adf1198d2cf8a67c66cc4bb0ab01c37dccd4f7c0aae1e7c7.
//
// Solidity: event BlockPlaced(address indexed _user)
func (_Usdtavax *UsdtavaxFilterer) WatchBlockPlaced(opts *bind.WatchOpts, sink chan<- *UsdtavaxBlockPlaced, _user []common.Address) (event.Subscription, error) {

	var _userRule []interface{}
	for _, _userItem := range _user {
		_userRule = append(_userRule, _userItem)
	}

	logs, sub, err := _Usdtavax.contract.WatchLogs(opts, "BlockPlaced", _userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdtavaxBlockPlaced)
				if err := _Usdtavax.contract.UnpackLog(event, "BlockPlaced", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBlockPlaced is a log parse operation binding the contract event 0x406bbf2d8d145125adf1198d2cf8a67c66cc4bb0ab01c37dccd4f7c0aae1e7c7.
//
// Solidity: event BlockPlaced(address indexed _user)
func (_Usdtavax *UsdtavaxFilterer) ParseBlockPlaced(log types.Log) (*UsdtavaxBlockPlaced, error) {
	event := new(UsdtavaxBlockPlaced)
	if err := _Usdtavax.contract.UnpackLog(event, "BlockPlaced", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdtavaxBlockReleasedIterator is returned from FilterBlockReleased and is used to iterate over the raw logs and unpacked data for BlockReleased events raised by the Usdtavax contract.
type UsdtavaxBlockReleasedIterator struct {
	Event *UsdtavaxBlockReleased // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *UsdtavaxBlockReleasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdtavaxBlockReleased)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(UsdtavaxBlockReleased)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *UsdtavaxBlockReleasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdtavaxBlockReleasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdtavaxBlockReleased represents a BlockReleased event raised by the Usdtavax contract.
type UsdtavaxBlockReleased struct {
	User common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterBlockReleased is a free log retrieval operation binding the contract event 0x665918c9e02eb2fd85acca3969cb054fc84c138e60ec4af22ab6ef2fd4c93c27.
//
// Solidity: event BlockReleased(address indexed _user)
func (_Usdtavax *UsdtavaxFilterer) FilterBlockReleased(opts *bind.FilterOpts, _user []common.Address) (*UsdtavaxBlockReleasedIterator, error) {

	var _userRule []interface{}
	for _, _userItem := range _user {
		_userRule = append(_userRule, _userItem)
	}

	logs, sub, err := _Usdtavax.contract.FilterLogs(opts, "BlockReleased", _userRule)
	if err != nil {
		return nil, err
	}
	return &UsdtavaxBlockReleasedIterator{contract: _Usdtavax.contract, event: "BlockReleased", logs: logs, sub: sub}, nil
}

// WatchBlockReleased is a free log subscription operation binding the contract event 0x665918c9e02eb2fd85acca3969cb054fc84c138e60ec4af22ab6ef2fd4c93c27.
//
// Solidity: event BlockReleased(address indexed _user)
func (_Usdtavax *UsdtavaxFilterer) WatchBlockReleased(opts *bind.WatchOpts, sink chan<- *UsdtavaxBlockReleased, _user []common.Address) (event.Subscription, error) {

	var _userRule []interface{}
	for _, _userItem := range _user {
		_userRule = append(_userRule, _userItem)
	}

	logs, sub, err := _Usdtavax.contract.WatchLogs(opts, "BlockReleased", _userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdtavaxBlockReleased)
				if err := _Usdtavax.contract.UnpackLog(event, "BlockReleased", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBlockReleased is a log parse operation binding the contract event 0x665918c9e02eb2fd85acca3969cb054fc84c138e60ec4af22ab6ef2fd4c93c27.
//
// Solidity: event BlockReleased(address indexed _user)
func (_Usdtavax *UsdtavaxFilterer) ParseBlockReleased(log types.Log) (*UsdtavaxBlockReleased, error) {
	event := new(UsdtavaxBlockReleased)
	if err := _Usdtavax.contract.UnpackLog(event, "BlockReleased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdtavaxDestroyedBlockedFundsIterator is returned from FilterDestroyedBlockedFunds and is used to iterate over the raw logs and unpacked data for DestroyedBlockedFunds events raised by the Usdtavax contract.
type UsdtavaxDestroyedBlockedFundsIterator struct {
	Event *UsdtavaxDestroyedBlockedFunds // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *UsdtavaxDestroyedBlockedFundsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdtavaxDestroyedBlockedFunds)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(UsdtavaxDestroyedBlockedFunds)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *UsdtavaxDestroyedBlockedFundsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdtavaxDestroyedBlockedFundsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdtavaxDestroyedBlockedFunds represents a DestroyedBlockedFunds event raised by the Usdtavax contract.
type UsdtavaxDestroyedBlockedFunds struct {
	BlockedUser common.Address
	Balance     *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterDestroyedBlockedFunds is a free log retrieval operation binding the contract event 0x6a2859ae7902313752498feb80a014e6e7275fe964c79aa965db815db1c7f1e9.
//
// Solidity: event DestroyedBlockedFunds(address indexed _blockedUser, uint256 _balance)
func (_Usdtavax *UsdtavaxFilterer) FilterDestroyedBlockedFunds(opts *bind.FilterOpts, _blockedUser []common.Address) (*UsdtavaxDestroyedBlockedFundsIterator, error) {

	var _blockedUserRule []interface{}
	for _, _blockedUserItem := range _blockedUser {
		_blockedUserRule = append(_blockedUserRule, _blockedUserItem)
	}

	logs, sub, err := _Usdtavax.contract.FilterLogs(opts, "DestroyedBlockedFunds", _blockedUserRule)
	if err != nil {
		return nil, err
	}
	return &UsdtavaxDestroyedBlockedFundsIterator{contract: _Usdtavax.contract, event: "DestroyedBlockedFunds", logs: logs, sub: sub}, nil
}

// WatchDestroyedBlockedFunds is a free log subscription operation binding the contract event 0x6a2859ae7902313752498feb80a014e6e7275fe964c79aa965db815db1c7f1e9.
//
// Solidity: event DestroyedBlockedFunds(address indexed _blockedUser, uint256 _balance)
func (_Usdtavax *UsdtavaxFilterer) WatchDestroyedBlockedFunds(opts *bind.WatchOpts, sink chan<- *UsdtavaxDestroyedBlockedFunds, _blockedUser []common.Address) (event.Subscription, error) {

	var _blockedUserRule []interface{}
	for _, _blockedUserItem := range _blockedUser {
		_blockedUserRule = append(_blockedUserRule, _blockedUserItem)
	}

	logs, sub, err := _Usdtavax.contract.WatchLogs(opts, "DestroyedBlockedFunds", _blockedUserRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdtavaxDestroyedBlockedFunds)
				if err := _Usdtavax.contract.UnpackLog(event, "DestroyedBlockedFunds", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDestroyedBlockedFunds is a log parse operation binding the contract event 0x6a2859ae7902313752498feb80a014e6e7275fe964c79aa965db815db1c7f1e9.
//
// Solidity: event DestroyedBlockedFunds(address indexed _blockedUser, uint256 _balance)
func (_Usdtavax *UsdtavaxFilterer) ParseDestroyedBlockedFunds(log types.Log) (*UsdtavaxDestroyedBlockedFunds, error) {
	event := new(UsdtavaxDestroyedBlockedFunds)
	if err := _Usdtavax.contract.UnpackLog(event, "DestroyedBlockedFunds", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdtavaxMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the Usdtavax contract.
type UsdtavaxMintIterator struct {
	Event *UsdtavaxMint // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *UsdtavaxMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdtavaxMint)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(UsdtavaxMint)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *UsdtavaxMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdtavaxMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdtavaxMint represents a Mint event raised by the Usdtavax contract.
type UsdtavaxMint struct {
	Destination common.Address
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0x0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d4121396885.
//
// Solidity: event Mint(address indexed _destination, uint256 _amount)
func (_Usdtavax *UsdtavaxFilterer) FilterMint(opts *bind.FilterOpts, _destination []common.Address) (*UsdtavaxMintIterator, error) {

	var _destinationRule []interface{}
	for _, _destinationItem := range _destination {
		_destinationRule = append(_destinationRule, _destinationItem)
	}

	logs, sub, err := _Usdtavax.contract.FilterLogs(opts, "Mint", _destinationRule)
	if err != nil {
		return nil, err
	}
	return &UsdtavaxMintIterator{contract: _Usdtavax.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0x0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d4121396885.
//
// Solidity: event Mint(address indexed _destination, uint256 _amount)
func (_Usdtavax *UsdtavaxFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *UsdtavaxMint, _destination []common.Address) (event.Subscription, error) {

	var _destinationRule []interface{}
	for _, _destinationItem := range _destination {
		_destinationRule = append(_destinationRule, _destinationItem)
	}

	logs, sub, err := _Usdtavax.contract.WatchLogs(opts, "Mint", _destinationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdtavaxMint)
				if err := _Usdtavax.contract.UnpackLog(event, "Mint", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMint is a log parse operation binding the contract event 0x0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d4121396885.
//
// Solidity: event Mint(address indexed _destination, uint256 _amount)
func (_Usdtavax *UsdtavaxFilterer) ParseMint(log types.Log) (*UsdtavaxMint, error) {
	event := new(UsdtavaxMint)
	if err := _Usdtavax.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdtavaxNewPrivilegedContractIterator is returned from FilterNewPrivilegedContract and is used to iterate over the raw logs and unpacked data for NewPrivilegedContract events raised by the Usdtavax contract.
type UsdtavaxNewPrivilegedContractIterator struct {
	Event *UsdtavaxNewPrivilegedContract // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *UsdtavaxNewPrivilegedContractIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdtavaxNewPrivilegedContract)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(UsdtavaxNewPrivilegedContract)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *UsdtavaxNewPrivilegedContractIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdtavaxNewPrivilegedContractIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdtavaxNewPrivilegedContract represents a NewPrivilegedContract event raised by the Usdtavax contract.
type UsdtavaxNewPrivilegedContract struct {
	Contract common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterNewPrivilegedContract is a free log retrieval operation binding the contract event 0x783cda63e44f9c07bbe4cf839a147c52931d0cd508a4930af9d1656a1201f036.
//
// Solidity: event NewPrivilegedContract(address indexed _contract)
func (_Usdtavax *UsdtavaxFilterer) FilterNewPrivilegedContract(opts *bind.FilterOpts, _contract []common.Address) (*UsdtavaxNewPrivilegedContractIterator, error) {

	var _contractRule []interface{}
	for _, _contractItem := range _contract {
		_contractRule = append(_contractRule, _contractItem)
	}

	logs, sub, err := _Usdtavax.contract.FilterLogs(opts, "NewPrivilegedContract", _contractRule)
	if err != nil {
		return nil, err
	}
	return &UsdtavaxNewPrivilegedContractIterator{contract: _Usdtavax.contract, event: "NewPrivilegedContract", logs: logs, sub: sub}, nil
}

// WatchNewPrivilegedContract is a free log subscription operation binding the contract event 0x783cda63e44f9c07bbe4cf839a147c52931d0cd508a4930af9d1656a1201f036.
//
// Solidity: event NewPrivilegedContract(address indexed _contract)
func (_Usdtavax *UsdtavaxFilterer) WatchNewPrivilegedContract(opts *bind.WatchOpts, sink chan<- *UsdtavaxNewPrivilegedContract, _contract []common.Address) (event.Subscription, error) {

	var _contractRule []interface{}
	for _, _contractItem := range _contract {
		_contractRule = append(_contractRule, _contractItem)
	}

	logs, sub, err := _Usdtavax.contract.WatchLogs(opts, "NewPrivilegedContract", _contractRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdtavaxNewPrivilegedContract)
				if err := _Usdtavax.contract.UnpackLog(event, "NewPrivilegedContract", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNewPrivilegedContract is a log parse operation binding the contract event 0x783cda63e44f9c07bbe4cf839a147c52931d0cd508a4930af9d1656a1201f036.
//
// Solidity: event NewPrivilegedContract(address indexed _contract)
func (_Usdtavax *UsdtavaxFilterer) ParseNewPrivilegedContract(log types.Log) (*UsdtavaxNewPrivilegedContract, error) {
	event := new(UsdtavaxNewPrivilegedContract)
	if err := _Usdtavax.contract.UnpackLog(event, "NewPrivilegedContract", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdtavaxOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the Usdtavax contract.
type UsdtavaxOwnershipTransferredIterator struct {
	Event *UsdtavaxOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *UsdtavaxOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdtavaxOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(UsdtavaxOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *UsdtavaxOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdtavaxOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdtavaxOwnershipTransferred represents a OwnershipTransferred event raised by the Usdtavax contract.
type UsdtavaxOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Usdtavax *UsdtavaxFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*UsdtavaxOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Usdtavax.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &UsdtavaxOwnershipTransferredIterator{contract: _Usdtavax.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Usdtavax *UsdtavaxFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *UsdtavaxOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Usdtavax.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdtavaxOwnershipTransferred)
				if err := _Usdtavax.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Usdtavax *UsdtavaxFilterer) ParseOwnershipTransferred(log types.Log) (*UsdtavaxOwnershipTransferred, error) {
	event := new(UsdtavaxOwnershipTransferred)
	if err := _Usdtavax.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdtavaxRedeemIterator is returned from FilterRedeem and is used to iterate over the raw logs and unpacked data for Redeem events raised by the Usdtavax contract.
type UsdtavaxRedeemIterator struct {
	Event *UsdtavaxRedeem // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *UsdtavaxRedeemIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdtavaxRedeem)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(UsdtavaxRedeem)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *UsdtavaxRedeemIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdtavaxRedeemIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdtavaxRedeem represents a Redeem event raised by the Usdtavax contract.
type UsdtavaxRedeem struct {
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterRedeem is a free log retrieval operation binding the contract event 0x702d5967f45f6513a38ffc42d6ba9bf230bd40e8f53b16363c7eb4fd2deb9a44.
//
// Solidity: event Redeem(uint256 _amount)
func (_Usdtavax *UsdtavaxFilterer) FilterRedeem(opts *bind.FilterOpts) (*UsdtavaxRedeemIterator, error) {

	logs, sub, err := _Usdtavax.contract.FilterLogs(opts, "Redeem")
	if err != nil {
		return nil, err
	}
	return &UsdtavaxRedeemIterator{contract: _Usdtavax.contract, event: "Redeem", logs: logs, sub: sub}, nil
}

// WatchRedeem is a free log subscription operation binding the contract event 0x702d5967f45f6513a38ffc42d6ba9bf230bd40e8f53b16363c7eb4fd2deb9a44.
//
// Solidity: event Redeem(uint256 _amount)
func (_Usdtavax *UsdtavaxFilterer) WatchRedeem(opts *bind.WatchOpts, sink chan<- *UsdtavaxRedeem) (event.Subscription, error) {

	logs, sub, err := _Usdtavax.contract.WatchLogs(opts, "Redeem")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdtavaxRedeem)
				if err := _Usdtavax.contract.UnpackLog(event, "Redeem", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRedeem is a log parse operation binding the contract event 0x702d5967f45f6513a38ffc42d6ba9bf230bd40e8f53b16363c7eb4fd2deb9a44.
//
// Solidity: event Redeem(uint256 _amount)
func (_Usdtavax *UsdtavaxFilterer) ParseRedeem(log types.Log) (*UsdtavaxRedeem, error) {
	event := new(UsdtavaxRedeem)
	if err := _Usdtavax.contract.UnpackLog(event, "Redeem", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdtavaxRemovedPrivilegedContractIterator is returned from FilterRemovedPrivilegedContract and is used to iterate over the raw logs and unpacked data for RemovedPrivilegedContract events raised by the Usdtavax contract.
type UsdtavaxRemovedPrivilegedContractIterator struct {
	Event *UsdtavaxRemovedPrivilegedContract // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *UsdtavaxRemovedPrivilegedContractIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdtavaxRemovedPrivilegedContract)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(UsdtavaxRemovedPrivilegedContract)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *UsdtavaxRemovedPrivilegedContractIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdtavaxRemovedPrivilegedContractIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdtavaxRemovedPrivilegedContract represents a RemovedPrivilegedContract event raised by the Usdtavax contract.
type UsdtavaxRemovedPrivilegedContract struct {
	Contract common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterRemovedPrivilegedContract is a free log retrieval operation binding the contract event 0xdda50bf0570e969140ea1a415f2cd2636674ab5a19402b052918462b58c4297e.
//
// Solidity: event RemovedPrivilegedContract(address indexed _contract)
func (_Usdtavax *UsdtavaxFilterer) FilterRemovedPrivilegedContract(opts *bind.FilterOpts, _contract []common.Address) (*UsdtavaxRemovedPrivilegedContractIterator, error) {

	var _contractRule []interface{}
	for _, _contractItem := range _contract {
		_contractRule = append(_contractRule, _contractItem)
	}

	logs, sub, err := _Usdtavax.contract.FilterLogs(opts, "RemovedPrivilegedContract", _contractRule)
	if err != nil {
		return nil, err
	}
	return &UsdtavaxRemovedPrivilegedContractIterator{contract: _Usdtavax.contract, event: "RemovedPrivilegedContract", logs: logs, sub: sub}, nil
}

// WatchRemovedPrivilegedContract is a free log subscription operation binding the contract event 0xdda50bf0570e969140ea1a415f2cd2636674ab5a19402b052918462b58c4297e.
//
// Solidity: event RemovedPrivilegedContract(address indexed _contract)
func (_Usdtavax *UsdtavaxFilterer) WatchRemovedPrivilegedContract(opts *bind.WatchOpts, sink chan<- *UsdtavaxRemovedPrivilegedContract, _contract []common.Address) (event.Subscription, error) {

	var _contractRule []interface{}
	for _, _contractItem := range _contract {
		_contractRule = append(_contractRule, _contractItem)
	}

	logs, sub, err := _Usdtavax.contract.WatchLogs(opts, "RemovedPrivilegedContract", _contractRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdtavaxRemovedPrivilegedContract)
				if err := _Usdtavax.contract.UnpackLog(event, "RemovedPrivilegedContract", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRemovedPrivilegedContract is a log parse operation binding the contract event 0xdda50bf0570e969140ea1a415f2cd2636674ab5a19402b052918462b58c4297e.
//
// Solidity: event RemovedPrivilegedContract(address indexed _contract)
func (_Usdtavax *UsdtavaxFilterer) ParseRemovedPrivilegedContract(log types.Log) (*UsdtavaxRemovedPrivilegedContract, error) {
	event := new(UsdtavaxRemovedPrivilegedContract)
	if err := _Usdtavax.contract.UnpackLog(event, "RemovedPrivilegedContract", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UsdtavaxTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the Usdtavax contract.
type UsdtavaxTransferIterator struct {
	Event *UsdtavaxTransfer // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *UsdtavaxTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UsdtavaxTransfer)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(UsdtavaxTransfer)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *UsdtavaxTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UsdtavaxTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UsdtavaxTransfer represents a Transfer event raised by the Usdtavax contract.
type UsdtavaxTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_Usdtavax *UsdtavaxFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*UsdtavaxTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Usdtavax.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &UsdtavaxTransferIterator{contract: _Usdtavax.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_Usdtavax *UsdtavaxFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *UsdtavaxTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Usdtavax.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UsdtavaxTransfer)
				if err := _Usdtavax.contract.UnpackLog(event, "Transfer", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_Usdtavax *UsdtavaxFilterer) ParseTransfer(log types.Log) (*UsdtavaxTransfer, error) {
	event := new(UsdtavaxTransfer)
	if err := _Usdtavax.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
