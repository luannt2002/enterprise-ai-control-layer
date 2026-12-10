package pgstore

import "os"

const legacyEnvPrefix = "EACL_PG_"

func EnvDSN() (admin, app string) {
	return env("ADMIN_DSN"), env("DSN")
}

func env(name string) string {
	if v, ok := os.LookupEnv("EAIS_PG_" + name); ok {
		return v
	}
	return os.Getenv(legacyEnvPrefix + name)
}
