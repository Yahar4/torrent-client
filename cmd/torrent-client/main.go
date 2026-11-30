package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"

	"github.com/Yahar4/internal/torrent"
	"github.com/Yahar4/pkg/utils/id_gen"
)

func main() {
	file, err := os.Open("../../debian-13.8.0-amd64-netinst.iso.torrent")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	t, err := torrent.Parse(file)
	if err != nil {
		log.Fatal(err)
	}

	tFile, err := t.ToTorrentFile()
	if err != nil {
		log.Fatal()
	}

	// extracting the announce field from link
	url, err := url.Parse(t.Announce)
	if err != nil {
		log.Fatalf("error: $v", err)
	}
	fmt.Println(url.Port())

	// this is just and example
	peerID, err := id_gen.GeneratePeerID()
	if err != nil {
		log.Fatal(err)
	}

	port64, err := strconv.ParseUint(url.Port(), 10, 16)
	if err != nil {
		log.Fatal()
	}
	port := uint16(port64)

	trackerURL, err := tFile.BuildTrackerURL(peerID, port)
	if err != nil {
		return
	}
}
