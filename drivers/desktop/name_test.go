package desktop

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSuggestedName_UsesTheFirstLineMadeSafeForAFileName(t *testing.T) {
	require.Equal(t, "Groceries.txt", suggestedName("Groceries\nmilk"))
	require.Equal(t, "a b c.txt", suggestedName("a/b:c"))
	require.Equal(t, "body.txt", suggestedName("   \n\nbody"))
	require.Equal(t, "Untitled.txt", suggestedName(" \n "))
	require.Equal(t, "Untitled.txt", suggestedName(""))
	require.Len(t, suggestedName(strings.Repeat("x", 200)), suggestedNameLimit+len(".txt"))
}
