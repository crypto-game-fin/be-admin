package payments_cmd

import (
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	rpcapikey "crypto-gambling-admin/internal/service-control/payments-service/rpc-api-key"
	rpckeys "crypto-gambling-admin/rpc-keys"
	"crypto-gambling-admin/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var isLiveCmd = &cobra.Command{
	Use:   "is-live",
	Short: "Check blockchain network status",
	Long: `Verify the connectivity and status of all supported blockchain networks.

This command checks the availability of:
- Payment Services: Mainnet, Testnet, Mainnet AutoDeposit, Testnet AutoDeposit
- Networks: Ethereum (ETH), Binance Smart Chain (BNB), Polygon (POL)
- Protocols: HTTPS, WSS (WebSocket Secure)

The command will report the status of each combination.`,
	Run: func(cmd *cobra.Command, args []string) {
		paymentsService := []rpcapikey.TPaymentService{rpcapikey.PaymentMainnet, rpcapikey.PaymentTestnet, rpcapikey.PaymentMainnetAutoDeposit, rpcapikey.PaymentTestnetAutoDeposit}
		supportEvmNetwork := []dtos.ESupportEvmNetwork{dtos.ETH, dtos.BNB, dtos.POL}
		protocol := []dtos.EProtocol{dtos.HTTPS, dtos.WSS}

		for _, paymentService := range paymentsService {
			for _, network := range supportEvmNetwork {
				for _, protocol := range protocol {
					isLive, err := rpcapikey.IsBlockchainLive(paymentService, network, protocol)
					if err != nil {
						fmt.Printf("Service %v, Network %v, Protocol %v: %v\n", paymentService, network, protocol, err)
					}
					fmt.Printf("Service %v, Network %v, Protocol %v: %v\n", paymentService, network, protocol, *isLive)
				}
			}
		}
	},
}

var getRpcApiKeysCmd = &cobra.Command{
	Use:   "get-rpc-keys",
	Short: "List all RPC API keys",
	Long: `Display all registered RPC API keys in the system.

This command shows:
- Provider information
- Network dedication
- Protocol details
- Key status and usage
- Total number of available keys`,
	Run: func(cmd *cobra.Command, args []string) {
		rpcApiKeys, err := rpcapikey.GetRpcApiKeys()
		if err != nil {
			fmt.Println(err)
			return
		}
		for _, key := range rpcApiKeys {
			utils.PrintStruct(key)
		}
		fmt.Println("Total keys: ", len(rpcApiKeys))
	},
}

var insertRpcApiKeyCmd = &cobra.Command{
	Use:   "insert-rpc-key",
	Short: "Add new RPC API keys",
	Long: `Register new RPC API keys for blockchain interactions.

This command supports adding keys from different providers:
- Infura (default)
- Additional providers can be added in the future

Required Flags:
  --provider-name, -p    Provider name (e.g., "infura")

The keys should be properly configured in the rpc-keys/ directory
before running this command.`,
	Run: func(cmd *cobra.Command, args []string) {
		PROVIDER_NAME := cmd.Flag("provider-name").Value.String()

		var keys []rpckeys.APIKeyDTO
		if PROVIDER_NAME == "infura" {
			keys = rpckeys.GenerateInfuraKeys()
		} else {
			fmt.Println("Provider name is not supported")
			return
		}

		for _, key := range keys {
			newKey, err := rpcapikey.InsertRpcAPIKey(key.Provider_name, key.Network_dedicated, key.Is_mainnet, key.Protocol, key.ApiKey)
			if err != nil {
				fmt.Println(err)
				fmt.Printf("Provider name: %v, Network dedicated: %v, Is mainnet: %v, Protocol: %v, Api key: %v\n", key.Provider_name, key.Network_dedicated, key.Is_mainnet, key.Protocol, key.ApiKey)
				continue
			}
			fmt.Println("Inserted key: ")
			utils.PrintStruct(newKey)
		}
	},
}

var delRpcApiKeyCmd = &cobra.Command{
	Use:   "del-rpc-key",
	Short: "Remove RPC API key",
	Long: `Delete a specific RPC API key from the system by its ID.

Required Flags:
  --id    The unique identifier of the RPC API key to delete

The command will display the details of the deleted key upon successful removal.`,
	Run: func(cmd *cobra.Command, args []string) {
		keyId := cmd.Flag("id").Value.String()
		deletedKey, err := rpcapikey.DeleteRpcApiKeyById(keyId)
		if err != nil {
			fmt.Println(err)
			return
		}
		utils.PrintStruct(deletedKey)
	},
}

var chainRootCmd = &cobra.Command{
	Use:   "chain",
	Short: "Blockchain management",
	Long: `Manage blockchain connectivity and RPC API key operations.

Available Commands:
  is-live          Check network connectivity status
  get-rpc-keys     List all registered RPC API keys
  insert-rpc-key   Add new RPC API keys
  del-rpc-key      Remove specific RPC API key

These commands help maintain and monitor blockchain infrastructure
for the payment system.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	chainRootCmd.AddCommand(isLiveCmd)

	chainRootCmd.AddCommand(getRpcApiKeysCmd)

	chainRootCmd.AddCommand(insertRpcApiKeyCmd)
	insertRpcApiKeyCmd.Flags().StringP("provider-name", "p", "infura", "provide this to setup the keys to insert")
	insertRpcApiKeyCmd.MarkFlagRequired("provider-name")

	chainRootCmd.AddCommand(delRpcApiKeyCmd)
	delRpcApiKeyCmd.Flags().String("id", "", "Id of the rpc api key to delete")
	delRpcApiKeyCmd.MarkFlagRequired("id")
}
