package bullish

import (
	"crypto/ecdsa"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
)

// SignHMACLogin signs the HMAC login message: HMAC-SHA256(message, secret).
// This matches the official login signing documented at
// https://api.exchange.bullish.com/docs/api/rest/trading-api/v2/#overview--hmac-api-key
func SignHMACLogin(message string, secret []byte) (string, error) {
	mac := hmac.New(sha256.New, secret)
	if _, err := mac.Write([]byte(message)); err != nil {
		return "", err
	}
	return hex.EncodeToString(mac.Sum(nil)), nil
}

// SignHMACPayload signs order/command payloads: SHA256(payload) -> hex -> HMAC-SHA256(hex, secret).
// This matches the official signing format documented at
// https://api.exchange.bullish.com/docs/api/rest/trading-api/v2/#overview--how-to-sign---hmac-api-key
func SignHMACPayload(payload string, secret []byte) (string, error) {
	hash := sha256.Sum256([]byte(payload))
	hexDigest := hex.EncodeToString(hash[:])
	mac := hmac.New(sha256.New, secret)
	if _, err := mac.Write([]byte(hexDigest)); err != nil {
		return "", err
	}
	return hex.EncodeToString(mac.Sum(nil)), nil
}

// SignECDSA signs messages for ECDSA auth: SHA256(message) -> ECDSA sign -> DER -> base64.
func SignECDSA(message string, privateKeyPEM []byte) (string, error) {
	key, err := parseECDSAPrivateKey(privateKeyPEM)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256([]byte(message))
	sig, err := ecdsa.SignASN1(rand.Reader, key, hash[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func parseECDSAPrivateKey(pemBytes []byte) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, errors.New("invalid pem data")
	}
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if ecdsaKey, ok := key.(*ecdsa.PrivateKey); ok {
			return ecdsaKey, nil
		}
	}
	key, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return key, nil
}
