package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/Yahar4/internal/peers"
	"github.com/Yahar4/internal/torrent"
	"github.com/Yahar4/pkg/utils/id_gen"
)

const localPort = 6881

func main() {
	file, err := os.Open("./ubuntu-26.04-desktop-arm64.iso.torrent")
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
		log.Fatal(err)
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
	//
	// port64, err := strconv.ParseUint(url.Port(), 10, 16)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// port := uint16(port64)
	//
	trackerURL, err := tFile.BuildTrackerURL(peerID, localPort)
	if err != nil {
		return
	}

	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest(http.MethodGet, trackerURL, nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("User-Agent", "MyBitTorrentClient/1.0")

	fmt.Println("trackerURL:", trackerURL)

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("tracker request failed: %v", err)
	}
	defer resp.Body.Close()

	fmt.Println("HTTP status:", resp.StatusCode)
	fmt.Println("Content-Type:", resp.Header.Get("Content-Type"))

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		log.Fatalf("read body: %v", err)
	}

	list, err := peers.ParsePeers(body)
	if err != nil {
		log.Fatal(err)
	}

	for _, p := range list {
		fmt.Printf("peer %s:%d\n", p.IP, p.Port)
	}
}
