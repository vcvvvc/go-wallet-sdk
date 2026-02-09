package subnetworks

import (
	"bytes"
	"github.com/vcvvvc/go-wallet-sdk/coins/kaspa/kaspad/domain/consensus/model/externalapi"
)

// Less returns true iff id a is less than id b
func Less(a, b externalapi.DomainSubnetworkID) bool {
	return bytes.Compare(a[:], b[:]) < 0
}
