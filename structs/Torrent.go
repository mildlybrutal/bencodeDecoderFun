package structs

type Torrent struct {
	Announcer    string   `bencode:"announce"`
	Created_by   string   `bencode:"created_by"`
	Created_data string   `bencode:"created_date"`
	Encoding     string   `bencode:"encoding"`
	Comment      string   `bencode:"comment"`
	Info         InfoDict `bencode:"info"`
}

type InfoDict struct {
	PieceLength int    `bencode:"piece length"`
	Pieces      string `bencode:"pieces"`
	Name        string `bencode:"name"`

	Length int `bencode:"length"`

	Files []File `bencode:"files"`
}

type File struct {
	Length int      `bencode:"length"`
	Md5Sum string   `bencode:"md5Sum"`
	Path   []string `bencode:"path"`
}

func (i *InfoDict) IsMultiFile() bool {
	return len(i.Files) > 0
}
