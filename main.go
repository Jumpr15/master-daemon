package main

import (
	caddy "github.com/Jumpr15/master-daemon/ingress/caddy"
)

func main() {
	// requires custom json file and caddy initailization
	// ingress := caddy.New("127.0.0.1", "2019")
	_ = caddy.New("127.0.0.1", "2019")

}