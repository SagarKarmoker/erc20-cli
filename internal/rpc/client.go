package rpc

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// RPCResponse represents the response from an Ethereum RPC call
type RPCResponse struct {
	Result string   `json:"result"`
	Error  *RPCError `json:"error"`
}

// RPCError represents an error from an Ethereum RPC call
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

var chains = map[int]string{
	1:     "https://ethereum.publicnode.com",        // Ethereum
	137:   "https://polygon.publicnode.com",        // Polygon
	56:    "https://bsc.publicnode.com",             // BSC
	42161: "https://arbitrum.publicnode.com",       // Arbitrum
	10:    "https://optimism.publicnode.com",       // Optimism
	8453:  "https://base.publicnode.com",           // Base
}

func GetRPCUrl(chainId int) (string, error) {
	url, ok := chains[chainId]

	if !ok {
		return "", errors.New("chain not supported")
	}

	return url, nil
}

func Call(chainId int, to string, data string) (string, error) {
	// get rpc url using chainId
	url, err := GetRPCUrl(chainId)

	if err != nil {
		return "", err
	}

	// create payload for RPC call
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "eth_call",
		"params": []interface{}{
			map[string]interface{}{
				"to":   to,
				"data": data, // data must be already hex string like "0x..." when passed in
			},
			"latest",
		},
		"id": chainId,
	}

	// marshal payload to JSON
	reqBody, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	// create http client and request
	client := &http.Client{}
	req, err := http.NewRequest("POST", url, bytes.NewReader(reqBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	// send request and get response
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	// unmarshal response body to RPCResponse
	var response RPCResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		return "", err
	}

	// check for RPC errors
	if response.Error != nil {
		return "", errors.New(response.Error.Message)
	}

	return response.Result, nil
}