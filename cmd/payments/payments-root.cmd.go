package payments_cmd

import (
	"crypto-gambling-admin/internal/blockchain"
	"crypto-gambling-admin/internal/gorm"
	"crypto-gambling-admin/internal/gorm/repositories"
	"crypto-gambling-admin/utils"

	"github.com/spf13/cobra"
)

var createCryptoKeyPairCmd = &cobra.Command{
	Use:   "create-key-pair",
	Short: "Create a new RSA key pair for users crypto poeckets and put it in to root-folder/crypto-key/{current-date}/",
	Long:  `Create a new RSA key pair for users crypto poeckets and put it in to root-folder/crypto-key/{current-date}/`,
	Run: func(cmd *cobra.Command, args []string) {
		utils.CreateKeyPair()
	},
}

var PaymentsCmd = &cobra.Command{
	Use:   "payment",
	Short: "Control services related to payments from server",
	Long:  `Control services gather, withdraw, blockchain, fund-wallet of payments from server`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		gorm.Init()
		repositories.Init(gorm.Db.Db)
		blockchain.Init()
	},
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	PaymentsCmd.PersistentFlags().BoolP("is-mainnet", "m", false, "Specify if the network line is mainnet or testnet")

	// utils create key pair
	PaymentsCmd.AddCommand(createCryptoKeyPairCmd)

	// Gather
	PaymentsCmd.AddCommand(gatherRootCmd)

	// control blockchain
	PaymentsCmd.AddCommand(chainRootCmd)

	// fund wallet
	PaymentsCmd.AddCommand(fundWalletRootCmd)

	// withdraw
	PaymentsCmd.AddCommand(withdrawRootCmd)
}
