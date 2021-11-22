package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type miscTestSuite struct {
	suite.Suite
}

func (suite *miscTestSuite) SetupSuite() {
	// db.InitRedis()
	// db.Redis.FlushAll(context.Background())
	// go worker.InitWorker()
	// db.InitDB()
}

func (s *miscTestSuite) TestUserDomain() {
	assert.Error(s.T(), isDomainValid(randString(33)))
	assert.Error(s.T(), isDomainValid(randString(1)))
	assert.Error(s.T(), isDomainValid("dkje.eeer."))
	assert.Error(s.T(), isDomainValid("dkje.eeer.-"))
	assert.Error(s.T(), isDomainValid(".dkje.eeer."))
	assert.Error(s.T(), isDomainValid("eef%^^%%%.eeer"))
	assert.Error(s.T(), isDomainValid("dkje.?er"))
	assert.Error(s.T(), isDomainValid("d:://kje.eeer."))

	assert.Nil(s.T(), isDomainValid("dfjk.xxx"))
	assert.True(s.T(), true)
}

func (s *miscTestSuite) TearDownSuite() {
	// db.DB.MustExec("delete from clippings where data_id = $1", s.c1.DataID)
	// db.Clean()
}
func TestMiscTestSuite(t *testing.T) {
	suite.Run(t, new(miscTestSuite))
}
