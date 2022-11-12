package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type keysTestSuite struct {
	suite.Suite
}

func (suite *keysTestSuite) SetupSuite() {
}

func (s *keysTestSuite) TestUserInfoUpdate() {
	ks := NewKeysService()
	msg := []byte("helloworld")
	encrypted, err := ks.Encrypt(msg)
	assert.Nil(s.T(), err)
	decrypted, err := ks.Decrypt(encrypted)
	assert.Nil(s.T(), err)

	assert.EqualValues(s.T(), msg, decrypted)
}

func (s *keysTestSuite) TearDownSuite() {
}

func TestKeysTestSuite(t *testing.T) {
	suite.Run(t, new(keysTestSuite))
}
