package payments_service

import (
	"os"

	_ "github.com/joho/godotenv/autoload"
)

var EvmFundGasFeeAddress = os.Getenv("EVM_FUND_GASFEE_ADDRESS_DEV")
var EvmFundGasFeePrivateKey = os.Getenv("EVM_FUND_GASFEE_PRIVATE_KEY_DEV")
var EvmAddressDes = os.Getenv("EVM_ADDRESS_DES_DEV")
var MulFee = 2.5
