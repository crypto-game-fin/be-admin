package urls

import (
	_ "github.com/joho/godotenv/autoload"
)

var (
	BaseUrl string = ""

	userPath         = BaseUrl + "/user-service"
	RefreshTokenPath = userPath + "/user/refresh-token"

	paymentMainnetPath            = BaseUrl + "/payment-mainnet-service"
	paymentTestnetPath            = BaseUrl + "/payment-testnet-service"
	paymentAutoDepositMainnetPath = BaseUrl + "/payment-mainnet-auto-deposit-service"
	paymentAutoDepositTestnetPath = BaseUrl + "/payment-testnet-auto-deposit-service"

	GetPaymentMainnetPath = paymentMainnetPath + "/payment"
	GetPaymentTestnetPath = paymentTestnetPath + "/payment"

	InsertGatherMainnetPath = paymentMainnetPath + "/gather/insert"
	GetGatherMainnetPath    = paymentMainnetPath + "/gather"

	InsertGatherTestnetPath = paymentTestnetPath + "/gather/insert"
	GetGatherTestnetPath    = paymentTestnetPath + "/gather"

	GetUnSettleWithdrawByUSerIdMainnetPath = paymentMainnetPath + "/withdraw/get-unsettled-by-user-id"
	SettleWithdrawByIdMainnetPath          = paymentMainnetPath + "/withdraw/settle-by-id"
	RevertWithdrawByIdMainnetPath          = paymentMainnetPath + "/withdraw/revert-by-id"
	GetUnSettleWithdrawByUSerIdTestnetPath = paymentTestnetPath + "/withdraw/get-unsettled-by-user-id"
	SettleWithdrawByIdTestnetPath          = paymentTestnetPath + "/withdraw/settle-by-id"
	RevertWithdrawByIdTestnetPath          = paymentTestnetPath + "/withdraw/revert-by-id"

	CheckBlockChainMainnetPath            = paymentMainnetPath + "/blockchain/is-live"
	CheckBlockChainTestnetPath            = paymentTestnetPath + "/blockchain/is-live"
	CheckBlockChainAutoDepositMainnetPath = paymentAutoDepositMainnetPath + "/blockchain/is-live"
	CheckBlockChainAutoDepositTestnetPath = paymentAutoDepositTestnetPath + "/blockchain/is-live"
	InsertRpcApiKeyMainnetPath            = paymentMainnetPath + "/blockchain/insert-rpc-api-key"
	DeleteRpcApiKeyMainnetPath            = paymentMainnetPath + "/blockchain/delete-rpc-api-key"
	GetRpcApiKeyMainnetPath               = paymentMainnetPath + "/blockchain/get-rpc-api-key"

	InsertFundWalletMainnetPath  = paymentMainnetPath + "/fund-wallet/insert"
	DeleteFundWalletMainnetPath  = paymentMainnetPath + "/fund-wallet/delete"
	GetAllFundWalletMainnetPath  = paymentMainnetPath + "/fund-wallet/get-all"
	GetFundWalletByIdMainnetPath = paymentMainnetPath + "/fund-wallet/get-by-id"
	IsSufficientFundMainnetPath  = paymentMainnetPath + "/fund-wallet/is-sufficient"
	IsSufficientFundTestnetPath  = paymentTestnetPath + "/fund-wallet/is-sufficient"

	underOverPath                  = BaseUrl + "/under-over-service"
	SetUOIsLessWinPath             = underOverPath + "/dice-session/set-is-less-win"
	SetUONextSessionWinnerSidePath = underOverPath + "/dice-session/set-next-session-winner-side"
	GetUOSessionConfigPath         = underOverPath + "/dice-session/get-session-config"

	evenOddPath               = BaseUrl + "/even-odd-service"
	SetEONextWinnerOptionPath = evenOddPath + "/session/set-next-winner-option"
	SetEORemoveWorstResults   = evenOddPath + "/session/set-remove-worst-results"
	GetEOSessionConfigPath    = evenOddPath + "/session/get-session-config"
)

func UpdatePath() {
	userPath = BaseUrl + "/user-service"
	RefreshTokenPath = userPath + "/user/refresh-token"

	paymentMainnetPath = BaseUrl + "/payment-mainnet-service"
	paymentTestnetPath = BaseUrl + "/payment-testnet-service"
	paymentAutoDepositMainnetPath = BaseUrl + "/payment-mainnet-auto-deposit-service"
	paymentAutoDepositTestnetPath = BaseUrl + "/payment-testnet-auto-deposit-service"

	GetPaymentMainnetPath = paymentMainnetPath + "/payment"
	GetPaymentTestnetPath = paymentTestnetPath + "/payment"

	InsertGatherMainnetPath = paymentMainnetPath + "/gather/insert"
	GetGatherMainnetPath = paymentMainnetPath + "/gather"

	InsertGatherTestnetPath = paymentTestnetPath + "/gather/insert"
	GetGatherTestnetPath = paymentTestnetPath + "/gather"

	GetUnSettleWithdrawByUSerIdMainnetPath = paymentMainnetPath + "/withdraw/get-unsettled-by-user-id"
	SettleWithdrawByIdMainnetPath = paymentMainnetPath + "/withdraw/settle-by-id"
	RevertWithdrawByIdMainnetPath = paymentMainnetPath + "/withdraw/revert-by-id"
	GetUnSettleWithdrawByUSerIdTestnetPath = paymentTestnetPath + "/withdraw/get-unsettled-by-user-id"
	SettleWithdrawByIdTestnetPath = paymentTestnetPath + "/withdraw/settle-by-id"
	RevertWithdrawByIdTestnetPath = paymentTestnetPath + "/withdraw/revert-by-id"

	CheckBlockChainMainnetPath = paymentMainnetPath + "/blockchain/is-live"
	CheckBlockChainTestnetPath = paymentTestnetPath + "/blockchain/is-live"
	CheckBlockChainAutoDepositMainnetPath = paymentAutoDepositMainnetPath + "/blockchain/is-live"
	CheckBlockChainAutoDepositTestnetPath = paymentAutoDepositTestnetPath + "/blockchain/is-live"
	InsertRpcApiKeyMainnetPath = paymentMainnetPath + "/blockchain/insert-rpc-api-key"
	DeleteRpcApiKeyMainnetPath = paymentMainnetPath + "/blockchain/delete-rpc-api-key"
	GetRpcApiKeyMainnetPath = paymentMainnetPath + "/blockchain/get-rpc-api-key"

	InsertFundWalletMainnetPath = paymentMainnetPath + "/fund-wallet/insert"
	DeleteFundWalletMainnetPath = paymentMainnetPath + "/fund-wallet/delete"
	GetAllFundWalletMainnetPath = paymentMainnetPath + "/fund-wallet/get-all"
	GetFundWalletByIdMainnetPath = paymentMainnetPath + "/fund-wallet/get-by-id"
	IsSufficientFundMainnetPath = paymentMainnetPath + "/fund-wallet/is-sufficient"
	IsSufficientFundTestnetPath = paymentTestnetPath + "/fund-wallet/is-sufficient"

	underOverPath = BaseUrl + "/under-over-service"
	SetUOIsLessWinPath = underOverPath + "/dice-session/set-is-less-win"
	SetUONextSessionWinnerSidePath = underOverPath + "/dice-session/set-next-session-winner-side"
	GetUOSessionConfigPath = underOverPath + "/dice-session/get-session-config"

	evenOddPath = BaseUrl + "/even-odd-service"
	SetEONextWinnerOptionPath = evenOddPath + "/session/set-next-winner-option"
	SetEORemoveWorstResults = evenOddPath + "/session/set-remove-worst-results"
	GetEOSessionConfigPath = evenOddPath + "/session/get-session-config"
}
