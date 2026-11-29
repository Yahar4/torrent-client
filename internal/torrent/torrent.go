package torrent

import (
	"net/url"
	"strconv"
)

type TorrentFile struct {
	Announce    string
	Name        string
	Length      int
	PieceLength int
	InfoHash    [20]byte
	PieceHashes [][20]byte
}

func (t *TorrentFile) BuildTrackerURL(peerID [20]byte, port uint16) (string, error) {
	baseURL, err := url.Parse(t.Announce)
	if err != nil {
		return "", nil
	}

	params := url.Values{
		"info_hash":  []string{string(t.InfoHash[:])},
		"peer_id":    []string{string(peerID[:])},
		"port":       []string{strconv.Itoa(int(port))},
		"uploaded":   []string{"0"},
		"downloaded": []string{"1"},
		"compact":    []string{"1"},
		"left":       []string{strconv.Itoa(t.Length)},
	}

	baseURL.RawQuery = params.Encode()
	return baseURL.String(), nil
}
