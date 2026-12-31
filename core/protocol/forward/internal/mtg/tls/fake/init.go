// Adapted from mtg-multi. See internal/mtg/LICENSE and NOTICE.md.
package fake

import "errors"

var ErrBadDigest = errors.New("incorrect client random")
