package rpc_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/rpc"
)

func ExampleNetworkName() {
	fmt.Println(rpc.NetworkName(rpc.PassphraseTestnet))
	fmt.Println(rpc.NetworkName(rpc.PassphraseMainnet))
	fmt.Println(rpc.NetworkName(rpc.PassphraseFuturenet))
	fmt.Println(rpc.NetworkName("unknown passphrase"))

	// Output:
	// testnet
	// mainnet
	// futurenet
	// unknown
}
