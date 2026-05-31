package providers

import (
	"encoding/json"
	"fmt"
	"time"

	httprequest "github.com/jesseinvent/rpc-circuit-breaker/internal/pkg/http_request"
	"github.com/jesseinvent/rpc-circuit-breaker/internal/utils"
)

type BlockCypherProvider struct {
	baseUrl string
	httpRequest httprequest.HttpRequestService
}

type BlockCypherResponse struct {
	Hash         string  	`json:"hash"`
	Height       int     	`json:"height"`
	Chain        string  	`json:"chain"`
	Total        int64   	`json:"total"` // Satoshi values should be int64 to prevent overflow
	Fees         int64   	`json:"fees"`
	Size         int     	`json:"size"`
	VSize        int     	`json:"vsize"`
	Ver          int     	`json:"ver"`
	Time         string	 	`json:"time"`
	ReceivedTime string  	`json:"received_time"`
	CoinbaseAddr string  	`json:"coinbase_addr"`
	RelayedBy    string  	`json:"relayed_by"`
	Bits         int     	`json:"bits"`
	Nonce        int64   	`json:"nonce"`
	NTx          int     	`json:"n_tx"`
	PrevBlock    string  	`json:"prev_block"`
	MrklRoot     string  	`json:"mrkl_root"`
	Txids        []string	`json:"txids"`
	Depth        int     	`json:"depth"`
	PrevBlockURL string  	`json:"prev_block_url"`
	TxURL        string  	`json:"tx_url"`
	NextTxidsURL string  	`json:"next_txids"` // Mapped from your 'next_txids' key
}

type BlockCypherTransaction struct {
	BlockHash     string   `json:"block_hash"`
	BlockHeight   int      `json:"block_height"`
	BlockIndex    int      `json:"block_index"`
	Hash          string   `json:"hash"`
	Addresses     []string `json:"addresses"`
	Total         int64    `json:"total"`
	Fees          int64    `json:"fees"`
	Size          int      `json:"size"`
	VSize         int      `json:"vsize"`
	Preference    string   `json:"preference"`
	Confirmed     string   `json:"confirmed"`
	Received      string   `json:"received"`
	Ver           int      `json:"ver"`
	DoubleSpend   bool     `json:"double_spend"`
	VinSz         int      `json:"vin_sz"`
	VoutSz        int      `json:"vout_sz"`
	Confirmations int      `json:"confirmations"`
	Confidence    float64  `json:"confidence"`

	Inputs []struct {
		PrevHash     string   `json:"prev_hash"`
		OutputIndex  int      `json:"output_index"`
		Script       string   `json:"script"`
		OutputValue  int64    `json:"output_value"`
		Sequence     uint32   `json:"sequence"`
		Addresses    []string `json:"addresses"`
		ScriptType   string   `json:"script_type"`
		Age          int      `json:"age"`
	} `json:"inputs"`

	Outputs []struct {
		Value       int64    `json:"value"`
		Script      string   `json:"script"`
		SpentBy     string   `json:"spent_by,omitempty"`
		Addresses   []string `json:"addresses"`
		ScriptType  string   `json:"script_type"`
	} `json:"outputs"`
}

func NewBlockCypherProvider(baseUrl string, httpRequest httprequest.HttpRequestService) ProviderAdapter {
	return &BlockCypherProvider{
		baseUrl: baseUrl,
		httpRequest: httpRequest,
	}
}

func (mp *BlockCypherProvider) GetName() Providers {
	return BlockCypher
}

func (bc *BlockCypherProvider) GetBlockByHash(hash string) (*GetBlockResponse, error) {
	response, errResponse, err := bc.httpRequest.MakeRequest(&httprequest.Request{
		Url: fmt.Sprintf("%s/blocks/%s", bc.baseUrl, hash),
		Method: httprequest.GET,
		Data: nil,
		Header: nil,
	})

	if err != nil {
		return nil, err
	}

	if errResponse != nil {
		return nil, utils.CheckProviderHttpErrorResponse(errResponse)
	}

	var blockCypherResponse BlockCypherResponse

	err = json.Unmarshal([]byte(response.Data), &blockCypherResponse)

	if err != nil {
		return nil, fmt.Errorf("error Unmarshalling blockCypher block response - %s", err)
	}

	timestamp, _ := time.Parse(time.RFC3339, blockCypherResponse.Time)

	return &GetBlockResponse{
		Hash: blockCypherResponse.Hash,
		Height: blockCypherResponse.Height,
		Timestamp: int(timestamp.Unix()),
		PreviousBlockHash: blockCypherResponse.PrevBlock,
	}, nil
}

func (bc *BlockCypherProvider) GetTransactionByHash(hash string) (*GetTransactionResponse, error) {
	response,errResponse ,err := bc.httpRequest.MakeRequest(&httprequest.Request{
		Url: fmt.Sprintf("%s/txs/%s", bc.baseUrl, hash),
		Method: httprequest.GET,
		Data: nil,
		Header: nil,
	})

	if err != nil {
		return nil, err
	}

	if errResponse != nil {
		return nil, utils.CheckProviderHttpErrorResponse(errResponse)
	}

	var blockCypherTransactionResponse BlockCypherTransaction

	err = json.Unmarshal([]byte(response.Data), &blockCypherTransactionResponse)

	if err != nil {
		return nil, fmt.Errorf("error Unmarshalling blockCypher transaction response - %s", err)
	}

	inputs := make([]TransactionInputs, 0, len(blockCypherTransactionResponse.Inputs))
	outputs := make([]TransactionOutputs, 0, len(blockCypherTransactionResponse.Outputs))


	for _, input := range blockCypherTransactionResponse.Inputs {
		inputs = append(inputs, TransactionInputs{
			Hash: input.PrevHash,
			OutputNumber: input.OutputIndex,
			ScriptPubkey: input.Script,
			Address: input.Addresses[0],
			Value: int(input.OutputValue),
		})
	}

	for _, output := range blockCypherTransactionResponse.Outputs {
		outputs = append(outputs, TransactionOutputs{
			ScriptPubkey: output.Script,
			Address: output.Script,
			Value: int(output.Value),
		})
	}

	return &GetTransactionResponse{
		Hash: blockCypherTransactionResponse.Hash,
		Inputs: inputs,
		Outputs: outputs,
		Confirmed: blockCypherTransactionResponse.Confirmed != "" && blockCypherTransactionResponse.Confirmations >= 1,
		ConfirmedBlockHash: blockCypherTransactionResponse.BlockHash,
	}, nil
}