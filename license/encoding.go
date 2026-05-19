package license

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"encoding/base32"
)

var ErrInvalidLicense = errors.New("invalid license")

/*
BuildLicenseBlob combines payload and signature into a single binary structure.
Format: [4 bytes payload length][payload][signature]
*/
func BuildLicenseBlob(payload []byte, sig []byte) []byte {
	buf := new(bytes.Buffer)

	binary.Write(buf, binary.BigEndian, uint32(len(payload)))
	buf.Write(payload)
	buf.Write(sig)

	return buf.Bytes()
}

/*
ParseLicenseBlob extracts payload and signature from binary license data.
*/
func ParseLicenseBlob(data []byte) ([]byte, []byte, error) {
	if len(data) < 4+64 {
		return nil, nil, ErrInvalidLicense
	}

	length := binary.BigEndian.Uint32(data[:4])
	if len(data) < int(4+length+64) {
		return nil, nil, ErrInvalidLicense
	}

	payload := data[4 : 4+length]
	sig := data[4+length: 4+length+64]

	return payload, sig, nil
}

/*
EncodeLicenseKey converts binary license data into a Base32 string.
*/
func EncodeLicenseKey(data []byte) string {
	enc := base32.StdEncoding.WithPadding(base32.NoPadding)
	return enc.EncodeToString(data)
}

/*
DecodeLicenseKey converts Base32 license string back into binary data.
*/
func DecodeLicenseKey(key string) ([]byte, error) {
	key = strings.ReplaceAll(key, "-", "")
	key = strings.ToUpper(key)
	
	enc := base32.StdEncoding.WithPadding(base32.NoPadding)
	return enc.DecodeString(strings.ToUpper(key))
}

/*
FormatLicenseKey formats a raw Base32 string into groups of 4 characters.
*/
func FormatLicenseKey(key string) string {
	key = strings.ToUpper(strings.ReplaceAll(key, "-", ""))

	var out string
	for i, c := range key {
		if i > 0 && i%4 == 0 {
			out += "-"
		}
		out += string(c)
	}

	return out
}