package config

type cfg struct {
	Port       int
	RedisHost  string
	RedisPort  int
	DbHost     string
	DbPwd      string
	DbDatabase string
	IsDev      bool
}
