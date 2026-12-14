package controllers

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func computeClientSignature(secretKey, timestamp, requestURI string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(timestamp))
	mac.Write([]byte(requestURI))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func (a *Controller) AuthMiddleware(c *gin.Context) {
	secretKey := strings.TrimSpace(a.Config.Section("xclat").Key("hmac_secret").String())
	if secretKey == "" {
		secretKey = strings.TrimSpace(a.Config.Section("xclat").Key("secret_key").String())
	}
	expectedClientID := strings.TrimSpace(a.Config.Section("xclat").Key("client_id").String())
	clientID := strings.TrimSpace(c.GetHeader("X-Client-ID"))
	signatureHeader := strings.TrimSpace(c.GetHeader("X-Client-Signature"))
	timestamp := strings.TrimSpace(c.GetHeader("X-Client-TS"))

	if expectedClientID != "" && clientID != expectedClientID {
		c.JSON(http.StatusOK, gin.H{"code": 403, "message": "Invalid Client-ID"})
		c.Abort()
		return
	}

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "Unable to read request"})
		c.Abort()
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	if secretKey == "" || signatureHeader == "" || timestamp == "" {
		c.JSON(http.StatusOK, gin.H{"code": 413, "message": "Invalid Client-Signature"})
		c.Abort()
		return
	}

	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || absInt64(time.Now().Unix()-ts) > 300 {
		c.JSON(http.StatusOK, gin.H{"code": 413, "message": "Invalid Client-Signature"})
		c.Abort()
		return
	}

	requestURI := a.signedRequestURI(c)
	localSignature := computeClientSignature(secretKey, timestamp, requestURI, bodyBytes)
	log.Printf("XCLAT signature check path=%s client_id=%s body_bytes=%d", requestURI, clientID, len(bodyBytes))
	if !hmac.Equal([]byte(strings.ToLower(localSignature)), []byte(strings.ToLower(signatureHeader))) {
		bodyHash := sha256.Sum256(bodyBytes)
		log.Printf(
			"XCLAT signature mismatch path=%s ts=%s client_id=%s local_sig_prefix=%s remote_sig_prefix=%s body_sha256=%s",
			requestURI,
			timestamp,
			clientID,
			signaturePrefix(localSignature),
			signaturePrefix(signatureHeader),
			hex.EncodeToString(bodyHash[:]),
		)
		c.JSON(http.StatusOK, gin.H{"code": 413, "message": "Invalid Client-Signature"})
		c.Abort()
		return
	}

	c.Next()
}

func (a *Controller) signedRequestURI(c *gin.Context) string {
	if originalURI := c.GetHeader("X-Original-URI"); originalURI != "" {
		return originalURI
	}
	if forwardedURI := c.GetHeader("X-Forwarded-Uri"); forwardedURI != "" {
		return forwardedURI
	}

	requestURI := c.Request.URL.RequestURI()
	prefix := a.Config.Section("xclat").Key("wallet_path_prefix").String()
	if prefix == "" {
		prefix = c.GetHeader("X-Forwarded-Prefix")
	}
	prefix = strings.TrimRight(prefix, "/")
	if prefix == "" || prefix == "/" || strings.HasPrefix(requestURI, prefix+"/") || requestURI == prefix {
		return requestURI
	}
	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	return prefix + requestURI
}

func signaturePrefix(signature string) string {
	signature = strings.TrimSpace(signature)
	if len(signature) <= 12 {
		return signature
	}
	return signature[:12]
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
