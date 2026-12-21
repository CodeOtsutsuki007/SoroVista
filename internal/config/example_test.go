package config_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/config"
)

func ExampleValidContractID() {
	// A valid Stellar contract ID starts with 'C' and is 56 characters long with valid checksum.
	validID := "CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC"
	invalidID := "NOT-A-CONTRACT"

	fmt.Println(config.ValidContractID(validID))
	fmt.Println(config.ValidContractID(invalidID))

	// Output:
	// true
	// false
}
