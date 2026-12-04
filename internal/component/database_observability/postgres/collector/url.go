package collector

import (
	"errors"
	"strings"

	"github.com/lib/pq"
)

// errInvalidURL replaces the errors from pq.ParseURL, which quote the
// connection string they were given, credentials included.
var errInvalidURL = errors.New("invalid URL format: the DSN must start with postgres:// or postgresql://, and special characters in the user name and password must be percent-encoded")

func ParseURL(url string) (map[string]string, error) {
	if url == "postgresql://" || url == "postgres://" {
		return map[string]string{}, nil
	}

	raw, err := pq.ParseURL(url) //nolint:staticcheck // pq.ParseURL is deprecated but needed to extract DSN key-value pairs
	if err != nil {
		return nil, errInvalidURL
	}

	res := map[string]string{}

	unescaper := strings.NewReplacer(`\'`, `'`, `\\`, `\`)

	for keypair := range strings.SplitSeq(raw, " ") {
		parts := strings.SplitN(keypair, "=", 2)
		if len(parts) != 2 {
			// The key-value pair can be a fragment of the password, so it
			// must not be included in the error.
			return nil, errors.New("unexpected key-value pair from pq")
		}

		key := parts[0]
		value := parts[1]

		// Undo all the transformations ParseURL did: remove wrapping
		// quotes and then unescape the escaped characters.
		value = strings.TrimPrefix(value, "'")
		value = strings.TrimSuffix(value, "'")
		value = unescaper.Replace(value)

		res[key] = value
	}

	return res, nil
}
