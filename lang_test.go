package main

import (
	"os"
	"testing"
)

// Upstream's tests check the Japanese texts.
func TestMain(m *testing.M) {
	lang, defaultLang = langJA, langJA
	os.Exit(m.Run())
}
