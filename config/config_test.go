package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

type testEnv map[string]string

func (env testEnv) lookup(key string) (string, bool) {
	v, ok := env[key]
	return v, ok
}

func TestLoadConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	cfg, err := loadConfig(testEnv{}.lookup)
	require.NoError(t, err)
	cwd, err := os.Getwd()
	require.NoError(t, err)
	require.Equal(t, cwd, cfg.Storage.Root)
	require.Equal(t, 8080, cfg.Server.Port)
	require.Equal(t, 3306, cfg.DB.Port)
	require.Equal(t, 6379, cfg.Redis.Port)

	require.NoError(t, os.Mkdir("config", 0755))
	require.NoError(t, os.WriteFile(DefaultConfigFilePath, []byte("server: {port: 8081}"), 0600))
	cfg, err = loadConfig(testEnv{}.lookup)
	require.NoError(t, err)
	require.Equal(t, 8081, cfg.Server.Port)
	require.NoError(t, os.WriteFile("custom.yaml", []byte("server: {port: 8090}\ndb: {host: yaml, user: custom}\nstorage: {root: data}"), 0600))
	env := testEnv{
		"LUCKEY_CONFIG_PATH":           "custom.yaml",
		"LUCKEY_DB_HOST":               "preferred",
		"DB_HOST":                      "generic",
		"MYSQL_PORT":                   "3307",
		"MYSQL_DATABASE":               "example",
		"REDIS_DB":                     "3",
		"LUCKEY_REDIS_HOST":            "cache",
		"CORS_ALLOWED_ORIGINS":         "https://a.test, https://b.test",
		"SSH_KNOWN_HOSTS":              "keys",
		"SSH_INSECURE_IGNORE_HOST_KEY": "true",
		"BAIDU_ACCESS_TOKEN":           "placeholder",
	}
	cfg, err = loadConfig(env.lookup)
	require.NoError(t, err)
	require.Equal(t, 8090, cfg.Server.Port)
	require.Equal(t, "preferred", cfg.DB.Host)
	require.Equal(t, "custom", cfg.DB.User)
	require.Equal(t, 3307, cfg.DB.Port)
	require.Equal(t, "example", cfg.DB.DBName)
	require.Equal(t, "cache", cfg.Redis.Host)
	require.Equal(t, 3, cfg.Redis.DB)
	require.Equal(t, []string{"https://a.test", "https://b.test"}, cfg.CORS.AllowedOrigins)
	require.Equal(t, SSHConfig{KnownHosts: "keys", InsecureIgnoreHostKey: true}, cfg.SSH)
	require.Equal(t, "placeholder", cfg.BaiduPan.AccessToken)
	require.Equal(t, filepath.Join(cwd, "data"), cfg.Storage.Root)
	env["STORAGE_ROOT"] = "artifacts"
	env["PORT"] = "9000"
	cfg, err = loadConfig(env.lookup)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(cwd, "artifacts"), cfg.Storage.Root)
	require.Equal(t, 9000, cfg.Server.Port)
}

func TestInvalidEnvironment(t *testing.T) {
	for key, value := range (testEnv{"LUCKEY_SERVER_PORT": "bad", "DB_PORT": "65536", "REDIS_PORT": "0", "REDIS_DB": "-1", "SSH_INSECURE_IGNORE_HOST_KEY": "maybe"}) {
		_, err := loadConfig(testEnv{key: value}.lookup)
		require.ErrorContains(t, err, key)
	}
}

func TestEnvironmentWithoutConfigFile(t *testing.T) {
	t.Chdir(t.TempDir())
	env := testEnv{
		"LUCKEY_STORAGE_ROOT": "local",
		"STORAGE_ROOT":        "ignored",
		"LUCKEY_SERVER_PORT":  "8001",
		"REDIS_PASSWORD":      "placeholder",
		"LUCKEY_DB_PASSWORD":  "placeholder",
	}
	cfg, err := loadConfig(env.lookup)
	require.NoError(t, err)
	root, err := filepath.Abs("local")
	require.NoError(t, err)
	require.Equal(t, root, cfg.Storage.Root)
	require.Equal(t, 8001, cfg.Server.Port)
	require.Equal(t, "placeholder", cfg.Redis.Password)
	require.Equal(t, "placeholder", cfg.DB.Password)
}
