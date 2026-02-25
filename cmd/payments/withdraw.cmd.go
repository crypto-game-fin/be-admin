package payments_cmd

import (
	"crypto-gambling-admin/internal/service-control/payments-service/withdraw"
	"crypto-gambling-admin/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var getUnsettleWithdrawCmd = &cobra.Command{
	Use:   "get-unsettle",
	Short: "List pending withdrawals",
	Long: `Display all pending (unsettled) withdrawal requests for a specific user.

This command shows detailed information about each pending withdrawal, including:
- Token type and amount
- Network details
- Transaction status
- Timestamp information

Required Flags:
  --user-id, -u        User ID to check pending withdrawals
  --is-mainnet, -m     Check on mainnet (default: testnet)`,
	Run: func(cmd *cobra.Command, args []string) {
		userId := cmd.Flag("user-id").Value.String()
		isMainnet, _ := cmd.Flags().GetBool("is-mainnet")

		unSettleWithdraw, err := withdraw.GetUnsettleByUserId(isMainnet, userId)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		if len(unSettleWithdraw) == 0 {
			fmt.Printf("No unsettle withdraw for user id: %s\n", userId)
			return
		}

		for _, withdrawRecord := range unSettleWithdraw {
			utils.PrintStruct(withdrawRecord)
		}
	},
}

var settleWithdrawByUserIdCmd = &cobra.Command{
	Use:   "settle",
	Short: "Process pending withdrawals",
	Long: `Process all pending withdrawal requests for a specific user.

This command will:
1. Fetch all unsettled withdrawals for the user
2. Process each withdrawal request
3. Update the settlement status
4. Report success or failure for each transaction

Required Flags:
  --user-id, -u        User ID to process withdrawals
  --is-mainnet, -m     Execute on mainnet (default: testnet)

Note: Each withdrawal is processed independently. If one fails,
the command will continue with the remaining withdrawals.`,
	Run: func(cmd *cobra.Command, args []string) {
		userId := cmd.Flag("user-id").Value.String()
		isMainnet, _ := cmd.Flags().GetBool("is-mainnet")

		unSettleWithdraw, err := withdraw.GetUnsettleByUserId(isMainnet, userId)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		if len(unSettleWithdraw) == 0 {
			fmt.Printf("No unsettle withdraw to settle for user id: %s\n", userId)
			return
		}

		fmt.Printf("settling for user id: %s\n", userId)
		for _, withdrawRecord := range unSettleWithdraw {
			data, err := withdraw.SettleWithdrawById(isMainnet, withdrawRecord.ID)
			if err != nil {
				fmt.Printf("tokenName: %s, network: %s, txHash: %s, Error: %v\n", withdrawRecord.TokenName, withdrawRecord.Network, withdrawRecord.TxHash, err)
				continue
			}
			utils.PrintStruct(data)
		}
	},
}

var revertWithdrawById = &cobra.Command{
	Use:   "revert",
	Short: "Cancel withdrawal request",
	Long: `Revert a specific withdrawal request by its ID.

This command allows cancellation of a withdrawal request and:
- Returns funds to the user's balance
- Updates the withdrawal status
- Logs the reversion for audit purposes

Required Flags:
  --withdraw-id, -w    ID of the withdrawal to revert
  --is-mainnet, -m     Execute on mainnet (default: testnet)

Use this command with caution as it cannot be undone.`,
	Run: func(cmd *cobra.Command, args []string) {
		withdrawId := cmd.Flag("withdraw-id").Value.String()
		isMainnet, _ := cmd.Flags().GetBool("is-mainnet")

		fmt.Printf("Reverting withdraw by id: %s\n", withdrawId)
		isReverted, err := withdraw.RevertWithdrawById(isMainnet, withdrawId)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		fmt.Printf("isReverted Success: %v\n", *isReverted)
	},
}

var withdrawRootCmd = &cobra.Command{
	Use:   "withdraw",
	Short: "Withdrawal management",
	Long: `Manage user withdrawal requests and processing.

Available Commands:
  get-unsettle    List pending withdrawal requests
  settle          Process pending withdrawals
  revert          Cancel specific withdrawal request

Each command supports both mainnet and testnet environments.
Use --is-mainnet flag to specify the network.

These commands help manage the complete withdrawal lifecycle,
from viewing pending requests to processing or cancelling them.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	withdrawRootCmd.AddCommand(getUnsettleWithdrawCmd)
	getUnsettleWithdrawCmd.Flags().StringP("user-id", "u", "", "Provide user id to get unsettle withdraw")
	getUnsettleWithdrawCmd.MarkFlagRequired("user-id")

	withdrawRootCmd.AddCommand(settleWithdrawByUserIdCmd)
	settleWithdrawByUserIdCmd.Flags().StringP("user-id", "u", "", "Provide user id to settle withdraw")
	settleWithdrawByUserIdCmd.MarkFlagRequired("user-id")

	withdrawRootCmd.AddCommand(revertWithdrawById)
	revertWithdrawById.Flags().StringP("withdraw-id", "w", "", "Provide withdraw id to revert")
	revertWithdrawById.MarkFlagRequired("withdraw-id")

}

// acac1f7c-bf76-4218-8333-ae9480139a40
