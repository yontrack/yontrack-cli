package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	config "yontrack/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// noConfiguration points the CLI at a configuration file which does not exist.
func noConfiguration(t *testing.T) {
	t.Helper()
	previous := config.ConfigFilePath
	config.ConfigFilePath = filepath.Join(t.TempDir(), "none.yaml")
	t.Cleanup(func() { config.ConfigFilePath = previous })
}

func TestVersionWithoutConfigurationPrintsTheCLIVersion(t *testing.T) {
	noConfiguration(t)

	var out bytes.Buffer
	assert.NoError(t, version(&out))

	assert.Equal(t, "CLI Version "+config.Version+"\nYontrack: no configuration\n", out.String())
}

func TestVersionPrintsTheYontrackVersion(t *testing.T) {
	fakeYontrack(t, `{"data":{"info":{"version":{"display":"5.1.2"}}}}`)
	url := mustSelectedURL(t)

	var out bytes.Buffer
	assert.NoError(t, version(&out))

	assert.Equal(t, "CLI Version "+config.Version+"\nYontrack URL "+url+"\nYontrack Version 5.1.2\n", out.String())
}

func TestVersionWithUnreachableYontrackStillPrintsTheCLIVersion(t *testing.T) {
	pointConfigurationAt(t, "http://127.0.0.1:1")

	var out bytes.Buffer
	assert.NoError(t, version(&out))

	assert.Contains(t, out.String(), "CLI Version "+config.Version+"\nYontrack URL http://127.0.0.1:1\nYontrack: ")
	assert.NotContains(t, out.String(), "Yontrack Version")
}

func TestVersionCLIOnlyDoesNotNeedAConfiguration(t *testing.T) {
	noConfiguration(t)
	cmdWithArgs(t, versionCmd, "--cli")

	var out bytes.Buffer
	assert.NoError(t, version(&out))

	assert.Equal(t, config.Version+"\n", out.String())
}

func TestVersionOntrackFlagFailsWithoutConfiguration(t *testing.T) {
	noConfiguration(t)
	cmdWithArgs(t, versionCmd, "--ontrack")

	var out bytes.Buffer
	assert.Error(t, version(&out))

	assert.Empty(t, out.String())
}

func mustSelectedURL(t *testing.T) string {
	t.Helper()
	cfg, err := config.GetSelectedConfiguration()
	require.NoError(t, err)
	return cfg.URL
}

func TestVersionWithDisabledConfigurationSaysSo(t *testing.T) {
	configFile := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(configFile, []byte(
		"selected: test\nconfigurations:\n  - name: test\n    url: http://127.0.0.1:1\n    disabled: true\n"), 0o600))
	previous := config.ConfigFilePath
	config.ConfigFilePath = configFile
	t.Cleanup(func() { config.ConfigFilePath = previous })

	var out bytes.Buffer
	assert.NoError(t, version(&out))

	assert.Equal(t, "CLI Version "+config.Version+"\nYontrack URL http://127.0.0.1:1\nYontrack: configuration disabled\n", out.String())
}
