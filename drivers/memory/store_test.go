package memory_test

import (
	"testing"

	"github.com/bionis-labs/draft/drivers/memory"
	"github.com/bionis-labs/draft/internal/contract"
)

func TestStore_SatisfiesTheStoreContract(t *testing.T) {
	contract.Run(t, func(t *testing.T) contract.Store { return memory.NewStore() })
}
