package license

import "encoding/json"


type License struct {
	Product  string   `json:"product"`
	UserID   string   `json:"user_id"`
	Expiry   string   `json:"expiry"`
	Features []string `json:"features"`
}

/*
EncodeLicense converts a License struct into JSON bytes.
*/
func EncodeLicense(l License) ([]byte, error) {
	return json.Marshal(l)
}

/*
DecodeLicense converts JSON bytes back into a License struct.
*/
func DecodeLicense(data []byte) (License, error) {
	var l License
	err := json.Unmarshal(data, &l)
	return l, err
}