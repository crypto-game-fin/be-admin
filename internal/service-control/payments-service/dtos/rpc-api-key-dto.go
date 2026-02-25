package dtos

type ERpcProviderName string

const (
	Infura ERpcProviderName = "infura"
)

type ESupportEvmNetwork string

const (
	ETH ESupportEvmNetwork = "eth"
	BNB ESupportEvmNetwork = "bnb"
	POL ESupportEvmNetwork = "pol"
)

type EProtocol string

const (
	HTTPS EProtocol = "https"
	WSS   EProtocol = "wss"
)

type RpcApiKey struct {
	ID               string             `json:"id"`
	ProviderName     ERpcProviderName   `json:"provider_name"`
	NetworkDedicated ESupportEvmNetwork `json:"network_dedicated"`
	Protocol         EProtocol          `json:"protocol"`
	APIKey           string             `json:"api_key"`
	CreatedAt        string             `json:"createdAt"`
	UpdatedAt        string             `json:"updatedAt"`
	IsMainnet        bool               `json:"is_mainnet"`
}
