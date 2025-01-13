package configurationmodule

import (
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"sue.com/application-profiler/utils"
)

func InitConfiguration(configPath string) {
	viper.SetConfigFile(configPath)

	//read config file
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %s\n", err)
	} else {
		log.Info("Config file loaded successfully.")
	}
}

func ParseConfiguration[T interface{}](configPath string) T {
	config := new(T)
	utils.ParseYamlFromFile(configPath, &config)

	return *config
}
