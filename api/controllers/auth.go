package controllers

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"github.com/gin-gonic/gin"
	"io"
	"log"
	"net/http"
	"strings"
)

// Function to compute MD5 signature
func computeSignature(secretKey, method string, payload string) string {
	// Concatenate values
	data := fmt.Sprintf("%s|%s|%s", secretKey, strings.ToUpper(method), payload)

	// Compute MD5 hash
	hash := md5.Sum([]byte(data))

	// Convert to hex string
	return hex.EncodeToString(hash[:])
}
func (a *Controller) AuthMiddleware(c *gin.Context) {
	var secretKey = a.Config.Section("spribe").Key("secret_key").String()
	authHeader := c.GetHeader("X-Signature")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token required"})
		c.Abort()
		return
	}

	// Read and preserve request body
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Unable to read request"})
		c.Abort()
		return
	}

	// Reset request body so downstream can read it
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	rawJSONString := string(bodyBytes)
	method := c.Request.Method

	log.Printf("Found Payload: %s", rawJSONString)

	// Compute and verify signature
	signature := computeSignature(secretKey, method, rawJSONString)
	log.Printf("Signature: %s", signature)

	//Uncomment to enable signature check
	if signature != authHeader {
		c.Header("X-ErrorMessage", "Invalid Signature response") // Set custom error message in header
		c.Header("X-ErrorCode", "1")                             // Set custom error message in header
		c.AbortWithStatus(500)
		return
	}

	c.Next()
}
