package main

import (
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
)

// CWE-327: Use of a Broken or Risky Cryptographic Algorithm (MD5 for password hashing)
func hashPassword(password string) string {
	h := md5.Sum([]byte(password))
	return hex.EncodeToString(h[:])
}

// CWE-330: weak randomness used for a security-sensitive token
func generateWeakToken() string {
	b := make([]byte, 16)
	rand.Read(b) // note: math/rand would be worse, but predictable seeding patterns elsewhere in real code also count
	return hex.EncodeToString(b)
}

// CWE-639: Insecure Direct Object Reference - no ownership/auth check on resource access
func getInvoiceHandler(w http.ResponseWriter, r *http.Request) {
	invoiceID := r.URL.Query().Get("id")
	// No check that the requesting user owns this invoice ID
	query := "SELECT * FROM invoices WHERE id = " + invoiceID
	rows, err := db.Query(query)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
	fmt.Fprintf(w, "Invoice data for ID %s", invoiceID)
}
