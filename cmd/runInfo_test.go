package cmd

import (
	"encoding/json"
	"testing"
	"yontrack/client"
	"yontrack/utils"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var bitbucketDefaults = utils.RunInfoDefaults{
	SourceType:  "bitbucket-pipeline",
	SourceURI:   "https://bitbucket.org/my-workspace/my-repository/pipelines/results/42",
	TriggerType: "commit",
	TriggerData: "abcdef1234567890",
}

var gitlabDefaults = utils.RunInfoDefaults{
	SourceType:  "gitlab-pipeline",
	SourceURI:   "https://gitlab.com/my-group/my-project/-/pipelines/42",
	TriggerType: "commit",
	TriggerData: "abcdef1234567890",
}

var githubDefaults = utils.RunInfoDefaults{
	SourceType:  "github-workflow",
	SourceURI:   "https://github.com/my-org/my-repository/actions/runs/1234567890",
	TriggerType: "commit",
	TriggerData: "abcdef1234567890",
}

// Inside a CI engine, with no flag given, every field is defaulted from the
// environment.
func TestApplyRunInfoDefaultsWithoutFlags(t *testing.T) {
	info := applyRunInfoDefaults(client.RunInfo{}, bitbucketDefaults)

	assert.Equal(t, "bitbucket-pipeline", info.SourceType)
	assert.Equal(t, "https://bitbucket.org/my-workspace/my-repository/pipelines/results/42", info.SourceURI)
	assert.Equal(t, "commit", info.TriggerType)
	assert.Equal(t, "abcdef1234567890", info.TriggerData)
}

// Explicit flags always win over the CI defaults.
func TestApplyRunInfoDefaultsWithExplicitFlags(t *testing.T) {
	runTime := 80
	info := applyRunInfoDefaults(client.RunInfo{
		SourceType:  "jenkins",
		SourceURI:   "https://jenkins/job/my-job/1",
		TriggerType: "scm",
		TriggerData: "0123456789abcdef",
		RunTime:     &runTime,
	}, bitbucketDefaults)

	assert.Equal(t, "jenkins", info.SourceType)
	assert.Equal(t, "https://jenkins/job/my-job/1", info.SourceURI)
	assert.Equal(t, "scm", info.TriggerType)
	assert.Equal(t, "0123456789abcdef", info.TriggerData)
	assert.Equal(t, &runTime, info.RunTime)
}

// Defaulting is per field: only the fields which were not given are filled in.
func TestApplyRunInfoDefaultsMixesFlagsAndDefaults(t *testing.T) {
	info := applyRunInfoDefaults(client.RunInfo{
		SourceURI: "https://jenkins/job/my-job/1",
	}, bitbucketDefaults)

	assert.Equal(t, "bitbucket-pipeline", info.SourceType)
	assert.Equal(t, "https://jenkins/job/my-job/1", info.SourceURI)
	assert.Equal(t, "commit", info.TriggerType)
	assert.Equal(t, "abcdef1234567890", info.TriggerData)
}

// The defaulting is engine-agnostic: inside GitLab CI, with no flag given,
// every field is defaulted from the environment.
func TestApplyRunInfoDefaultsWithoutFlagsInGitLabCI(t *testing.T) {
	info := applyRunInfoDefaults(client.RunInfo{}, gitlabDefaults)

	assert.Equal(t, "gitlab-pipeline", info.SourceType)
	assert.Equal(t, "https://gitlab.com/my-group/my-project/-/pipelines/42", info.SourceURI)
	assert.Equal(t, "commit", info.TriggerType)
	assert.Equal(t, "abcdef1234567890", info.TriggerData)
}

// Explicit flags win over the GitLab CI defaults too.
func TestApplyRunInfoDefaultsWithExplicitFlagsInGitLabCI(t *testing.T) {
	runTime := 80
	info := applyRunInfoDefaults(client.RunInfo{
		SourceType:  "jenkins",
		SourceURI:   "https://jenkins/job/my-job/1",
		TriggerType: "scm",
		TriggerData: "0123456789abcdef",
		RunTime:     &runTime,
	}, gitlabDefaults)

	assert.Equal(t, "jenkins", info.SourceType)
	assert.Equal(t, "https://jenkins/job/my-job/1", info.SourceURI)
	assert.Equal(t, "scm", info.TriggerType)
	assert.Equal(t, "0123456789abcdef", info.TriggerData)
	assert.Equal(t, &runTime, info.RunTime)
}

// Explicit flags win over the GitHub Actions defaults too.
func TestApplyRunInfoDefaultsWithExplicitFlagsInGitHubActions(t *testing.T) {
	runTime := 80
	info := applyRunInfoDefaults(client.RunInfo{
		SourceType:  "jenkins",
		SourceURI:   "https://jenkins/job/my-job/1",
		TriggerType: "scm",
		TriggerData: "0123456789abcdef",
		RunTime:     &runTime,
	}, githubDefaults)

	assert.Equal(t, "jenkins", info.SourceType)
	assert.Equal(t, "https://jenkins/job/my-job/1", info.SourceURI)
	assert.Equal(t, "scm", info.TriggerType)
	assert.Equal(t, "0123456789abcdef", info.TriggerData)
	assert.Equal(t, &runTime, info.RunTime)
}

// Outside any known CI engine, nothing changes.
func TestApplyRunInfoDefaultsOutsideCI(t *testing.T) {
	runTime := 80
	info := applyRunInfoDefaults(client.RunInfo{RunTime: &runTime}, utils.RunInfoDefaults{})

	assert.Equal(t, client.RunInfo{RunTime: &runTime}, info)
}

// The run info is only omitted when neither a flag nor a CI default provides
// anything.
func TestIsRunInfoEmpty(t *testing.T) {
	runTime := 80
	assert.True(t, isRunInfoEmpty(client.RunInfo{}))
	assert.False(t, isRunInfoEmpty(client.RunInfo{SourceType: "bitbucket-pipeline"}))
	assert.False(t, isRunInfoEmpty(client.RunInfo{SourceURI: "https://bitbucket.org/w/r/pipelines/results/42"}))
	assert.False(t, isRunInfoEmpty(client.RunInfo{TriggerType: "commit"}))
	assert.False(t, isRunInfoEmpty(client.RunInfo{TriggerData: "abcdef"}))
	assert.False(t, isRunInfoEmpty(client.RunInfo{RunTime: &runTime}))
}

func TestGetRunInfoDuration(t *testing.T) {
	t.Setenv("BITBUCKET_BUILD_NUMBER", "")
	t.Setenv("GITLAB_CI", "")
	t.Setenv("GITHUB_ACTIONS", "")
	for _, tc := range []struct {
		args     []string
		duration string
	}{
		{[]string{"--source-type", "local"}, ""},
		{[]string{"--run-time", "0"}, "0"},
		{[]string{"--source-type", "local", "--run-time", "80"}, "80"},
	} {
		cmd := &cobra.Command{}
		InitRunInfoCommandFlags(cmd)
		require.NoError(t, cmd.ParseFlags(tc.args))
		info, err := GetRunInfo(cmd)
		require.NoError(t, err)
		require.NotNil(t, info, tc.args)
		encoded, err := json.Marshal(info)
		require.NoError(t, err)
		var fields map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(encoded, &fields))
		assert.Equal(t, tc.duration, string(fields["runTime"]), tc.args)
	}
}
