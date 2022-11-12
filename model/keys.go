package model

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/pem"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/sirupsen/logrus"
)

type KeysService interface {
	Encrypt(msg []byte) ([]byte, error)
	Decrypt(msg []byte) ([]byte, error)
}

type keysService struct {
	privKey *rsa.PrivateKey
	pubKey  *rsa.PublicKey
}

// Decrypt implements KeysService
func (k keysService) Decrypt(msg []byte) ([]byte, error) {
	return rsa.DecryptOAEP(sha1.New(), rand.Reader, k.privKey, msg, nil)
}

// Encrypt implements KeysService
func (k keysService) Encrypt(msg []byte) ([]byte, error) {
	return rsa.EncryptOAEP(sha1.New(), rand.Reader, k.pubKey, msg, nil)
}

func NewKeysService() KeysService {
	privBlock, _ := pem.Decode(config.CKEncryptPrivKey)
	pubBlock, _ := pem.Decode(config.CKEncryptPubKey)
	priv, err := x509.ParsePKCS1PrivateKey(privBlock.Bytes)
	if err != nil {
		logrus.Errorln("bad private key: ", err)
	}

	pubKeyRaw, err := x509.ParsePKIXPublicKey(pubBlock.Bytes)
	if err != nil {
		logrus.Errorln("bad pub key: ", err)
	}
	pub, ok := pubKeyRaw.(*rsa.PublicKey)
	if !ok {
		logrus.Errorln("Unable to parse RSA public key, generating a temp one: ", err.Error())
	}

	return keysService{
		privKey: priv,
		pubKey:  pub,
	}
}
