package test

import (
	"bytes"
	"crypto/aes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/zeromicro/go-zero/core/codec"
)

// pkcs7Padding 为 AES-ECB 填充
func pkcs7Padding(data []byte, blockSize int) []byte {
	pad := blockSize - len(data)%blockSize
	padText := bytes.Repeat([]byte{byte(pad)}, pad)
	return append(data, padText...)
}

// AES-ECB 加密
func aesECBEncrypt(src, key []byte) ([]byte, error) {
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, fmt.Errorf("AES key 长度必须是 16/24/32 字节，当前 %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	bs := block.BlockSize()
	src = pkcs7Padding(src, bs)
	dst := make([]byte, len(src))
	for i := 0; i < len(src); i += bs {
		block.Encrypt(dst[i:i+bs], src[i:i+bs])
	}
	return dst, nil
}

func TestGoZeroSignatureRequest(t *testing.T) {
	pubKey := []byte(`-----BEGIN PUBLIC KEY-----
MFwwDQYJKoZIhvcNAQEBBQADSwAwSAJBAKBCn4xIKvrgKqiwuX49pICfmcyNqtMT
TK0rDNZKP8Bog1rDNAPGXvGIf8RduRbRHWp3XGrfK+37V1CKQO/Z5z8CAwEAAQ==
-----END PUBLIC KEY-----`)
	contentType := "1"                // 类型为 1 即加密
	fingerprint := "1234567812345678" // 16 字节
	aesKey := []byte(fingerprint)

	urlPath := "/usercenter/v1/user/detail"
	fullURL := "http://127.0.0.1:2222" + urlPath

	type LoginBody struct {
		//Mobile   string `json:"mobile"`
		//Password string `json:"password"`
	}
	body := LoginBody{
		//Mobile:   "197219423923",
		//Password: "123456",
	}

	var bodyBytes []byte
	rawBody, err := json.Marshal(body)
	if err != nil {
		t.Fatal("序列化失败:", err)
	}
	t.Logf("🔸 原始 JSON body: %s", rawBody)

	if contentType == "1" {

		// 1. AES-ECB 加密并 Base64
		encrypted, err := aesECBEncrypt(rawBody, aesKey)
		if err != nil {
			t.Fatal("❌ AES 加密失败:", err)
		}
		bodyBase64 := base64.StdEncoding.EncodeToString(encrypted)
		t.Logf("🔐 加密后 body(Base64): %s", bodyBase64)
		bodyBytes = []byte(bodyBase64)
	} else {
		bodyBytes = rawBody
	}

	// 2. HMAC key 和 RSA secret 构造
	hmacKey := aesKey
	base64Key := base64.StdEncoding.EncodeToString(hmacKey)

	timestamp := fmt.Sprintf("%d", time.Now().Unix())

	secretPlain := fmt.Sprintf("version=v1;type=%s;key=%s;time=%s", contentType, base64Key, timestamp)
	t.Logf("🔐 secret 明文: %s", secretPlain)

	encrypter, err := codec.NewRsaEncrypter(pubKey)
	if err != nil {
		t.Fatal("❌ RSA 加密器失败:", err)
	}
	encSec, err := encrypter.Encrypt([]byte(secretPlain))
	if err != nil {
		t.Fatal("❌ RSA secret 加密失败:", err)
	}
	secret := base64.StdEncoding.EncodeToString(encSec)
	t.Logf("🔐 secret(Base64 RSA): %s", secret)

	// 3. 对加密后的 body 做 SHA256 + 签名
	sha := sha256.New()
	sha.Write(bodyBytes)
	bodyHashHex := fmt.Sprintf("%x", sha.Sum(nil))
	t.Logf("📦 SHA256(bodyBase64): %s", bodyHashHex)

	signContent := strings.Join([]string{
		timestamp,
		"POST",
		urlPath,
		"", // query
		bodyHashHex,
	}, "\n")
	t.Logf("📄 签名原文:\n%s", signContent)

	h := hmac.New(sha256.New, hmacKey)
	h.Write([]byte(signContent))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))
	t.Logf("✅ 签名(Base64): %s", signature)

	// 4. 构造请求
	req, err := http.NewRequest("POST", fullURL, bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatal("❌ 请求构造失败:", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Content-Security", fmt.Sprintf(
		"key=%s; secret=%s; signature=%s",
		fingerprint,
		secret,
		signature,
	))

	// 5. 发起请求
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("❌ 请求失败：%v", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	t.Logf("📬 状态：%d，响应：%s", resp.StatusCode, respBody)
}
