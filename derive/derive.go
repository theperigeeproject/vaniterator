package derive

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"github.com/btcsuite/btcd/btcutil/bech32"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/tyler-smith/go-bip39"
	"golang.org/x/crypto/ripemd160"
)

const hrp = "bc"

// hash160 computes RIPEMD160(SHA256(b)).
func hash160(b []byte) []byte {
	s := sha256.Sum256(b)
	h := ripemd160.New()
	h.Write(s[:])
	return h.Sum(nil)
}

// toP2WPKH encodes a compressed public key as a native SegWit P2WPKH bech32 address.
func toP2WPKH(pub []byte) (string, error) {
	program5, err := bech32.ConvertBits(hash160(pub), 8, 5, true)
	if err != nil {
		return "", err
	}
	program := make([]byte, 0, len(program5)+1)
	program = append(program, 0x00)
	program = append(program, program5...)
	return bech32.Encode(hrp, program)
}

// Hex derives a P2WPKH address from 32 random bytes.
func Hex() (addr, priv string, err error) {
	var b [32]byte
	if _, err = rand.Read(b[:]); err != nil {
		return "", "", err
	}
	key := secp256k1.PrivKeyFromBytes(b[:])
	pub := key.PubKey().SerializeCompressed()
	addr, err = toP2WPKH(pub)
	if err != nil {
		return "", "", err
	}
	return addr, hex.EncodeToString(b[:]), nil
}

// Bip39 derives a P2WPKH address from a fresh 12-word mnemonic at m/84'/0'/0'/0/0.
func Bip39() (addr, priv string, err error) {
	entropy, err := bip39.NewEntropy(128)
	if err != nil {
		return "", "", err
	}
	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		return "", "", err
	}
	seed := bip39.NewSeed(mnemonic, "")
	master, err := hdkeychain.NewMaster(seed, &chaincfg.MainNetParams)
	if err != nil {
		return "", "", err
	}
	node := master
	path := []uint32{
		hdkeychain.HardenedKeyStart + 84,
		hdkeychain.HardenedKeyStart,
		hdkeychain.HardenedKeyStart,
		0,
		0,
	}
	for _, idx := range path {
		node, err = node.Derive(idx)
		if err != nil {
			return "", "", err
		}
	}
	ec, err := node.ECPubKey()
	if err != nil {
		return "", "", err
	}
	addr, err = toP2WPKH(ec.SerializeCompressed())
	if err != nil {
		return "", "", err
	}
	return addr, mnemonic, nil
}
