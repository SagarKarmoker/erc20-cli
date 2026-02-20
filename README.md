# ERC20 CLI

A command-line tool for interacting with ERC20 tokens on multiple blockchain networks.

## Features

- Query ERC20 token information (name, symbol, decimals, total supply)
- Check token balances for any address
- Support for multiple chains: Ethereum, Polygon, BSC, Arbitrum, Optimism, and Base
- Simple and intuitive CLI interface

## Installation

```bash
go build -o erc20-cli .
```

## Usage

### Commands

- `balance <address>` - Get token balance for an address
- `info` - Get all token information (name, symbol, decimals, total supply)
- `name` - Get token name
- `symbol` - Get token symbol
- `decimals` - Get token decimals
- `total-supply` - Get total token supply
- `help` - Show help message

### Flags

- `-chain-id <id>` - Chain ID (required)
  - `1` = Ethereum
  - `137` = Polygon
  - `56` = BSC (Binance Smart Chain)
  - `42161` = Arbitrum
  - `10` = Optimism
  - `8453` = Base
- `-token <address>` - Token contract address (required)

### Examples

Get token balance:
```bash
./erc20-cli balance 0x1234567890123456789012345678901234567890 \
  -chain-id 1 \
  -token 0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48
```

Get all token information:
```bash
./erc20-cli info \
  -chain-id 137 \
  -token 0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174
```

Get token name:
```bash
./erc20-cli name -chain-id 1 -token 0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48
```

## Project Structure

```
erc20-cli/
├── main.go                 # CLI interface
├── internal/
│   ├── rpc/
│   │   └── client.go       # RPC client for Ethereum calls
│   └── erc20/
│       └── token.go         # ERC20 token functions
└── go.mod                  # Go module dependencies
```

## How It Works

1. The CLI uses Ethereum RPC calls (`eth_call`) to interact with ERC20 token contracts
2. Function signatures are encoded using Keccak256 hashing (first 4 bytes)
3. Parameters are ABI-encoded and appended to the function selector
4. Responses are decoded from hex format to human-readable values

## Supported Networks

The tool uses public RPC endpoints from publicnode.com:
- Ethereum Mainnet
- Polygon
- Binance Smart Chain
- Arbitrum
- Optimism
- Base

## License

MIT
