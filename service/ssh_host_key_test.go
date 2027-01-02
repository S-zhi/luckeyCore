package service

import (
	"crypto/ed25519"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
	"lucky_project/config"
)

func TestSSHHostKeyCallback(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	_, err := sshHostKeyCallback(config.SSHConfig{})
	require.ErrorContains(t, err, "SSH_KNOWN_HOSTS")
	cb, err := sshHostKeyCallback(config.SSHConfig{InsecureIgnoreHostKey: true})
	require.NoError(t, err)
	require.NoError(t, cb("", nil, nil))

	file := filepath.Join(home, ".ssh", "known_hosts")
	require.NoError(t, os.Mkdir(filepath.Dir(file), 0700))
	pub, _, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	key, err := ssh.NewPublicKey(pub)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(file, []byte(knownhosts.Line([]string{"host.test"}, key)+"\n"), 0600))
	addr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 22}
	_, err = sshHostKeyCallback(config.SSHConfig{KnownHosts: filepath.Join(home, "missing")})
	require.ErrorContains(t, err, "SSH_KNOWN_HOSTS")
	for _, path := range []string{"", file} {
		cb, err = sshHostKeyCallback(config.SSHConfig{KnownHosts: path})
		require.NoError(t, err)
		require.NoError(t, cb("host.test:22", addr, key))
		require.Error(t, cb("unknown.test:22", addr, key))
	}
}
