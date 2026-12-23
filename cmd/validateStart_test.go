package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const startedValidationRun = `{"data": {"startValidationRun": {"errors": []}}}`
const startedValidationRunById = `{"data": {"startValidationRunById": {"errors": []}}}`

// clearStartEnv makes sure the build and the URL never come from the
// environment the test suite runs in - GitHub Actions included.
func clearStartEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"YONTRACK_PROJECT_NAME", "YONTRACK_BRANCH_NAME", "YONTRACK_BUILD_NAME",
		"BITBUCKET_BUILD_NUMBER", "GITLAB_CI", "GITHUB_ACTIONS",
	} {
		t.Setenv(name, "")
	}
}

func runValidateStart(t *testing.T, args ...string) error {
	t.Helper()
	cmdWithArgs(t, validateStartCmd, args...)
	return validateStartCmd.RunE(validateStartCmd, nil)
}

// The build is identified by its name, and the URL given is the link to the
// pipeline run.
func TestValidateStartByName(t *testing.T) {
	clearStartEnv(t)
	requests := fakeYontrackRoutes(t, map[string]string{"startValidationRun(": startedValidationRun})

	err := runValidateStart(t, "--project", "my-project", "--branch", "release/1.0", "--build", "42",
		"--validation", "integration-tests", "--url", "https://ci.example.com/run/42")

	require.NoError(t, err)
	require.Len(t, *requests, 1)
	assert.Equal(t, map[string]interface{}{
		"project":         "my-project",
		"branch":          "release-1.0",
		"build":           "42",
		"validationStamp": "integration-tests",
		"url":             "https://ci.example.com/run/42",
	}, (*requests)[0].Variables)
}

// The build is identified by its ID.
func TestValidateStartById(t *testing.T) {
	clearStartEnv(t)
	requests := fakeYontrackRoutes(t, map[string]string{"startValidationRunById(": startedValidationRunById})

	err := runValidateStart(t, "--build-id", "789", "--validation", "integration-tests")

	require.NoError(t, err)
	require.Len(t, *requests, 1)
	assert.Equal(t, map[string]interface{}{
		"buildId":         float64(789),
		"validationStamp": "integration-tests",
	}, (*requests)[0].Variables)
}

// Without --url, the start is linked to the run of the detected CI engine.
func TestValidateStartUrlFromCI(t *testing.T) {
	clearStartEnv(t)
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_SERVER_URL", "https://github.com")
	t.Setenv("GITHUB_REPOSITORY", "my-org/my-repo")
	t.Setenv("GITHUB_RUN_ID", "1234")
	t.Setenv("GITHUB_RUN_ATTEMPT", "2")
	requests := fakeYontrackRoutes(t, map[string]string{"startValidationRunById(": startedValidationRunById})

	err := runValidateStart(t, "--build-id", "789", "--validation", "integration-tests")

	require.NoError(t, err)
	assert.Equal(t, "https://github.com/my-org/my-repo/actions/runs/1234/attempts/2", (*requests)[0].Variables["url"])
}

// An explicit --url wins over the CI engine.
func TestValidateStartExplicitUrlInCI(t *testing.T) {
	clearStartEnv(t)
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("CI_PIPELINE_URL", "https://gitlab.com/my-group/my-project/-/pipelines/42")
	requests := fakeYontrackRoutes(t, map[string]string{"startValidationRunById(": startedValidationRunById})

	err := runValidateStart(t, "--build-id", "789", "--validation", "integration-tests", "--url", "https://ci.example.com/job/7")

	require.NoError(t, err)
	assert.Equal(t, "https://ci.example.com/job/7", (*requests)[0].Variables["url"])
}

// The errors of the mutation - an unknown stamp, a missing permission - fail
// the command.
func TestValidateStartErrors(t *testing.T) {
	clearStartEnv(t)
	fakeYontrackRoutes(t, map[string]string{
		"startValidationRun(": `{"data": {"startValidationRun": {"errors": [{"message": "Validation stamp not found: integration-tests"}]}}}`,
	})

	err := runValidateStart(t, "--project", "my-project", "--branch", "main", "--build", "42", "--validation", "integration-tests")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "Validation stamp not found: integration-tests")
}

// The build is either identified by its ID or by its name, not both.
func TestValidateStartBuildIdWithName(t *testing.T) {
	clearStartEnv(t)
	requests := fakeYontrackRoutes(t, map[string]string{})

	err := runValidateStart(t, "--build-id", "789", "--build", "42", "--validation", "integration-tests")

	assert.EqualError(t, err, "--build-id cannot be used with --build")
	assert.Empty(t, *requests)
}

// The flags of a validation run are refused rather than silently dropped.
func TestValidateStartRefusesValidationRunFlags(t *testing.T) {
	clearStartEnv(t)
	requests := fakeYontrackRoutes(t, map[string]string{})

	err := runValidateStart(t, "--build-id", "789", "--validation", "integration-tests",
		"--description", "Tests", "--evidence", "report.pdf")

	assert.EqualError(t, err, "--description, --evidence cannot be used to start a validation")
	assert.Empty(t, *requests)
}
