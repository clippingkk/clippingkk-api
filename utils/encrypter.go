package utils

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"strings"
)

func GetIVFromUserEmail(email string) []byte {
	result := strings.Repeat(email, aes.BlockSize)
	return []byte(result)[:aes.BlockSize]
}

func GetKeyFromUserEmail(email string) []byte {
	result := ""
	for i := 0; i < 32; i++ {
		if len(result) > 32 {
			break
		}
		result = result + "|||" + email
	}
	return []byte(result)[:32]
}

func pKCS5Padding(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	// space in ascii
	padtext := bytes.Repeat([]byte{byte(32)}, padding)
	return append(ciphertext, padtext...)
}

func Encrypt(key, text []byte) ([]byte, error) {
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

func Decrypt(key, text []byte) ([]byte, error) {
	// key, _ := hex.DecodeString("6368616e676520746869732070617373")
	// ciphertext, _ := hex.DecodeString("7dd015f06bec7f1b8f6559dad89f4131da62261786845100056b353194ad")

	block, err := aes.NewCipher(key)
	if err != nil {
		return []byte{}, err
	}
	if len(text) < aes.BlockSize {
		return []byte{}, errors.New("ciphertext too short")
	}
	iv := text[:aes.BlockSize]
	ciphertext := text[aes.BlockSize:]

	stream := cipher.NewCFBDecrypter(block, iv)

	stream.XORKeyStream(ciphertext, ciphertext)
	fmt.Printf("%s", ciphertext)
	return ciphertext, nil
}
