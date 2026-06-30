package blockchain

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"

	"github.com/cobri/cobri/internal/models"
)

type SolanaRPCClient struct {
	rpcURL string
	client *http.Client
}

func NewSolanaClient(rpcURL string) *SolanaRPCClient {
	return &SolanaRPCClient{
		rpcURL: rpcURL,
		client: &http.Client{},
	}
}

type solanaRPCRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      int           `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

type solanaRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type solanaSignature struct {
	Signature string `json:"signature"`
	Slot      uint64 `json:"slot"`
	Err       interface{} `json:"err"`
	Memo      string      `json:"memo"`
	BlockTime *int64      `json:"blockTime"`
}

type solanaTransaction struct {
	Meta struct {
		Err    interface{} `json:"err"`
		PreBalances  []int64 `json:"preBalances"`
		PostBalances []int64 `json:"postBalances"`
		PreTokenBalances []solanaTokenBalance `json:"preTokenBalances"`
		PostTokenBalances []solanaTokenBalance `json:"postTokenBalances"`
	} `json:"meta"`
	Transaction struct {
		Message struct {
			AccountKeys []struct {
				Pubkey string `json:"pubkey"`
			} `json:"accountKeys"`
			Instructions []struct {
				ProgramIDIndex uint   `json:"programIdIndex"`
				Accounts      []uint `json:"accounts"`
				Data          string `json:"data"`
			} `json:"instructions"`
		} `json:"message"`
	} `json:"transaction"`
}

type solanaTokenBalance struct {
	AccountIndex uint   `json:"accountIndex"`
	Mint         string `json:"mint"`
	UITokenAmount struct {
		Amount         string `json:"amount"`
		Decimals       int    `json:"decimals"`
		UIAmount       float64 `json:"uiAmount"`
	} `json:"uiTokenAmount"`
}

const usdcMintSolana = "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"
const usdtMintSolana = "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB"

func (c *SolanaRPCClient) GetSignaturesForAddress(ctx context.Context, address string, limit int) ([]solanaSignature, error) {
	req := solanaRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "getSignaturesForAddress",
		Params: []interface{}{
			address,
			map[string]interface{}{
				"limit": limit,
			},
		},
	}

	body, err := c.call(ctx, req)
	if err != nil {
		return nil, err
	}

	var resp solanaRPCResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("rpc error: %s", resp.Error.Message)
	}

	var sigs []solanaSignature
	if err := json.Unmarshal(resp.Result, &sigs); err != nil {
		return nil, err
	}

	return sigs, nil
}

func (c *SolanaRPCClient) GetTransaction(ctx context.Context, signature string) (*solanaTransaction, error) {
	req := solanaRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "getTransaction",
		Params: []interface{}{
			signature,
			map[string]string{
				"encoding": "jsonParsed",
				"commitment": "confirmed",
			},
		},
	}

	body, err := c.call(ctx, req)
	if err != nil {
		return nil, err
	}

	var resp solanaRPCResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("rpc error: %s", resp.Error.Message)
	}

	// result is null for old transactions
	if string(resp.Result) == "null" || string(resp.Result) == "" {
		return nil, nil
	}

	var tx solanaTransaction
	if err := json.Unmarshal(resp.Result, &tx); err != nil {
		return nil, err
	}

	return &tx, nil
}

func (c *SolanaRPCClient) GetTokenAccountsByOwner(ctx context.Context, owner, mint string) ([]string, error) {
	req := solanaRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "getTokenAccountsByOwner",
		Params: []interface{}{
			owner,
			map[string]string{"mint": mint},
			map[string]string{"encoding": "jsonParsed"},
		},
	}

	body, err := c.call(ctx, req)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Result struct {
			Value []struct {
				Pubkey string `json:"pubkey"`
			} `json:"value"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	var addresses []string
	for _, v := range resp.Result.Value {
		addresses = append(addresses, v.Pubkey)
	}
	return addresses, nil
}

func (c *SolanaRPCClient) call(ctx context.Context, req solanaRPCRequest) ([]byte, error) {
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.rpcURL, strings.NewReader(string(reqBody)))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

func (l *Listener) VerifySolanaPayment(ctx context.Context, wallet models.Wallet, payment models.PaymentIntent) (bool, string, string, error) {
	client := NewSolanaClient("https://api.mainnet-beta.solana.com")

	mint := usdcMintSolana
	if payment.Currency == "USDT" {
		mint = usdtMintSolana
	}

	tokenAccounts, err := client.GetTokenAccountsByOwner(ctx, wallet.Address, mint)
	if err != nil {
		return false, "", "", fmt.Errorf("failed to get token accounts: %w", err)
	}

	if len(tokenAccounts) == 0 {
		return false, "", "", nil
	}

	sigs, err := client.GetSignaturesForAddress(ctx, tokenAccounts[0], 10)
	if err != nil {
		return false, "", "", fmt.Errorf("failed to get signatures: %w", err)
	}

	expectedAmount := uint64(payment.Amount * 1000000)

	for _, sig := range sigs {
		if sig.Err != nil {
			continue
		}

		tx, err := client.GetTransaction(ctx, sig.Signature)
		if err != nil || tx == nil {
			continue
		}

		if tx.Meta.Err != nil {
			continue
		}

		for _, postBalance := range tx.Meta.PostTokenBalances {
			if postBalance.Mint != mint {
				continue
			}

			receivedAmount, _ := new(big.Int).SetString(postBalance.UITokenAmount.Amount, 10)
			if receivedAmount == nil {
				continue
			}

			if receivedAmount.Cmp(new(big.Int).SetUint64(expectedAmount)) >= 0 {
				sender := ""
				if len(tx.Transaction.Message.AccountKeys) > 0 {
					sender = tx.Transaction.Message.AccountKeys[0].Pubkey
				}
				log.Printf("[solana] payment verified! tx=%s sender=%s amount=%s",
					sig.Signature, sender, postBalance.UITokenAmount.Amount)
				return true, sig.Signature, sender, nil
			}
		}
	}

	return false, "", "", nil
}
