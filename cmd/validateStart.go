package cmd

import (
	"fmt"
	"strings"
	"yontrack/utils"

	"github.com/spf13/cobra"

	client "yontrack/client"
	config "yontrack/config"
)

// validateStartIgnoredFlags are the flags 'validate start' inherits from
// 'validate' but has no use for: they describe a validation run, and a start
// is not one. Giving one is refused rather than silently dropped.
var validateStartIgnoredFlags = []string{
	"description",
	"source-type", "source-uri", "trigger-type", "trigger-data", "run-time",
	"evidence", "evidence-optional", "evidence-tool", "evidence-tool-version", "evidence-source-url",
}

var validateStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Reports a validation of a build as started",
	Long: `Reports a validation of a build as started, so that the branch builds view
of Yontrack shows it as running, rather than waiting, and times it from its
start (requires Yontrack 6.1).

Call it when the validation begins, and 'yontrack validate' once it is over:

    yontrack validate start -p PROJECT -b BRANCH -n BUILD -v VALIDATION
    ...
    yontrack validate -p PROJECT -b BRANCH -n BUILD -v VALIDATION -s PASSED

The build can also be given by its ID:

    yontrack validate start --build-id 789 -v VALIDATION

--url links the start to the pipeline run. It defaults to the pipeline URL of
the detected CI engine - the same as the --source-uri of a validation run.

One validation stamp is started per call. A new start of the same validation on
the same build - a retry, a re-run - replaces the previous one.

There is no cancel signal: a cancelled pipeline reports an INTERRUPTED
validation run:

    yontrack validate -p PROJECT -b BRANCH -n BUILD -v VALIDATION -s INTERRUPTED
`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return validateStart(cmd)
	},
}

func validateStart(cmd *cobra.Command) error {
	var ignored []string
	for _, name := range validateStartIgnoredFlags {
		if cmd.Flags().Changed(name) {
			ignored = append(ignored, "--"+name)
		}
	}
	if len(ignored) > 0 {
		return fmt.Errorf("%s cannot be used to start a validation", strings.Join(ignored, ", "))
	}

	validation, err := cmd.Flags().GetString("validation")
	if err != nil {
		return err
	}
	if validation == "" {
		return fmt.Errorf("validation is required (use --validation flag)")
	}

	url, err := cmd.Flags().GetString("url")
	if err != nil {
		return err
	}
	if url == "" {
		url = utils.GetRunInfoDefaults().SourceURI
	}

	buildId, err := cmd.Flags().GetInt("build-id")
	if err != nil {
		return err
	}

	variables := map[string]interface{}{
		"validationStamp": validation,
	}
	if url != "" {
		variables["url"] = url
	}

	var query, mutation string
	if cmd.Flags().Changed("build-id") {
		for _, name := range []string{"project", "branch", "build"} {
			if cmd.Flags().Changed(name) {
				return fmt.Errorf("--build-id cannot be used with --%s", name)
			}
		}
		if buildId <= 0 {
			return fmt.Errorf("--build-id must be a positive build ID")
		}
		variables["buildId"] = buildId
		mutation = "startValidationRunById"
		query = `
			mutation StartValidationRunById($buildId: Int!, $validationStamp: String!, $url: String) {
				startValidationRunById(input: {
					buildId: $buildId,
					validationStamp: $validationStamp,
					url: $url
				}) {
					errors {
						message
					}
				}
			}
		`
	} else {
		project, branch, build, err := utils.GetProjectBranchBuildFlags(cmd, false, true)
		if err != nil {
			return err
		}
		variables["project"] = project
		variables["branch"] = branch
		variables["build"] = build
		mutation = "startValidationRun"
		query = `
			mutation StartValidationRun($project: String!, $branch: String!, $build: String!, $validationStamp: String!, $url: String) {
				startValidationRun(input: {
					project: $project,
					branch: $branch,
					build: $build,
					validationStamp: $validationStamp,
					url: $url
				}) {
					errors {
						message
					}
				}
			}
		`
	}

	cfg, err := config.GetSelectedConfiguration()
	if err != nil {
		return err
	}

	// Both mutations have the same payload, under their own name
	var payload map[string]struct {
		Errors []struct {
			Message string
		}
	}
	if err := client.GraphQLCall(cfg, query, variables, &payload); err != nil {
		return err
	}
	return client.CheckDataErrors(payload[mutation].Errors)
}

func init() {
	validateCmd.AddCommand(validateStartCmd)

	validateStartCmd.Flags().Int("build-id", 0, "ID of the build, instead of --project, --branch and --build")
	validateStartCmd.Flags().String("url", "", "Link to the pipeline run. Defaults to the pipeline URL in the detected CI engine (see the README).")
}
