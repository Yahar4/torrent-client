package id_gen

import "crypto/rand"

func GeneratePeerID() ([20]byte, error) {
	var peerID [20]byte

	copy(peerID[:], "-MY0001-")

	if _, err := rand.Read(peerID[8:]); err != nil {
		return peerID, err
	}

	return peerID, nil
}
