package config

import "os"

type Config struct {
	ServiceName string
	GRPCListen  string
	HTTPListen  string
	SharedToken string
}

func Load(serviceName string) Config {
	return Config{
		ServiceName: serviceName,
		GRPCListen:  getenv("GRPC_LISTEN", ":50051"),
		HTTPListen:  getenv("HTTP_LISTEN", ":8081"),
		SharedToken: getenv("S2S_TOKEN", "dev-token"),
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
