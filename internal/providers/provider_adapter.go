package providers

type Providers string

const (
	Mempool 	Providers	= "Mempool"
	BlockCypher Providers 	= "BlockCypher"
	BlockStream Providers	= "BlockStream"
	PublicNode 	Providers	= "PublicNode"
)

type GetLatestBlockResponse struct {
	BlockHeight int
}

type GetBlockResponse struct {
	Hash 				string
	Height 				int
	Timestamp			int
	PreviousBlockHash 	string
}

type GetTransactionResponse struct {
	Hash				string
	Inputs 				[]TransactionInputs
	Outputs 			[]TransactionOutputs
	Confirmed			bool
	ConfirmedBlockHash	string
}

type TransactionInputs struct {
	Hash			string
	OutputNumber	int
	ScriptPubkey	string
	Address			string
	Value			int
}

type TransactionOutputs struct {
	ScriptPubkey	string
	Address			string
	Value			int
}

type GetRawMempoolResponse struct {}

// Contract interface all provider must implement
type ProviderAdapter interface {
	GetName() Providers
	GetBlockByHash(hash string) (*GetBlockResponse, error)
	// GetLatestBlock() (GetLatestBlockResponse, error)
	GetTransactionByHash(hash string) (*GetTransactionResponse, error)
	// GetRawMempool() (GetRawMempoolResponse, error)
}