package payments_cmd

import (
	fundwalletsoucre "crypto-gambling-admin/fund-wallet"
	fundwallet "crypto-gambling-admin/internal/service-control/payments-service/fund-wallet"
	"crypto-gambling-admin/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var insertFundWalletCmd = &cobra.Command{
	Use:   "insert",
	Short: "Register new fund wallet",
	Long: `Add a new fund wallet to the system from configuration.

This command will:
1. Read wallet configurations from the fund-wallet source
2. Register each wallet with specified parameters:
   - Network (ETH, BNB, POL)
   - Token type
   - Mainnet/Testnet status
   - Wallet address and credentials

The command processes each wallet independently and reports
success or failure for each registration.`,
	Run: func(cmd *cobra.Command, args []string) {
		fundwallets, err := fundwalletsoucre.GetFundWallets()
		if err != nil {
			fmt.Printf("Cannot get fund wallets: %s\n", err)
			return
		}

		for _, wallet := range fundwallets {
			data, err := fundwallet.InsertFundWallet(wallet.IsMainnet, wallet.TokenName, wallet.Network, &wallet.Wallet)
			if err != nil {
				fmt.Printf("Cannot insert %s %s %s %t: %s\n", wallet.Wallet.Address, wallet.TokenName, wallet.Network, wallet.IsMainnet, err)
				continue
			}
			utils.PrintStruct(data)
		}
	},
}

var delFundWalletCmd = &cobra.Command{
	Use:   "del",
	Short: "Remove fund wallet",
	Long: `Delete a specific fund wallet from the system by its ID.

Required Flags:
  --id, -i    Unique identifier of the fund wallet to delete

The command will:
1. Verify the wallet exists
2. Remove it from the system
3. Report the deletion status

Note: This operation cannot be undone. Use with caution.`,
	Run: func(cmd *cobra.Command, args []string) {
		fundWalletId := cmd.Flag("id").Value.String()
		isDeleted, err := fundwallet.DeleteFundWallet(fundWalletId)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("Fund wallet with ID %s has been %s.\n", fundWalletId, map[bool]string{true: "deleted successfully", false: "not found or could not be deleted"}[isDeleted])
	},
}

var getFundWalletCmd = &cobra.Command{
	Use:   "get-all",
	Short: "List fund wallets",
	Long: `Display all registered fund wallets and their current status.

This command provides detailed information about each wallet:
- Wallet address
- Network and token type
- Current balance
- Mainnet/Testnet status

The command also calculates and displays standardized balances
for each wallet and provides a total count of registered wallets.`,
	Run: func(cmd *cobra.Command, args []string) {
		fundwallets, err := fundwallet.GetAllFundWalletMainnet()
		if err != nil {
			fmt.Println(err)
			return
		}

		for _, fundwallet := range fundwallets {
			balInStandard, err := utils.GetPocketBalanceByFundWalletDTO(fundwallet)
			if err != nil {
				fmt.Printf("Cannot get balance of %s %s %s %t: %s\n", fundwallet.Address, fundwallet.Network, fundwallet.TokenName, fundwallet.IsMainnet, err)
				continue
			}
			fundwallet.Balance = fmt.Sprintf("%.18f", balInStandard)
			utils.PrintStruct(fundwallet)
		}
		fmt.Printf("Total fund wallets: %d\n", len(fundwallets))
	},
}

var fundWalletRootCmd = &cobra.Command{
	Use:   "fund-wallet",
	Short: "Fund wallet management",
	Long: `Manage system fund wallets for cryptocurrency operations.

Available Commands:
  insert     Register new fund wallets from configuration
  del        Remove specific fund wallet
  get-all    List all registered fund wallets

These commands help maintain the platform's fund wallet infrastructure,
allowing registration, monitoring, and management of wallets used
for various cryptocurrency operations.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	fundWalletRootCmd.AddCommand(insertFundWalletCmd)

	fundWalletRootCmd.AddCommand(delFundWalletCmd)
	delFundWalletCmd.Flags().StringP("id", "i", "", "Fund wallet id to delete")
	delFundWalletCmd.MarkFlagRequired("id")

	fundWalletRootCmd.AddCommand(getFundWalletCmd)
}
