package blockchain

import "os"

var (
	UsdtEthMainnetAddress = "0xdAC17F958D2ee523a2206206994597C13D831ec7"
	UsdcEthMainnetAddress = "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"

	UsdtBnbMainnetAddress = "0x55d398326f99059fF775485246999027B3197955"
	UsdcBnbMainnetAddress = "0x8AC76a51cc950d9822D68b83fE1Ad97B32Cd580d"

	UsdtPolMainnetAddress = "0xc2132D05D31c914a87C6611C10748AEb04B58e8F"
	UsdcPolMainnetAddress = "0x3c499c542cEF5E3811e1192ce70d8cC03d5c3359"

	UsdtAvaxMainnetAddress = "0x9702230A8Ea53601f5cD2dc00fDBc13d4dF4A8c7"
	UsdcAvaxMainnetAddress = "0xB97EF9Ef8734C71904D8002F8b6Bc66Dd9c48a6E"

	UsdtEthTestnetAddress = "0xB89364e6853C8EF59160E4B4458b65224640CCAa"
	UsdcEthTestnetAddress = "0x3CAd85A4F2ccE897F5858d8ED4C5Df59412E93ca"

	UsdtBnbTestnetAddress = "0x566377D40F550c47B97931E77E7548df0E5BdDE6"
	UsdcBnbTestnetAddress = "0x6FfaC2ba8280b48D552afa77A8f757420F443fE5"

	UsdtPolTestnetAddress = "0x4c7B2747bDB40Ef5d1bDb5F7272619a53d5f230C"
	UsdcPolTestnetAddress = "0x6828d1E411e8fF8d3200515361d74644405e51A4"

	EthMainnetUrl                string = os.Getenv("ETH_MAINNET_URL")
	EthTestnetUrl                string = os.Getenv("ETH_TESTNET_URL")
	BnbMainnetUrl                string = os.Getenv("BNB_MAINNET_URL")
	BnbTestnetUrl                string = os.Getenv("BNB_TESTNET_URL")
	PolMainnetUrl                string = os.Getenv("POL_MAINNET_URL")
	PolTestnetUrl                string = os.Getenv("POL_TESTNET_URL")
	AvaxMainnetUrl               string = os.Getenv("AVAX_MAINNET_URL")
	AvaxTestnetUrl               string = os.Getenv("AVAX_TESTNET_URL")
	EvmRpcUrl                           = createEvmRpcUrl()
	BaseGasLimitForErc20Transfer uint64 = 100000
	FeeToSendErc20InWei                 = map[EvmNetwork]uint64{
		Eth:  1500000000000000,
		Bnb:  60000000000000,
		Pol:  8000000000000000,
		Avax: 2000000000000000,
	}

	EvmTokens               = []Evm20Token{USDT, USDC}
	SignificantErc20Balance = map[Evm20Token]float64{
		USDT: 5,
		USDC: 5,
	}
	SignificantGasBalance = map[EvmNetwork]float64{
		Eth:  0.01,
		Bnb:  0.05,
		Pol:  10,
		Avax: 0.5,
	}
	EvmGasDecimals = map[EvmNetwork]int{
		Eth:  18,
		Bnb:  18,
		Pol:  18,
		Avax: 18,
	}
	ContractAddresses = map[EvmNetworkLine]map[Evm20Token]string{
		"ETH_MAINNET": {
			"USDT": UsdtEthMainnetAddress,
			"USDC": UsdcEthMainnetAddress,
		},
		"BNB_MAINNET": {
			"USDT": UsdtBnbMainnetAddress,
			"USDC": UsdcBnbMainnetAddress,
		},
		"POL_MAINNET": {
			"USDT": UsdtPolMainnetAddress,
			"USDC": UsdcPolMainnetAddress,
		},
		"AVAX_MAINNET": {
			"USDT": UsdtAvaxMainnetAddress,
			"USDC": UsdcAvaxMainnetAddress,
		},
		"ETH_TESTNET": {
			"USDT": UsdtEthTestnetAddress,
			"USDC": UsdcEthTestnetAddress,
		},
		"BNB_TESTNET": {
			"USDT": UsdtBnbTestnetAddress,
			"USDC": UsdcBnbTestnetAddress,
		},
		"POL_TESTNET": {
			"USDT": UsdtPolTestnetAddress,
			"USDC": UsdcPolTestnetAddress,
		},
		"AVAX_TESTNET": {
			"USDT": "",
			"USDC": "",
		},
	}
)

func createEvmRpcUrl() map[EvmNetworkLine]string {
	evmRpcUrl := make(map[EvmNetworkLine]string)
	evmRpcUrl[EthMainnet] = EthMainnetUrl
	evmRpcUrl[EthTestnet] = EthTestnetUrl
	evmRpcUrl[BnbMainnet] = BnbMainnetUrl
	evmRpcUrl[BnbTestnet] = BnbTestnetUrl
	evmRpcUrl[PolMainnet] = PolMainnetUrl
	evmRpcUrl[PolTestnet] = PolTestnetUrl
	evmRpcUrl[AvaxMainnet] = AvaxMainnetUrl
	evmRpcUrl[AvaxTestnet] = AvaxTestnetUrl
	return evmRpcUrl
}
