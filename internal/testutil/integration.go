package testutil

import (
	"fmt"
	"lucky_project/config"
	"os"
)

// InitIntegration is called from TestMain before constructing any services.
func InitIntegration(root string) {
	if os.Getenv("LUCKEY_RUN_INTEGRATION_TESTS") != "1" {
		fmt.Println("SKIP integration tests: set LUCKEY_RUN_INTEGRATION_TESTS=1 to enable")
		os.Exit(0)
	}
	check := func(err error) {
		if err != nil {
			fmt.Println("SKIP integration tests:", err)
			os.Exit(0)
		}
	}
	check(os.Chdir(root))
	check(config.InitConfig())
	check(config.InitDB())
	check(config.InitRedis())
}
