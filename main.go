package main

import (
	"bufio"
	"fmt"
	"os"

	bencode "github.com/mildlybrutal/bencodee/bencode"
	"github.com/mildlybrutal/bencodee/structs"
)

func main() {
	filepath := "fedora.torrent"
	data, err := os.Open(filepath)
	if err != nil {
		fmt.Println("File reading err", err)
		return
	}
	defer data.Close()

	reader := bufio.NewReader(data)
	decoder := bencode.NewDecoder(reader)

	result, err := decoder.Decode()
	if err != nil {
		fmt.Println("Decode error:", err)
		return
	}

	fmt.Println("Decoded:", result)
}

func processTorrent(t structs.Torrent) {
	fmt.Printf("Torrent Name: %s\n", t.Info.Name)

	if t.Info.IsMultiFile() {
		fmt.Println("mode: multifile")
		for _, f := range t.Info.Files {
			fmt.Printf("- File: %v (Size: %d bytes)\n", f.Path, f.Length)
		}
	} else {
		fmt.Println("mode: single file")
		fmt.Printf("- Size: %d bytes\n", t.Info.Length)
	}
}
