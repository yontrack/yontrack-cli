package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Clears every environment variable used by the CI detection so that a test
// never depends on the CI engine the test suite itself runs in, GitHub Actions
// included.
func clearCIEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"BITBUCKET_BUILD_NUMBER",
		"BITBUCKET_WORKSPACE",
		"BITBUCKET_REPO_SLUG",
		"BITBUCKET_COMMIT",
		"GITLAB_CI",
		"CI_PIPELINE_URL",
		"CI_COMMIT_SHA",
		"GITHUB_ACTIONS",
		"GITHUB_SERVER_URL",
		"GITHUB_REPOSITORY",
		"GITHUB_RUN_ID",
		"GITHUB_RUN_ATTEMPT",
		"GITHUB_SHA",
	} {
		t.Setenv(name, "")
	}
}

// Outside any known CI engine, nothing is defaulted.
func TestGetRunInfoDefaultsOutsideCI(t *testing.T) {
	clearCIEnv(t)

	defaults := GetRunInfoDefaults()

	assert.Equal(t, RunInfoDefaults{}, defaults)
}

// Inside Bitbucket Pipelines, the source and the trigger are guessed from the
// BITBUCKET_* variables.
func TestGetRunInfoDefaultsInBitbucketPipelines(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("BITBUCKET_BUILD_NUMBER", "42")
	t.Setenv("BITBUCKET_WORKSPACE", "my-workspace")
	t.Setenv("BITBUCKET_REPO_SLUG", "my-repository")
	t.Setenv("BITBUCKET_COMMIT", "abcdef1234567890")

	defaults := GetRunInfoDefaults()

	// Must match the RunInfoSourceTypeIcon registered in Yontrack
	// (yontrack/yontrack#1760).
	assert.Equal(t, "bitbucket-pipeline", defaults.SourceType)
	assert.Equal(t, "https://bitbucket.org/my-workspace/my-repository/pipelines/results/42", defaults.SourceURI)
	assert.Equal(t, "commit", defaults.TriggerType)
	assert.Equal(t, "abcdef1234567890", defaults.TriggerData)
}

// BITBUCKET_BUILD_NUMBER is the marker for Bitbucket Pipelines: without it, no
// default at all, even if the other variables happen to be set.
func TestGetRunInfoDefaultsWithoutBitbucketBuildNumber(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("BITBUCKET_WORKSPACE", "my-workspace")
	t.Setenv("BITBUCKET_REPO_SLUG", "my-repository")
	t.Setenv("BITBUCKET_COMMIT", "abcdef1234567890")

	defaults := GetRunInfoDefaults()

	assert.Equal(t, RunInfoDefaults{}, defaults)
}

// Without the workspace or the repository, no source URI can be built, but the
// source type and the trigger are still known.
func TestGetRunInfoDefaultsInBitbucketPipelinesWithoutRepository(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("BITBUCKET_BUILD_NUMBER", "42")
	t.Setenv("BITBUCKET_COMMIT", "abcdef1234567890")

	defaults := GetRunInfoDefaults()

	assert.Equal(t, "bitbucket-pipeline", defaults.SourceType)
	assert.Equal(t, "", defaults.SourceURI)
	assert.Equal(t, "commit", defaults.TriggerType)
	assert.Equal(t, "abcdef1234567890", defaults.TriggerData)
}

// Inside GitLab CI, the source and the trigger are guessed from the CI_*
// variables.
func TestGetRunInfoDefaultsInGitLabCI(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("CI_PIPELINE_URL", "https://gitlab.com/my-group/my-project/-/pipelines/42")
	t.Setenv("CI_COMMIT_SHA", "abcdef1234567890")

	defaults := GetRunInfoDefaults()

	// Must match the RunInfoSourceTypeIcon registered in Yontrack for the
	// gitlab-ci CI engine.
	assert.Equal(t, "gitlab-pipeline", defaults.SourceType)
	assert.Equal(t, "https://gitlab.com/my-group/my-project/-/pipelines/42", defaults.SourceURI)
	assert.Equal(t, "commit", defaults.TriggerType)
	assert.Equal(t, "abcdef1234567890", defaults.TriggerData)
}

// GITLAB_CI is the marker for GitLab CI: without it, no default at all, even if
// the other variables happen to be set.
func TestGetRunInfoDefaultsWithoutGitLabCI(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("CI_PIPELINE_URL", "https://gitlab.com/my-group/my-project/-/pipelines/42")
	t.Setenv("CI_COMMIT_SHA", "abcdef1234567890")

	defaults := GetRunInfoDefaults()

	assert.Equal(t, RunInfoDefaults{}, defaults)
}

// GitLab always sets GITLAB_CI to "true": any other value is not GitLab CI.
func TestGetRunInfoDefaultsWithGitLabCINotTrue(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("GITLAB_CI", "false")
	t.Setenv("CI_PIPELINE_URL", "https://gitlab.com/my-group/my-project/-/pipelines/42")
	t.Setenv("CI_COMMIT_SHA", "abcdef1234567890")

	defaults := GetRunInfoDefaults()

	assert.Equal(t, RunInfoDefaults{}, defaults)
}

// Without CI_PIPELINE_URL, there is no source URI, but the source type and the
// trigger are still known.
func TestGetRunInfoDefaultsInGitLabCIWithoutPipelineURL(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("CI_COMMIT_SHA", "abcdef1234567890")

	defaults := GetRunInfoDefaults()

	assert.Equal(t, "gitlab-pipeline", defaults.SourceType)
	assert.Equal(t, "", defaults.SourceURI)
	assert.Equal(t, "commit", defaults.TriggerType)
	assert.Equal(t, "abcdef1234567890", defaults.TriggerData)
}

// Without CI_COMMIT_SHA, there is no trigger data; the trigger type is still
// "commit", as it is for Bitbucket Pipelines.
func TestGetRunInfoDefaultsInGitLabCIWithoutCommit(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("CI_PIPELINE_URL", "https://gitlab.com/my-group/my-project/-/pipelines/42")

	defaults := GetRunInfoDefaults()

	assert.Equal(t, "gitlab-pipeline", defaults.SourceType)
	assert.Equal(t, "https://gitlab.com/my-group/my-project/-/pipelines/42", defaults.SourceURI)
	assert.Equal(t, "commit", defaults.TriggerType)
	assert.Equal(t, "", defaults.TriggerData)
}

// Two CI engines can never be detected at the same time for real, but the
// outcome must not depend on the map order of the environment: the engines are
// tried in a fixed order and Bitbucket Pipelines, detected first, wins. Keeping
// Bitbucket first means adding GitLab cannot change what an existing Bitbucket
// Pipelines user gets.
func TestGetRunInfoDefaultsWithBothEnginesDetected(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("BITBUCKET_BUILD_NUMBER", "42")
	t.Setenv("BITBUCKET_WORKSPACE", "my-workspace")
	t.Setenv("BITBUCKET_REPO_SLUG", "my-repository")
	t.Setenv("BITBUCKET_COMMIT", "abcdef1234567890")
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("CI_PIPELINE_URL", "https://gitlab.com/my-group/my-project/-/pipelines/42")
	t.Setenv("CI_COMMIT_SHA", "0123456789abcdef")

	defaults := GetRunInfoDefaults()

	assert.Equal(t, "bitbucket-pipeline", defaults.SourceType)
	assert.Equal(t, "https://bitbucket.org/my-workspace/my-repository/pipelines/results/42", defaults.SourceURI)
}

// Sets the variables GitHub Actions provides to a first attempt of a workflow
// run.
func setGitHubActionsEnv(t *testing.T) {
	t.Helper()
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_SERVER_URL", "https://github.com")
	t.Setenv("GITHUB_REPOSITORY", "my-org/my-repository")
	t.Setenv("GITHUB_RUN_ID", "1234567890")
	t.Setenv("GITHUB_RUN_ATTEMPT", "1")
	t.Setenv("GITHUB_SHA", "abcdef1234567890")
}

// Inside GitHub Actions, the source and the trigger are guessed from the
// GITHUB_* variables.
func TestGetRunInfoDefaultsInGitHubActions(t *testing.T) {
	clearCIEnv(t)
	setGitHubActionsEnv(t)

	defaults := GetRunInfoDefaults()

	// Must match the RunInfoSourceTypeIcon registered in Yontrack for GitHub,
	// and the type recorded by the GitHub ingestion (WorkflowRunInfo.TYPE).
	assert.Equal(t, "github-workflow", defaults.SourceType)
	assert.Equal(t, "https://github.com/my-org/my-repository/actions/runs/1234567890", defaults.SourceURI)
	assert.Equal(t, "commit", defaults.TriggerType)
	assert.Equal(t, "abcdef1234567890", defaults.TriggerData)
}

// A re-run keeps the run ID: the attempt is added to the source URI so that the
// validations posted by two attempts of the same run can be told apart.
func TestGetRunInfoDefaultsInGitHubActionsReRun(t *testing.T) {
	clearCIEnv(t)
	setGitHubActionsEnv(t)
	t.Setenv("GITHUB_RUN_ATTEMPT", "2")

	defaults := GetRunInfoDefaults()

	assert.Equal(t, "https://github.com/my-org/my-repository/actions/runs/1234567890/attempts/2", defaults.SourceURI)
}

// Without the repository, no source URI can be built, but the source type and
// the trigger are still known.
func TestGetRunInfoDefaultsInGitHubActionsWithoutRepository(t *testing.T) {
	clearCIEnv(t)
	setGitHubActionsEnv(t)
	t.Setenv("GITHUB_REPOSITORY", "")

	defaults := GetRunInfoDefaults()

	assert.Equal(t, "github-workflow", defaults.SourceType)
	assert.Equal(t, "", defaults.SourceURI)
	assert.Equal(t, "commit", defaults.TriggerType)
	assert.Equal(t, "abcdef1234567890", defaults.TriggerData)
}

// Every part of the run URL is needed: without the server URL or the run ID,
// no source URI is set either.
func TestGetRunInfoDefaultsInGitHubActionsWithoutServerURLOrRunID(t *testing.T) {
	for _, name := range []string{"GITHUB_SERVER_URL", "GITHUB_RUN_ID"} {
		t.Run(name, func(t *testing.T) {
			clearCIEnv(t)
			setGitHubActionsEnv(t)
			t.Setenv(name, "")

			defaults := GetRunInfoDefaults()

			assert.Equal(t, "github-workflow", defaults.SourceType)
			assert.Equal(t, "", defaults.SourceURI)
		})
	}
}

// An attempt which is missing or cannot be read only drops the /attempts/
// suffix: the run itself is still linked.
func TestGetRunInfoDefaultsInGitHubActionsWithUnreadableAttempt(t *testing.T) {
	for _, attempt := range []string{"", "second"} {
		t.Run(attempt, func(t *testing.T) {
			clearCIEnv(t)
			setGitHubActionsEnv(t)
			t.Setenv("GITHUB_RUN_ATTEMPT", attempt)

			defaults := GetRunInfoDefaults()

			assert.Equal(t, "https://github.com/my-org/my-repository/actions/runs/1234567890", defaults.SourceURI)
		})
	}
}

// GITHUB_ACTIONS is the marker for GitHub Actions: without it, no default at
// all, even if the other variables happen to be set.
func TestGetRunInfoDefaultsWithoutGitHubActions(t *testing.T) {
	clearCIEnv(t)
	setGitHubActionsEnv(t)
	t.Setenv("GITHUB_ACTIONS", "")

	defaults := GetRunInfoDefaults()

	assert.Equal(t, RunInfoDefaults{}, defaults)
}

// GitHub always sets GITHUB_ACTIONS to "true": any other value is not GitHub
// Actions.
func TestGetRunInfoDefaultsWithGitHubActionsNotTrue(t *testing.T) {
	clearCIEnv(t)
	setGitHubActionsEnv(t)
	t.Setenv("GITHUB_ACTIONS", "false")

	defaults := GetRunInfoDefaults()

	assert.Equal(t, RunInfoDefaults{}, defaults)
}

// GitHub Actions comes last: GitLab CI, detected before it, wins when the
// variables of both are present, so adding GitHub Actions cannot change what
// an existing GitLab CI user gets.
func TestGetRunInfoDefaultsWithGitLabCIAndGitHubActionsDetected(t *testing.T) {
	clearCIEnv(t)
	setGitHubActionsEnv(t)
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("CI_PIPELINE_URL", "https://gitlab.com/my-group/my-project/-/pipelines/42")
	t.Setenv("CI_COMMIT_SHA", "0123456789abcdef")

	defaults := GetRunInfoDefaults()

	assert.Equal(t, "gitlab-pipeline", defaults.SourceType)
	assert.Equal(t, "https://gitlab.com/my-group/my-project/-/pipelines/42", defaults.SourceURI)
}
