package torrent

type TorrentFile struct {
	Announce    string
	Name        string
	Length      int
	PieceLength int
	InfoHash    [20]byte
	PieceHashes [][20]byte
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
