package payments_cmd

import (
	payments_exc "crypto-gambling-admin/cmd/payments/execute"
	"crypto-gambling-admin/internal/gorm/models"
	"fmt"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

var hasBalCmd = &cobra.Command{
	Use:   "has-bal",
	Short: "Check payment balances",
	Long: `Retrieve and display payments that have non-zero balances.
This command can check balances either from the blockchain directly or from the local database.

Flags:
  --is-mainnet, -m    Check balances on mainnet (default: testnet)
  --is-blockchain, -b  Query blockchain directly instead of database`,
	Run: func(cmd *cobra.Command, args []string) {
		isMainnet, _ := cmd.Flags().GetBool("is-mainnet")
		isBlockchain, _ := cmd.Flags().GetBool("is-blockchain")

		var paymentsHasBal map[uuid.UUID][]*models.CryptoPocket
		var err error

		if isBlockchain {
			paymentsHasBal, err = payments_exc.GetPaymentsHasBalBlockchain(isMainnet)
		} else {
			paymentsHasBal, err = payments_exc.GetPaymentsHasBalDB(isMainnet)
		}

		if err != nil {
			fmt.Println(err)
			return
		}

		for paymentId, pockets := range paymentsHasBal {
			fmt.Println("paymentId has bal: ", paymentId)
			for _, pocket := range pockets {
				fmt.Println(pocket.TokenName, pocket.Network, pocket.AddressWallet, pocket.Balance)
			}
		}
	},
}

var syncPaymentsCmd = &cobra.Command{
	Use:   "sync-payments",
	Short: "Synchronize payments with server",
	Long: `Fetch all payment records from the server and store them in the local database.
This command ensures that all user wallet information is available locally for gathering operations.
It should be run before performing any gathering operations to ensure up-to-date data.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("sync payments from server to db")
		payments_exc.SyncPaymentsFromServer()
	},
}

var gatheringCmd = &cobra.Command{
	Use:   "gathering",
	Short: "Execute payment gathering",
	Long: `Collect funds from user crypto pockets based on specified parameters.

Flags:
  --is-mainnet, -m      Execute on mainnet (default: testnet)
  --is-blockchain, -b    Verify balances from blockchain (default: database)

The command will:
1. Identify pockets with available balance
2. Process fund transfers to owner wallet
3. Record gathering transactions locally`,
	Run: func(cmd *cobra.Command, args []string) {
		isMainnet, _ := cmd.Flags().GetBool("is-mainnet")
		isBlockchain, _ := cmd.Flags().GetBool("is-blockchain")

		var paymentsHasBal map[uuid.UUID][]*models.CryptoPocket
		var err error

		if isBlockchain {
			paymentsHasBal, err = payments_exc.GetPaymentsHasBalBlockchain(isMainnet)
			fmt.Println("Gather payments has bal by carefully checking blockchain")
		} else {
			fmt.Println("Gather payments has bal from db")
			paymentsHasBal, err = payments_exc.GetPaymentsHasBalDB(isMainnet)
		}
		if err != nil {
			fmt.Printf("get payments bal cause Error: %v\n", err)
			return
		}

		gathersByPaymentId := payments_exc.GatherPaymentsHasBal(paymentsHasBal)
		for paymentId, gathers := range gathersByPaymentId {
			fmt.Println("gather from paymentId: ", paymentId, " gathers success: ", len(gathers))
		}
	},
}

var postToServerCmd = &cobra.Command{
	Use:   "submit-gathers-to-server",
	Short: "Submit gathered transactions",
	Long: `Upload completed gathering transactions to the server.

This command will:
1. Only submit transactions that are confirmed on the blockchain
2. Update the server with successful gatherings
3. Maintain consistency between local and server records

Important: Always run sync-gathers-from-server after this command to verify successful submission.

Flags:
  --is-mainnet, -m    Submit mainnet transactions (default: testnet)`,
	Run: func(cmd *cobra.Command, args []string) {
		isMainnet, _ := cmd.Flags().GetBool("is-mainnet")
		fmt.Println("Posting gathers to server")
		totalNewGathersToSubmit, submttedGathers := payments_exc.UploadLocalGathersToServer(isMainnet)
		fmt.Println("totalNewGathersToSubmit: ", totalNewGathersToSubmit)
		fmt.Println("submttedGathers: ", submttedGathers)
	},
}

var syncGathersCmd = &cobra.Command{
	Use:   "sync-gathers-from-server",
	Short: "Synchronize gather records",
	Long: `Synchronize gathering transaction records from server to local database.

This command:
1. Updates local gather status based on server records
2. Ensures consistency between local and server data
3. Acts as a verification step after submit-gathers-to-server

Flags:
  --is-mainnet, -m    Sync mainnet transactions (default: testnet)`,
	Run: func(cmd *cobra.Command, args []string) {
		isMainnet, _ := cmd.Flags().GetBool("is-mainnet")
		unSubbmitedGather, totalGatherSubbmited := payments_exc.SyncServerGathersToLocal(isMainnet)
		fmt.Println("unSubbmitedGather: ", unSubbmitedGather)
		fmt.Println("totalGatherSubbmited: ", totalGatherSubbmited)
	},
}

var gatherRootCmd = &cobra.Command{
	Use:   "gather",
	Short: "Payment gathering operations",
	Long: `Manage the complete payment gathering workflow.

Recommended sequence of operations:
1. sync-payments: Update local payment records
2. gathering: Execute the gathering process
3. submit-gathers-to-server: Upload completed gatherings
4. sync-gathers-from-server: Verify submission success

Each command supports both mainnet and testnet environments.

Global Flags:
  --is-mainnet, -m       Execute on mainnet (default: testnet)
  --is-blockchain, -b    Use blockchain for balance verification (default: database)`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	gatherRootCmd.PersistentFlags().BoolP("is-blockchain", "b", false, "Specify the source of balance is from blockchain or db, default is db")

	gatherRootCmd.AddCommand(hasBalCmd)
	gatherRootCmd.AddCommand(syncPaymentsCmd)
	gatherRootCmd.AddCommand(gatheringCmd)
	gatherRootCmd.AddCommand(postToServerCmd)
	gatherRootCmd.AddCommand(syncGathersCmd)
}
