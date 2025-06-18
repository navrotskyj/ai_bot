package config

type Config struct {
	Service Service
	Log     LogSettings
}

type Service struct {
	Id      string
	Address string
	Consul  string
}

type LogSettings struct {
	Lvl     string
	Json    bool
	Otel    bool
	File    string
	Console bool
}
