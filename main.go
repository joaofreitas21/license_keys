package main 

import (
	"fmt"
	"flag"
	"license_keys/license"
)

func main() {

	user := flag.String("user", "", "user id")
	product := flag.String("product", "PRO", "product type")
	expiry := flag.String("expiry", "", "expiry date YYYY-MM-DD")

	flag.Parse()

	if *user == "" || *expiry == "" {
		fmt.Println("missing required flags: --user and --expiry")
		return
	}

	run(*user, *product, *expiry)
}

/*
run generates a license key from CLI inputs and prints it.
*/
func run(user, product, expiry string) {
	_, priv, _ := license.GenerateKeyPair()

	l := license.License{
		Product:  product,
		UserID:   user,
		Expiry:   expiry,
		Features: []string{"export"},
	}

	payload, _ := license.EncodeLicense(l)
	sig := license.SignPayload(priv, payload)

	blob := license.BuildLicenseBlob(payload, sig)

	key := license.EncodeLicenseKey(blob)
	key = license.FormatLicenseKey(key)

	fmt.Println("\nLICENSE KEY:")
	fmt.Println(key)
}

