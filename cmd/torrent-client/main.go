package main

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
}

// computes info_hash
func (bti *bencodeTorrentInfo) hash() ([20]byte, error) {
	var buf bytes.Buffer

	err := bencode.Marshal(&buf, *bti)
	if err != nil {
		return [20]byte{}, err
	}

	hash := sha1.Sum(buf.Bytes())

	return hash, err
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

type TorrentFile struct {
	Announce    string
	Name        string
	Length      int
	PieceLength int
	InfoHash    [20]byte
	PieceHashes [][20]byte
}

// parse metainfo to structs
func Parse(r io.Reader) (*bencodeTorrent, error) {
	data := bencodeTorrent{}
	err := bencode.Unmarshal(r, &data)

	if err != nil {
		return nil, err
	}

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
