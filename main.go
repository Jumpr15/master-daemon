package main

import (
	"github.com/Jumpr15/master-daemon/config"
	"github.com/Jumpr15/master-daemon/ingress"
	"github.com/Jumpr15/master-daemon/ingress/caddy"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"

	"fmt"
	"log"
)

type LoadBalancer interface {
	GetUpstreamEndpointDetails(ingress.UpstreamEndpoint)
	AddUpstreamEndpoint(ingress.UpstreamEndpoint)
	DeleteUpstreamEndpoint(ingress.UpstreamEndpoint)
}

type ContainerState struct {
	ImageName config.ImageName `mapstructure:"imageName"`
	EnvMap config.EnvMap `mapstructure:"env"`

	ContainerNum config.ContainerNum  `mapstructure:"containerNum"`
}

type ClusterState struct {

}

type MasterDaemon struct {
	ContainerState
	ClusterState
	LoadBalancer
}

func parseYaml() {
	// reads from ./config.yaml
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatalf("Error reading config file, %s", err)
	}

	var parsedState ContainerState

	err = viper.Unmarshal(&parsedState)
	if err != nil {
		log.Fatalf("Error unmarshalling config file, %s", err)
	}
	fmt.Printf("Config: %v\n", parsedState)

	viper.OnConfigChange(func(e fsnotify.Event) {
		fmt.Printf("Config changed: %s", e)

		err = viper.Unmarshal(&parsedState)
		if err != nil {
			log.Fatalf("Error unmarshalling config file, %s", err)
		}
		fmt.Printf("Config: %v\n", parsedState)
	})

	viper.WatchConfig()
	select {}
}

func main() {
	// requires custom json file and caddy initailization
	// ingress := caddy.New("127.0.0.1", "2019")
	_ = caddy.New("127.0.0.1", "2019")


	go parseYaml()

	select {}
}