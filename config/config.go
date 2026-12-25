package config

type Config struct {
	App      AppConfig      `toml:"app"`
	Database DatabaseConfig `toml:"database"`
	Session  SessionConfig  `toml:"session"`
}

type AppConfig struct {
	App     string `toml:"name"`
	Debug   string `toml:"debug"`
	BaseURL string `toml:"baseurl"`
	Port    string `toml:"port"`
}

type DatabaseConfig struct {
	Driver    string       `toml:"driver"`
	HostName  string       `toml:"host"`
	Port      int          `toml:"port"`
	Username  string       `toml:"username"`
	Password  string       `toml:"password"`
	Dbname    string       `toml:"dbname"`
	Charset   string       `toml:"charset"`
	ParseTime bool         `toml:"parsetime"`
	Loc       string       `toml:"loc"`
	TLS       bool         `toml:"tls"`
	Pool      DBPoolConfig `toml:"pool"`
}

type DBPoolConfig struct {
	MaxOpen int `toml:"max_open"`
	MaxIdle int `toml:"max_idle"`
	MaxConn int `toml:"conn_max_lifetime_minutes"`
}

type SessionConfig struct {
	Secret      string `toml:"secret"`
	CookieName  string `toml:"cookie_name"`
	MaxAgeHours int    `toml:"max_age_hours"`
	HTTPOnly    bool   `toml:"http_only"`
	Secure      bool   `toml:"secure"`
	SameSite    string `toml:"same_site"`
}
