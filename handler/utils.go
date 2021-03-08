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
	for i := 0; i < 32; i++ {
		if len(result) > 32 {
			break
		}
		result = result + "|||" + txt
	}
	return []byte(result)[:32]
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
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}
	cfb := cipher.NewCFBDecrypter(block, iv)
	cfb.XORKeyStream(ciphertext[aes.BlockSize:], ciphertext)
	return ciphertext, nil
}
