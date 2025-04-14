package shortener

import (
	"crypto/sha256"
	"fmt"
	"github.com/itchyny/base58-go"
	"math/big"
	"os"
)

func sha256Of(input string) []byte {
	algorithm := sha256.New()
	algorithm.Write([]byte(input))
	return algorithm.Sum(nil)
}

/*
The reasons are mostly related to the user experience,
Base58 reduces confusion in character output.
Satoshi Nakamoto the anonymous early developer of the
Bitcoin protocol and creator of the encoding scheme gave
some good reasons  on why Base58.
*/
func base58Encoded(bytes []byte) string {
	encoding := base58.BitcoinEncoding
	encoded, err := encoding.Encode(bytes)
	if err != nil {
		fmt.Println("Error encoding to base58:", err)
		os.Exit(1)
	}
	return string(encoded)
}

func GenerateShortLink(originalLink string) string {
	urlHash := sha256Of(originalLink)
	encoded := new(big.Int).SetBytes(urlHash).Uint64()
	finalString := base58Encoded([]byte(fmt.Sprintf("%d", encoded)))
	return finalString[:8]
}
