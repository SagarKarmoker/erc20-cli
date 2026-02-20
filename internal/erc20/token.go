package erc20

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"golang.org/x/crypto/sha3"

	"github.com/SagarKarmoker/erc20-cli/internal/rpc"
)

// Token represents an ERC20 token contract
type Token struct {
	Address string
	ChainID int
}

// encodeFunctionSignature encodes a function signature to its 4-byte selector
func encodeFunctionSignature(signature string) string {
	hash := sha3.NewLegacyKeccak256()
	hash.Write([]byte(signature))
	hashBytes := hash.Sum(nil)
	return hex.EncodeToString(hashBytes[:4])
}

// encodeAddress encodes an Ethereum address to hex format (with padding)
func encodeAddress(address string) (string, error) {
	// Remove 0x prefix if present
	addr := strings.TrimPrefix(strings.ToLower(address), "0x")
	
	// Validate address length (should be 40 hex characters)
	if len(addr) != 40 {
		return "", errors.New("invalid address length")
	}
	
	// Pad to 64 characters (32 bytes)
	return fmt.Sprintf("%064s", addr), nil
}

// encodeUint256 encodes a uint256 value to hex format
func encodeUint256(value *big.Int) string {
	return fmt.Sprintf("%064x", value)
}

// decodeUint256 decodes a hex string to big.Int
func decodeUint256(hexStr string) (*big.Int, error) {
	// Remove 0x prefix if present
	hexStr = strings.TrimPrefix(hexStr, "0x")
	
	// Handle empty or zero result
	if hexStr == "" || strings.Trim(hexStr, "0") == "" {
		return big.NewInt(0), nil
	}
	
	value := new(big.Int)
	value, ok := value.SetString(hexStr, 16)
	if !ok {
		return nil, errors.New("failed to decode hex string")
	}
	
	return value, nil
}

// decodeString decodes a hex string to a readable string
func decodeString(hexStr string) (string, error) {
	// Remove 0x prefix if present
	hexStr = strings.TrimPrefix(hexStr, "0x")
	
	// The first 64 characters represent the offset/length
	// The actual string data starts after that
	if len(hexStr) < 128 {
		return "", errors.New("invalid string encoding")
	}
	
	// Get the length of the string (first 64 chars after offset)
	lengthHex := hexStr[64:128]
	length, ok := new(big.Int).SetString(lengthHex, 16)
	if !ok {
		return "", errors.New("failed to decode string length")
	}
	
	// Get the string data (starts at offset 128)
	if len(hexStr) < 128+int(length.Int64())*2 {
		return "", errors.New("invalid string data length")
	}
	
	stringHex := hexStr[128 : 128+int(length.Int64())*2]
	bytes, err := hex.DecodeString(stringHex)
	if err != nil {
		return "", err
	}
	
	return string(bytes), nil
}

// BalanceOf returns the token balance of an address
func (t *Token) BalanceOf(address string) (*big.Int, error) {
	// Encode function signature: balanceOf(address)
	signature := encodeFunctionSignature("balanceOf(address)")
	
	// Encode address parameter
	encodedAddr, err := encodeAddress(address)
	if err != nil {
		return nil, err
	}
	
	// Combine function selector and parameters
	data := "0x" + signature + encodedAddr
	
	// Call RPC
	result, err := rpc.Call(t.ChainID, t.Address, data)
	if err != nil {
		return nil, err
	}
	
	// Decode result
	return decodeUint256(result)
}

// Name returns the name of the token
func (t *Token) Name() (string, error) {
	// Encode function signature: name()
	signature := encodeFunctionSignature("name()")
	
	// Call RPC
	result, err := rpc.Call(t.ChainID, t.Address, "0x"+signature)
	if err != nil {
		return "", err
	}
	
	// Decode result
	return decodeString(result)
}

// Symbol returns the symbol of the token
func (t *Token) Symbol() (string, error) {
	// Encode function signature: symbol()
	signature := encodeFunctionSignature("symbol()")
	
	// Call RPC
	result, err := rpc.Call(t.ChainID, t.Address, "0x"+signature)
	if err != nil {
		return "", err
	}
	
	// Decode result
	return decodeString(result)
}

// Decimals returns the number of decimals for the token
func (t *Token) Decimals() (uint8, error) {
	// Encode function signature: decimals()
	signature := encodeFunctionSignature("decimals()")
	
	// Call RPC
	result, err := rpc.Call(t.ChainID, t.Address, "0x"+signature)
	if err != nil {
		return 0, err
	}
	
	// Decode result
	value, err := decodeUint256(result)
	if err != nil {
		return 0, err
	}
	
	return uint8(value.Uint64()), nil
}

// TotalSupply returns the total supply of the token
func (t *Token) TotalSupply() (*big.Int, error) {
	// Encode function signature: totalSupply()
	signature := encodeFunctionSignature("totalSupply()")
	
	// Call RPC
	result, err := rpc.Call(t.ChainID, t.Address, "0x"+signature)
	if err != nil {
		return nil, err
	}
	
	// Decode result
	return decodeUint256(result)
}
