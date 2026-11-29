package main

import (
	"io"

	"github.com/jackpal/bencode-go"
)

// check 'metainfo files' in specification
type TorrentFile struct {
	Announce string      `bencode:"announce"`
	Info     TorrentInfo `bencode:"info"`
}

type TorrentInfo struct {
	Name        string `bencode:"name"`
	Length      int    `bencode:"length"`
	PieceLength int    `bencode:"piece length"`
	Pieces      string `bencode:"pieces"`
}

// parse metainfo to structs
func Parse(r io.Reader) (*TorrentFile, error) {
	data := TorrentFile{}
	err := bencode.Unmarshal(r, &data)

	if err != nil {
		return nil, err
	}

	return &data, nil
}
