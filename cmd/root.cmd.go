package cmd

import (
	payments_cmd "crypto-gambling-admin/cmd/payments"
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/gorm"
	payments_service "crypto-gambling-admin/internal/service-control/payments-service"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
	"log"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

var ENVIROMENT string

var rootCmd = &cobra.Command{
	Use:   "crypto-gambling-admin",
	Short: "Crypto Gambling Administration CLI Tool",
	Long: `A comprehensive command-line interface for managing the Crypto Gambling platform.
This tool provides administrative capabilities for payment processing, blockchain operations,
and game management functions.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVarP(&ENVIROMENT, "environment", "e", "", "Environment to run the application (required). Options: 'dev' or 'prod'. This affects configuration loading for BaseUrl, Salt, EncryptedSymPass and AsymKeyFolder")
	rootCmd.MarkPersistentFlagRequired("environment")

	rootCmd.AddCommand(payments_cmd.PaymentsCmd)
}

func initConfig() {
	if ENVIROMENT == "dev" {
		urls.BaseUrl = os.Getenv("BASE_URL_DEV")
		utils.Salt = os.Getenv("DEV_SALT")
		utils.EncryptedSymPass = os.Getenv("DEV_ECRYPTED_SYMMETRIC_KEY")
		utils.AsymKeyFolder = os.Getenv("ASYM_KEY_FOLDER_DEV")

		gorm.Database = os.Getenv("DB_NAME_DEV")

		payments_service.EvmFundGasFeeAddress = os.Getenv("EVM_FUND_GASFEE_ADDRESS_DEV")
		payments_service.EvmFundGasFeePrivateKey = os.Getenv("EVM_FUND_GASFEE_PRIVATE_KEY_DEV")
		payments_service.EvmAddressDes = os.Getenv("EVM_ADDRESS_DES_DEV")
		mulFeeFloat, err := strconv.ParseFloat(os.Getenv("MUL_FEE_FLOAT_DEV"), 64) // Chuyển đổi sang float64
		if err != nil {
			log.Fatalf("Error parsing MUL_FEE_FLOAT_DEV: %v", err)
		}
		payments_service.MulFee = mulFeeFloat

		requests.RefreshToken = os.Getenv("ADMIN_REFRESH_TOKEN_DEV")
	} else {
		urls.BaseUrl = os.Getenv("BASE_URL_PROD")
		utils.Salt = os.Getenv("PROD_SALT")
		utils.EncryptedSymPass = os.Getenv("PROD_ECRYPTED_SYMMETRIC_KEY")
		utils.AsymKeyFolder = os.Getenv("ASYM_KEY_FOLDER_PROD")

		gorm.Database = os.Getenv("DB_NAME_PROD")

		payments_service.EvmFundGasFeeAddress = os.Getenv("EVM_FUND_GASFEE_ADDRESS_PROD")
		payments_service.EvmFundGasFeePrivateKey = os.Getenv("EVM_FUND_GASFEE_PRIVATE_KEY_PROD")
		payments_service.EvmAddressDes = os.Getenv("EVM_ADDRESS_DES_PROD")
		mulFeeFloat, err := strconv.ParseFloat(os.Getenv("MUL_FEE_FLOAT_PROD"), 64) // Chuyển đổi sang float64
		if err != nil {
			log.Fatalf("Error parsing MUL_FEE_FLOAT_PROD: %v", err)
		}
		payments_service.MulFee = mulFeeFloat

		requests.RefreshToken = os.Getenv("ADMIN_REFRESH_TOKEN_PROD")
	}
	urls.UpdatePath()
}
