package tap

import (
	"errors"
	"net/netip"

	"github.com/shanth1/polygon/core/internal/domain"
)

func openEndpoint(namespace string, node domain.Node, prefix netip.Prefix) (endpoint, error) {
	return nil, errors.New("TAP requires Linux")
}
