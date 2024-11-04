package configuration

type GlobalConfig struct {
	Server ServerOptions      `yaml:"server"`
	App    ApplicationOptions `yaml:"application"`
}

type ServerOptions struct {
	Ip       string `yaml:"ip"`
	Password string `yaml:"password"`
	Username string `yaml:"username"`
}

type ApplicationOptions struct {
	Name     string `yaml:"name"`
	Language string `yaml:"language"`
	AppPath  string `yaml:"app_path"`
}
