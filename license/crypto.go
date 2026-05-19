package license

import (
	"os"
	"crypto/rand"
	"crypto/ed25519"
)

/*
GenerateKeyPair creates a new Ed25519 public/private key pair and returns both keys.
*/
func GenerateKeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	return pub, priv, err
}

/*
SaveKey writes raw key bytes to a file.
*/
func SaveKey(path string, key []byte) error {
	return os.WriteFile(path, key, 0600)
}

/*
LoadPrivateKey reads a private key from disk.
*/
func LoadPrivateKey(path string) (ed25519.PrivateKey, error) {
	data, err := os.ReadFile(path)
	return ed25519.PrivateKey(data), err
}

/*
LoadPublicKey reads a public key from disk.
*/
func LoadPublicKey(path string) (ed25519.PublicKey, error) {
	data, err := os.ReadFile(path)
	return ed25519.PublicKey(data), err
}

/*
SignPayload signs license payload bytes using a private key and returns the signature.
*/
func SignPayload(priv ed25519.PrivateKey, payload []byte) []byte {
	return ed25519.Sign(priv, payload)
}

/*
VerifyPayload checks if a signature is valid for a payload using the public key.
*/
func VerifyPayload(pub ed25519.PublicKey, payload []byte, sig []byte) bool {
	return ed25519.Verify(pub, payload, sig)
}