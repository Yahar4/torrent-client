package torrent

import (
	"bytes"
	"crypto/sha1"
	"fmt"
	"io"

	"github.com/jackpal/bencode-go"
)

// check 'metainfo files' in specification
type bencodeTorrent struct {
	Announce string             `bencode:"announce"`
	Info     bencodeTorrentInfo `bencode:"info"`
}

type bencodeTorrentInfo struct {
	Name        string `bencode:"name"`
	Length      int    `bencode:"length"`
	PieceLength int    `bencode:"piece length"`
	Pieces      string `bencode:"pieces"`
	RawBytes    []byte `bencode:"-"`
}

// parse metainfo to structs
func Parse(r io.Reader) (*bencodeTorrent, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	data := bencodeTorrent{}
	if err := bencode.Unmarshal(bytes.NewReader(raw), &data); err != nil {
		return nil, err
	}

	info, err := findInfoBytes(raw)
	if err != nil {
		return nil, err
	}

	data.Info.RawBytes = info
	return &data, nil
}

// computes hash and builds piece hashes and converts bencode to a usable struct
func (bto bencodeTorrent) ToTorrentFile() (TorrentFile, error) {
	infoHash, err := bto.Info.hash()
	if err != nil {
		return TorrentFile{}, err
	}

	pieceHashes, err := bto.Info.pieceHashes()
	if err != nil {
		return TorrentFile{}, err
	}

	return TorrentFile{
		Announce:    bto.Announce,
		Name:        bto.Info.Name,
		Length:      bto.Info.Length,
		PieceLength: bto.Info.PieceLength,
		InfoHash:    infoHash,
		PieceHashes: pieceHashes,
	}, nil
}

// computes info_hash
func (bti *bencodeTorrentInfo) hash() ([20]byte, error) {
	if bti.RawBytes == nil {
		return [20]byte{}, fmt.Errorf("raw info bytes not captured")
	}
	return sha1.Sum(bti.RawBytes), nil
}

func (bti *bencodeTorrentInfo) pieceHashes() ([][20]byte, error) {
	hashLen := 20
	buf := []byte(bti.Pieces)

	if len(buf)%hashLen != 0 {
		return nil, fmt.Errorf("error: mailformed hash")
	}

	numHashes := len(buf) / hashLen
	hashes := make([][20]byte, numHashes)

	for i := 0; i < numHashes; i++ {
		copy(hashes[i][:], buf[i*hashLen:(i+1)*hashLen])
	}

	return hashes, nil
}

func findInfoBytes(data []byte) ([]byte, error) {
	if len(data) == 0 || data[0] != 'd' {
		return nil, fmt.Errorf("not a bencoded dict")
	}
	i := 1
	for i < len(data) && data[i] != 'e' {
		colon := bytes.IndexByte(data[i:], ':')
		if colon < 0 {
			return nil, fmt.Errorf("bad key")
		}
		n := 0
		for _, b := range data[i : i+colon] {
			n = n*10 + int(b-'0')
		}
		key := string(data[i+colon+1 : i+colon+1+n])
		i = i + colon + 1 + n

		start := i
		end, err := skipValue(data, i)
		if err != nil {
			return nil, err
		}
		if key == "info" {
			return data[start:end], nil
		}
		i = end
	}
	return nil, fmt.Errorf("no info key")
}

func skipValue(data []byte, i int) (int, error) {
	if i >= len(data) {
		return 0, fmt.Errorf("unexpected end of input")
	}
	switch data[i] {
	case 'i':
		e := bytes.IndexByte(data[i:], 'e')
		if e < 0 {
			return 0, fmt.Errorf("unterminated integer")
		}
		return i + e + 1, nil

	case 'l', 'd':
		isDict := data[i] == 'd'
		i++
		for i < len(data) && data[i] != 'e' {
			if isDict {
				colon := bytes.IndexByte(data[i:], ':')
				if colon < 0 {
					return 0, fmt.Errorf("bad dict key")
				}
				n := 0
				for _, b := range data[i : i+colon] {
					n = n*10 + int(b-'0')
				}
				i += colon + 1 + n
			}
			var err error
			i, err = skipValue(data, i)
			if err != nil {
				return 0, err
			}
		}
		if i >= len(data) {
			return 0, fmt.Errorf("unterminated list/dict")
		}
		return i + 1, nil

	default:
		colon := bytes.IndexByte(data[i:], ':')
		if colon < 0 {
			return 0, fmt.Errorf("bad string")
		}
		n := 0
		for _, b := range data[i : i+colon] {
			n = n*10 + int(b-'0')
		}
		end := i + colon + 1 + n
		if end > len(data) {
			return 0, fmt.Errorf("string overflow")
		}
		return end, nil
	}
}
