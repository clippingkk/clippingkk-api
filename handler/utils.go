package handler

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"
	"strings"
)

func getIVFromText(txt string) []byte {
	result := strings.Repeat(txt, aes.BlockSize)
	return []byte(result)[:aes.BlockSize]
}

func getKeyFromText(txt string) []byte {
	result := ""
	for i := 0; i < 16; i++ {
		if len(result) > 16 {
			break
		}
		result = result + "|||" + txt
	}
	return []byte(result)[:16]
}

func pKCS5Padding(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	// space in ascii
	padtext := bytes.Repeat([]byte{byte(32)}, padding)
	return append(ciphertext, padtext...)
}

func encrypt(key, text []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	dataNeedToEncrypt := pKCS5Padding(text, 16)
	ciphertext := make([]byte, aes.BlockSize+len(dataNeedToEncrypt))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}
	cfb := cipher.NewCFBEncrypter(block, iv)
	cfb.XORKeyStream(ciphertext[aes.BlockSize:], dataNeedToEncrypt)
	return ciphertext, nil
}

func decrypt(key, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	iv := []byte(xIVStr)[:aes.BlockSize]
	cfb := cipher.NewCFBDecrypter(block, iv)
	cfb.XORKeyStream(ciphertext, ciphertext)
	return ciphertext, nil
}
