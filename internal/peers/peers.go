package peers

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"

	"github.com/jackpal/bencode-go"
)

type Peer struct {
	IP   net.IP
	Port uint16
}

func Unmarshal(peersBin []byte) ([]Peer, error) {
	const peerSize = 6 // cause we have ip (4 bytes) + port (2 bytes)

	if len(peersBin)%peerSize != 0 {
		err := fmt.Errorf("Recieved malformed peers list")
		return nil, err
	}

	numPeers := len(peersBin) / peerSize

	peers := make([]Peer, numPeers)
	for i := 0; i < numPeers; i++ {
		offset := i * peerSize
		peers[i].IP = net.IP(peersBin[offset : offset+4])
		peers[i].Port = binary.BigEndian.Uint16(peersBin[offset+4 : offset+6])
	}
	return peers, nil
}

func ParsePeers(body []byte) ([]Peer, error) {
	var raw interface{}
	if err := bencode.Unmarshal(bytes.NewReader(body), &raw); err != nil {
		return nil, err
	}

	m, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("response is %T, not a dict", raw)
	}

	if reason, ok := m["failure reason"].(string); ok {
		return nil, fmt.Errorf("tracker: %s", reason)
	}

	peersVal, exists := m["peers"]
	if !exists {
		return nil, fmt.Errorf("no 'peers' key; got: %v", keys(m))
	}

	switch p := peersVal.(type) {
	case string:
		return Unmarshal([]byte(p))
	case []byte:
		return Unmarshal(p)
	case []interface{}:
		out := make([]Peer, 0, len(p))

		for _, item := range p {
			d, ok := item.(map[string]interface{})
			if !ok {
				continue
			}

			ip, _ := d["ip"].(string)
			port, _ := d["port"].(int64)
			out = append(out, Peer{IP: net.ParseIP(ip), Port: uint16(port)})
		}

		return out, nil
	default:
		return nil, fmt.Errorf("unexpected peers type %T", peersVal)
	}

}

func keys(m map[string]interface{}) []string {
	out := make([]string, 0, len(m))

	for k := range m {
		out = append(out, k)
	}

	return out
}
