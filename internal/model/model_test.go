package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSecretType_Valid(t *testing.T) {
	t.Parallel()

	valid := []SecretType{Credentials, Text, Binary, Card}
	for _, tp := range valid {
		assert.True(t, tp.Valid(), "%q should be valid", tp)
	}

	assert.False(t, SecretType("bogus").Valid(), "bogus type should be invalid")
}
