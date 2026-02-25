package blockchain

import (
	"fmt"
	// "log"

	usdcavax "crypto-gambling-admin/abi/usdc-avax"
	usdcbnb "crypto-gambling-admin/abi/usdc-bnb"
	usdceth "crypto-gambling-admin/abi/usdc-eth"
	usdcpol "crypto-gambling-admin/abi/usdc-pol"
	usdtavax "crypto-gambling-admin/abi/usdt-avax"
	usdtbnb "crypto-gambling-admin/abi/usdt-bnb"
	usdteth "crypto-gambling-admin/abi/usdt-eth"
	usdtpol "crypto-gambling-admin/abi/usdt-pol"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

var EvmManager *EvmMananger

func newContractInstance(client *ethclient.Client, tokenName Evm20Token, network EvmNetworkLine) (IHoldTokenContract, error) {

	contractAddressHex := ContractAddresses[network][tokenName]
	if contractAddressHex == "" {
		return nil, fmt.Errorf("contract address is empty")
	}
	contractAddress := common.HexToAddress(contractAddressHex)
	switch tokenName {
	case USDT:
		switch network {
		case EthMainnet, EthTestnet:
			contract, err := usdteth.NewUsdteth(contractAddress, client)
			if err != nil {
				return nil, err
			}
			usdtEthContract := &UsdtEthContract{
				contract: contract,
			}
			decimals, err := usdtEthContract.Decimals(nil)
			if err != nil {
				return nil, err
			}
			usdtEthContract.Decimal = decimals
			return usdtEthContract, nil
		case BnbMainnet, BnbTestnet:
			contract, err := usdtbnb.NewUsdtbnb(contractAddress, client)
			if err != nil {
				return nil, err
			}
			decimals, err := contract.Decimals(nil)
			if err != nil {
				return nil, err
			}
			return &TokenContract{
				contract: contract,
				Decimal:  decimals,
			}, nil
		case PolMainnet, PolTestnet:
			contract, err := usdtpol.NewUsdtpol(contractAddress, client)
			if err != nil {
				return nil, err
			}
			decimals, err := contract.Decimals(nil)
			if err != nil {
				return nil, err
			}
			return &TokenContract{
				contract: contract,
				Decimal:  decimals,
			}, nil
		case AvaxMainnet, AvaxTestnet:
			contract, err := usdtavax.NewUsdtavax(contractAddress, client)
			if err != nil {
				return nil, err
			}
			decimals, err := contract.Decimals(nil)
			if err != nil {
				return nil, err
			}
			return &TokenContract{
				contract: contract,
				Decimal:  decimals,
			}, nil
		default:
			return nil, fmt.Errorf("unsupported network: %s", network)
		}
	case USDC:
		switch network {
		case EthMainnet, EthTestnet:
			contract, err := usdceth.NewUsdceth(contractAddress, client)
			if err != nil {
				return nil, err
			}
			decimals, err := contract.Decimals(nil)
			if err != nil {
				return nil, err
			}
			return &TokenContract{
				contract: contract,
				Decimal:  decimals,
			}, nil
		case BnbMainnet, BnbTestnet:
			contract, err := usdcbnb.NewUsdcbnb(contractAddress, client)
			if err != nil {
				return nil, err
			}
			decimals, err := contract.Decimals(nil)
			if err != nil {
				return nil, err
			}
			return &TokenContract{
				contract: contract,
				Decimal:  decimals,
			}, nil
		case PolMainnet, PolTestnet:
			contract, err := usdcpol.NewUsdcpol(contractAddress, client)
			if err != nil {
				return nil, err
			}
			decimals, err := contract.Decimals(nil)
			if err != nil {
				return nil, err
			}
			return &TokenContract{
				contract: contract,
				Decimal:  decimals,
			}, nil
		case AvaxMainnet, AvaxTestnet:
			contract, err := usdcavax.NewUsdcavax(contractAddress, client)
			if err != nil {
				return nil, err
			}
			decimals, err := contract.Decimals(nil)
			if err != nil {
				return nil, err
			}
			return &TokenContract{
				contract: contract,
				Decimal:  decimals,
			}, nil
		default:
			return nil, fmt.Errorf("unsupported network: %s", network)
		}
	default:
		return nil, fmt.Errorf("unsupported token: %s", tokenName)
	}
}

func Init() {
	EvmManager = &EvmMananger{
		evmClients: map[EvmNetworkLine]*EvmClient{},
	}
	EvmManager.evmClients = make(map[EvmNetworkLine]*EvmClient)

	for network, rpcUrl := range EvmRpcUrl {
		evmClient := &EvmClient{}

		client, err := ethclient.Dial(rpcUrl)
		if err != nil {
			// log.Printf("cannot connect to %s: %v", network, err)
			continue
		}
		evmClient.client = client

		contracts := make(map[Evm20Token]IHoldTokenContract)
		evmClient.contracts = contracts

		for _, token := range EvmTokens {
			contract, err := newContractInstance(client, token, network)
			if err != nil {
				// log.Printf("%s %s cannot create contract instance: %v", token, network, err)
				continue
			}
			evmClient.contracts[token] = contract
		}

		(EvmManager.evmClients)[network] = evmClient
	}
}
