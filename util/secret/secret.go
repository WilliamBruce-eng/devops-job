package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"fmt"
)

var (
	// AES密码加密秘钥相关
	KEY = "V6OidbQlVlMyLM62z8dP3e0DbtzbFnXo"
	IV  = []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f}
)

// 加密字符串
func Encrypt(s string) string {
	block := newAES()
	plainbyte := []byte(s)
	cipherbyte := make([]byte, len(plainbyte))

	stream := cipher.NewCFBEncrypter(block, IV)
	stream.XORKeyStream(cipherbyte, plainbyte)

	return fmt.Sprintf("%x", cipherbyte)
}

// 解密字符串
func Decrypt(s string) string {
	block := newAES()
	cipherbyte, _ := hex.DecodeString(s)

	stream := cipher.NewCFBDecrypter(block, IV)
	stream.XORKeyStream(cipherbyte, cipherbyte)

	return fmt.Sprintf("%s", cipherbyte)
}

// 创建加密算法AES
func newAES() cipher.Block {
	block, _ := aes.NewCipher([]byte(KEY))

	return block
}
