package suggestions

import (
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestParseSearchSuggestionsNormalizesDeduplicatesAndLimits(t *testing.T) {
	body := `[
      "funk",
      [" funk ", "FUNK MIX", "funk   mix", "funk antigo", "funk 2026", "funk remix", "funk playlist", "funk brasil", "funk novo", "funk hits", "funk extra"]
    ]`

	suggestions, err := parseSearchSuggestions([]byte(body), "  funk  ")

	require.NoError(t, err)
	require.Equal(t, []string{
		"FUNK MIX",
		"funk antigo",
		"funk 2026",
		"funk remix",
		"funk playlist",
		"funk brasil",
		"funk novo",
		"funk hits",
	}, suggestions)
}

func TestParseSearchSuggestionsRejectsUnexpectedPayload(t *testing.T) {
	_, err := parseSearchSuggestions([]byte(`["funk", {"unexpected": true}]`), "funk")
	require.ErrorContains(t, err, "suggestion list")
}

func TestNormalizeSearchQuery(t *testing.T) {
	require.Equal(t, "música para trabalhar", normalizeSearchQuery("  música\tpara\n trabalhar  "))
}

func TestReadLimitedBody(t *testing.T) {
	body, err := readLimitedBody(strings.NewReader("1234"), 4)
	require.NoError(t, err)
	require.Equal(t, "1234", string(body))

	_, err = readLimitedBody(strings.NewReader("12345"), 4)
	require.ErrorContains(t, err, "exceeded")
}
