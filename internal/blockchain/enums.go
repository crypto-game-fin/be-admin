package blockchain

type EvmNetwork string

const (
	Eth  EvmNetwork = "ETH"
	Bnb  EvmNetwork = "BNB"
	Pol  EvmNetwork = "POL"
	Avax EvmNetwork = "AVAX"
)

type EvmNetworkLine string

const (
	EthMainnet  EvmNetworkLine = "ETH_MAINNET"
	BnbMainnet  EvmNetworkLine = "BNB_MAINNET"
	PolMainnet  EvmNetworkLine = "POL_MAINNET"
	AvaxMainnet EvmNetworkLine = "AVAX_MAINNET"
	EthTestnet  EvmNetworkLine = "ETH_TESTNET"
	BnbTestnet  EvmNetworkLine = "BNB_TESTNET"
	PolTestnet  EvmNetworkLine = "POL_TESTNET"
	AvaxTestnet EvmNetworkLine = "AVAX_TESTNET"
)

type Evm20Token string

const (
	USDT Evm20Token = "USDT"
	USDC Evm20Token = "USDC"
)
