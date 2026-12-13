package torrent

import (
	"net/url"
	"strconv"
	"strings"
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
		return "", err
	}

	escapeBinary := func(b []byte) string {
		s := url.QueryEscape(string(b))
		return strings.ReplaceAll(s, "+", "%20")
	}

	params := url.Values{
		"info_hash":  []string{escapeBinary(t.InfoHash[:])},
		"peer_id":    []string{escapeBinary(peerID[:])},
		"port":       []string{strconv.Itoa(int(port))},
		"uploaded":   []string{"0"},
		"downloaded": []string{"1"},
		"compact":    []string{"1"},
		"left":       []string{strconv.Itoa(t.Length)},
		"event":      []string{"started"},
	}

	var parts []string
	for k, vs := range params {
		for _, v := range vs {
			parts = append(parts, k+"="+v)
		}
	}

	baseURL.RawQuery = strings.Join(parts, "&")
	return baseURL.String(), nil
}
