package main

import (
	"fmt"
	"log"
)

func testPasswordLeakedToLog() {
	password := "supersecret123"
	log.Println(password) // NON_COMPLIANT
}

func testSecretLeakedToFmt() {
	secret := "my-secret-value"
	fmt.Println(secret) // NON_COMPLIANT
}

func testTokenLeakedToPrintf() {
	authToken := "tok_abc123"
	log.Printf("Token: %s", authToken) // NON_COMPLIANT
}

func testApiKeyLeakedToLog() {
	apiKey := "AKIAIOSFODNN7EXAMPLE"
	fmt.Printf("Key is %s", apiKey) // NON_COMPLIANT
}

func testCredentialLeakedToLog() {
	credential := "admin:password"
	log.Println(credential) // NON_COMPLIANT
}

func testPrivateKeyLeakedToLog() {
	privateKey := "-----BEGIN RSA PRIVATE KEY-----"
	log.Println(privateKey) // NON_COMPLIANT
}

// Safe cases - should NOT trigger alerts

func testNonSensitiveVarToLog() {
	username := "john"
	log.Println(username) // COMPLIANT
}

func testSensitiveNotLogged() {
	password := "supersecret123"
	_ = password // COMPLIANT
}

func main() {}
