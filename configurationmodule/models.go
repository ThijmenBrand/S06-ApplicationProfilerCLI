package configurationmodule

type UserDefinedConfig struct {
	Server      serverConfig           `yaml:"server"`
	Application map[string]interface{} `yaml:"application"`
}

type serverConfig struct {
	IP         string `yaml:"ip"`
	Port       uint32 `yaml:"port"`
	User       string `yaml:"user"`
	PrivateKey string `yaml:"privateKey"`
	Timeout    int    `yaml:"timeout"`
	Password   string `yaml:"password"`
	KeyPhrase  string `yaml:"keyPhrase"`
}
