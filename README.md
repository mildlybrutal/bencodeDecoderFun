# Bencode Decoder - SMOL

### Made just for fun

Bencode is a flexible data serializing format used in BitTorrent Protocol (next up ig) to store and transmit structured data.

It supports String, List, Integer, Dictionaries

And it looks like this

```
// Bencoding specification
// String: <length>:<string>
// Integers: i <int> e
// List: l <bencoded values> e
// Dictionary : d <bencoded string> <bencoded values> e
```

You can read the code and run tests using:

```bash
go test -v
```

---

**Credits:**
Arpit Bhayani's BitTorrent Playlist (my fav) - https://www.youtube.com/playlist?list=PLsdq-3Z1EPT1rNeq2GXpnivaWINnOaCd0
