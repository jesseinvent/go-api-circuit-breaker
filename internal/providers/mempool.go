package providers

import (
	"encoding/json"
	"fmt"

	httprequest "github.com/jesseinvent/rpc-circuit-breaker/internal/pkg/http_request"
	"github.com/jesseinvent/rpc-circuit-breaker/internal/utils"
)

type MempoolProvider struct {
	baseUrl string
	httpRequest httprequest.HttpRequestService
}

type MempoolBlockResponse struct {
	ID                string  	`json:"id"`
	Height            int     	`json:"height"`
	Version           int     	`json:"version"`
	Timestamp         int		`json:"timestamp"`
	TxCount           int     	`json:"tx_count"`
	Size              int     	`json:"size"`
	Weight            int     	`json:"weight"`
	MerkleRoot        string  	`json:"merkle_root"`
	PreviousBlockHash string  	`json:"previousblockhash"`
	MedianTime        int64   	`json:"mediantime"`
	Nonce             uint32  	`json:"nonce"`
	Bits              int     	`json:"bits"`
	Difficulty        float64 	`json:"difficulty"`
}

type MempoolTransactionResponse struct {
	TxID     						string `json:"txid"`
	Version  						int    `json:"version"`
	LockTime 						int    `json:"locktime"`
	Vin []struct {
		TxID 						string `json:"txid"`
		Vout 						int    `json:"vout"`
		Prevout struct {
			ScriptPubKey        	string `json:"scriptpubkey"`
			ScriptPubKeyASM     	string `json:"scriptpubkey_asm"`
			ScriptPubKeyType    	string `json:"scriptpubkey_type"`
			ScriptPubKeyAddress 	string `json:"scriptpubkey_address"`
			Value               	int64  `json:"value"`
		} `json:"prevout"`
		ScriptSig    				string `json:"scriptsig"`
		ScriptSigASM 				string `json:"scriptsig_asm"`
		IsCoinbase   				bool   `json:"is_coinbase"`
		Sequence     				uint32 `json:"sequence"`
	} `json:"vin"`
	Vout []struct {
		ScriptPubKey        		string `json:"scriptpubkey"`
		ScriptPubKeyASM     		string `json:"scriptpubkey_asm"`
		ScriptPubKeyType    		string `json:"scriptpubkey_type"`
		ScriptPubKeyAddress 		string `json:"scriptpubkey_address"`
		Value               		int64  `json:"value"`
	} `json:"vout"`
	Size   							int   `json:"size"`
	Weight 							int   `json:"weight"`
	SigOps 							int   `json:"sigops"`
	Fee    							int64 `json:"fee"`
	Status struct {
		Confirmed   				bool   `json:"confirmed"`
		BlockHeight 				int    `json:"block_height"`
		BlockHash   				string `json:"block_hash"`
		BlockTime   				int64  `json:"block_time"`
	} `json:"status"`
}

func NewMempoolProvider(baseUrl string, httpRequest httprequest.HttpRequestService) ProviderAdapter {
	return &MempoolProvider{
		baseUrl: baseUrl,
		httpRequest: httpRequest,
	}
}

func (mp *MempoolProvider) GetName() Providers {
	return Mempool
}

func (mp *MempoolProvider) GetBlockByHash(hash string) (*GetBlockResponse, error) {
	response, errResponse, err := mp.httpRequest.MakeRequest(&httprequest.Request{
		Url: fmt.Sprintf("%s/api/block/%s", mp.baseUrl, hash),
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

	var mempoolBlockResponse MempoolBlockResponse

	err = json.Unmarshal([]byte(response.Data), &mempoolBlockResponse)

	if err != nil {
		return nil, fmt.Errorf("error Unmarshalling mempool block response - %s", err)
	}

	return &GetBlockResponse{
		Hash: mempoolBlockResponse.ID,
		Height: mempoolBlockResponse.Height,
		Timestamp: mempoolBlockResponse.Timestamp,
		PreviousBlockHash: mempoolBlockResponse.PreviousBlockHash,
	}, nil
}

func (mp *MempoolProvider) GetTransactionByHash(hash string) (*GetTransactionResponse, error) {
	response, errResponse, err := mp.httpRequest.MakeRequest(&httprequest.Request{
		Url: fmt.Sprintf("%s/api/tx/%s", mp.baseUrl, hash),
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

	var mempoolTransactionResponse MempoolTransactionResponse

	err = json.Unmarshal([]byte(response.Data), &mempoolTransactionResponse)

	if err != nil {
		return nil, fmt.Errorf("error Unmarshalling mempool transaction response - %s", err)
	}

	inputs := make([]TransactionInputs, 0, len(mempoolTransactionResponse.Vin))
	outputs := make([]TransactionOutputs, 0, len(mempoolTransactionResponse.Vout))

	for _, vin := range mempoolTransactionResponse.Vin {
		inputs = append(inputs, TransactionInputs{
			Hash: vin.TxID,
			OutputNumber: vin.Vout,
			ScriptPubkey: vin.Prevout.ScriptPubKey,
			Address: vin.Prevout.ScriptPubKeyAddress,
			Value: int(vin.Prevout.Value),
		})
	}

	for _, vout := range mempoolTransactionResponse.Vout {
		outputs = append(outputs, TransactionOutputs{
			ScriptPubkey: vout.ScriptPubKey,
			Address: vout.ScriptPubKeyAddress,
			Value: int(vout.Value),
		})
	}

	return &GetTransactionResponse{
		Hash: mempoolTransactionResponse.TxID,
		Inputs: inputs,
		Outputs: outputs,
		Confirmed: mempoolTransactionResponse.Status.Confirmed,
		ConfirmedBlockHash: mempoolTransactionResponse.Status.BlockHash,
	}, nil
}

// func (p *MempoolProvider) getRawMempool() (GetRawMempoolResponse, error) {}


