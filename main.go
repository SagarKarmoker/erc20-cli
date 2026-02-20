package main

import (
	"flag"
	"fmt"
	"math/big"
	"os"
	"strings"

	"github.com/SagarKarmoker/erc20-cli/internal/erc20"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "balance":
		handleBalance()
	case "info":
		handleInfo()
	case "name":
		handleName()
	case "symbol":
		handleSymbol()
	case "decimals":
		handleDecimals()
	case "total-supply":
		handleTotalSupply()
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Printf("Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("ERC20 CLI - Interact with ERC20 tokens on multiple chains")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  erc20-cli <command> [flags]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  balance <address>     Get token balance for an address")
	fmt.Println("  info                  Get all token information (name, symbol, decimals, total supply)")
	fmt.Println("  name                  Get token name")
	fmt.Println("  symbol                Get token symbol")
	fmt.Println("  decimals              Get token decimals")
	fmt.Println("  total-supply          Get total token supply")
	fmt.Println("  help                  Show this help message")
	fmt.Println()
	fmt.Println("Flags:")
	fmt.Println("  -chain-id <id>        Chain ID (required)")
	fmt.Println("                        1 = Ethereum, 137 = Polygon, 56 = BSC,")
	fmt.Println("                        42161 = Arbitrum, 10 = Optimism, 8453 = Base")
	fmt.Println("  -token <address>      Token contract address (required)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  erc20-cli balance 0x1234... -chain-id 1 -token 0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")
	fmt.Println("  erc20-cli info -chain-id 137 -token 0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174")
}

func getTokenFromFlags(flags *flag.FlagSet, args []string) (*erc20.Token, error) {
	chainID := flags.Int("chain-id", 0, "Chain ID")
	tokenAddr := flags.String("token", "", "Token contract address")
	
	flags.Parse(args)

	if *chainID == 0 {
		return nil, fmt.Errorf("chain-id is required")
	}

	if *tokenAddr == "" {
		return nil, fmt.Errorf("token address is required")
	}

	// Normalize token address
	tokenAddrNormalized := strings.ToLower(strings.TrimPrefix(*tokenAddr, "0x"))
	if !strings.HasPrefix(*tokenAddr, "0x") {
		tokenAddrNormalized = "0x" + tokenAddrNormalized
	} else {
		tokenAddrNormalized = "0x" + tokenAddrNormalized
	}

	return &erc20.Token{
		Address: tokenAddrNormalized,
		ChainID: *chainID,
	}, nil
}

func handleBalance() {
	balanceFlags := flag.NewFlagSet("balance", flag.ExitOnError)
	chainID := balanceFlags.Int("chain-id", 0, "Chain ID")
	tokenAddr := balanceFlags.String("token", "", "Token contract address")
	
	balanceFlags.Parse(os.Args[2:])
	
	if balanceFlags.NArg() < 1 {
		fmt.Println("Error: address argument required")
		fmt.Println("Usage: erc20-cli balance <address> -chain-id <id> -token <address>")
		os.Exit(1)
	}

	address := balanceFlags.Arg(0)

	if *chainID == 0 {
		fmt.Println("Error: chain-id is required")
		os.Exit(1)
	}

	if *tokenAddr == "" {
		fmt.Println("Error: token address is required")
		os.Exit(1)
	}

	// Normalize token address
	tokenAddrNormalized := strings.ToLower(strings.TrimPrefix(*tokenAddr, "0x"))
	if !strings.HasPrefix(*tokenAddr, "0x") {
		tokenAddrNormalized = "0x" + tokenAddrNormalized
	} else {
		tokenAddrNormalized = "0x" + tokenAddrNormalized
	}

	token := &erc20.Token{
		Address: tokenAddrNormalized,
		ChainID: *chainID,
	}

	balance, err := token.BalanceOf(address)
	if err != nil {
		fmt.Printf("Error getting balance: %v\n", err)
		os.Exit(1)
	}

	decimals, err := token.Decimals()
	if err != nil {
		fmt.Printf("Balance: %s (decimals unknown)\n", balance.String())
		return
	}

	// Format balance with decimals
	divisor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	quotient := new(big.Int).Div(balance, divisor)
	remainder := new(big.Int).Mod(balance, divisor)

	if remainder.Cmp(big.NewInt(0)) == 0 {
		fmt.Printf("Balance: %s\n", quotient.String())
	} else {
		// Format remainder with proper decimal places
		remainderStr := remainder.String()
		// Pad with zeros if needed
		for len(remainderStr) < int(decimals) {
			remainderStr = "0" + remainderStr
		}
		// Remove trailing zeros
		remainderStr = strings.TrimRight(remainderStr, "0")
		if remainderStr == "" {
			fmt.Printf("Balance: %s\n", quotient.String())
		} else {
			fmt.Printf("Balance: %s.%s\n", quotient.String(), remainderStr)
		}
	}
	fmt.Printf("Raw balance: %s\n", balance.String())
}

func handleInfo() {
	infoFlags := flag.NewFlagSet("info", flag.ExitOnError)
	token, err := getTokenFromFlags(infoFlags, os.Args[2:])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Token Information:")
	fmt.Println("==================")

	name, err := token.Name()
	if err != nil {
		fmt.Printf("Name: Error - %v\n", err)
	} else {
		fmt.Printf("Name: %s\n", name)
	}

	symbol, err := token.Symbol()
	if err != nil {
		fmt.Printf("Symbol: Error - %v\n", err)
	} else {
		fmt.Printf("Symbol: %s\n", symbol)
	}

	decimals, err := token.Decimals()
	if err != nil {
		fmt.Printf("Decimals: Error - %v\n", err)
	} else {
		fmt.Printf("Decimals: %d\n", decimals)
	}

	totalSupply, err := token.TotalSupply()
	if err != nil {
		fmt.Printf("Total Supply: Error - %v\n", err)
	} else {
		// Format total supply with decimals
		divisor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
		quotient := new(big.Int).Div(totalSupply, divisor)
		remainder := new(big.Int).Mod(totalSupply, divisor)

		if remainder.Cmp(big.NewInt(0)) == 0 {
			fmt.Printf("Total Supply: %s %s\n", quotient.String(), symbol)
		} else {
			remainderStr := remainder.String()
			for len(remainderStr) < int(decimals) {
				remainderStr = "0" + remainderStr
			}
			remainderStr = strings.TrimRight(remainderStr, "0")
			if remainderStr == "" {
				fmt.Printf("Total Supply: %s %s\n", quotient.String(), symbol)
			} else {
				fmt.Printf("Total Supply: %s.%s %s\n", quotient.String(), remainderStr, symbol)
			}
		}
		fmt.Printf("Raw Total Supply: %s\n", totalSupply.String())
	}
}

func handleName() {
	nameFlags := flag.NewFlagSet("name", flag.ExitOnError)
	token, err := getTokenFromFlags(nameFlags, os.Args[2:])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	name, err := token.Name()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(name)
}

func handleSymbol() {
	symbolFlags := flag.NewFlagSet("symbol", flag.ExitOnError)
	token, err := getTokenFromFlags(symbolFlags, os.Args[2:])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	symbol, err := token.Symbol()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(symbol)
}

func handleDecimals() {
	decimalsFlags := flag.NewFlagSet("decimals", flag.ExitOnError)
	token, err := getTokenFromFlags(decimalsFlags, os.Args[2:])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	decimals, err := token.Decimals()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(decimals)
}

func handleTotalSupply() {
	supplyFlags := flag.NewFlagSet("total-supply", flag.ExitOnError)
	token, err := getTokenFromFlags(supplyFlags, os.Args[2:])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	totalSupply, err := token.TotalSupply()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(totalSupply.String())
}
