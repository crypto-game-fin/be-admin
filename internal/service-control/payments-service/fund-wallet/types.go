package fundwallet

type TSupportFiatCurrencies string

const (
	USD TSupportFiatCurrencies = "usd"
	VND TSupportFiatCurrencies = "vnd"
)

type TSupportedToken string

const (
	USDT TSupportedToken = "usdt"
	USDC TSupportedToken = "usdc"
	ETH  TSupportedToken = "eth"
	BNB  TSupportedToken = "bnb"
	POL  TSupportedToken = "pol"
)

type TSupportNetwork string

const (
	ETH_NETWORK TSupportNetwork = "eth"
	BNB_NETWORK TSupportNetwork = "bnb"
	POL_NETWORK TSupportNetwork = "pol"
)
