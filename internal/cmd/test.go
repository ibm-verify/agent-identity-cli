package cmd

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"github.com/ibm-verify/agent-identity-cli/internal/i18n"
	"github.com/ibm-verify/agent-identity-cli/internal/input"
	"github.com/ibm-verify/agent-identity-cli/internal/resource"
)

// newTest returns test, with a subcommand for each resource that can be tested.
func newTest(opts *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "test",
		Short: i18n.T("test.short", nil),
		Long:  i18n.T("test.long", nil),
	}
	for _, r := range resources() {
		if r.Test != nil {
			cmd.AddCommand(newTestResource(opts, r))
		}
	}
	return cmd
}

func newTestResource(opts *options, r *resource.Resource) *cobra.Command {
	var f dataFlags
	cmd := &cobra.Command{
		Use:     r.Name + " (-d <file|-> | --template)",
		Aliases: r.Aliases,
		Short:   i18n.T("test.resource_short", map[string]any{"Resource": r.Name}),
		Example: fmt.Sprintf("  ibm-agentid test %[1]s --template > %[1]s.yaml\n  ibm-agentid test %[1]s -d %[1]s.yaml", r.Name),
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTest(cmd, opts, r, &f)
		},
	}
	f.add(cmd)
	return cmd
}

// runTest prints the result to stdout, and fails when the test did not pass so
// that scripts can rely on the exit code. The data is parsed before any token
// is fetched, so bad data fails without a network call.
func runTest(cmd *cobra.Command, opts *options, r *resource.Resource, f *dataFlags) error {
	if f.template {
		b, err := r.Template(f.output)
		if err != nil {
			return err
		}
		_, err = cmd.OutOrStdout().Write(b)
		return err
	}
	if err := checkFormat(f.output, "yaml", "json"); err != nil {
		return err
	}
	if f.file == "" {
		return i18n.Wrap(input.ErrInvalidInput, "resource.data_required", map[string]any{"Verb": "test"})
	}

	data, err := input.Read(f.file, os.Stdin)
	if err != nil {
		return err
	}
	p, err := r.Parse(data)
	if err != nil {
		return err
	}

	c, err := connect(cmd, opts)
	if err != nil {
		return err
	}

	fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("test.warning", nil))
	slog.Info("test", "resource", r.Name)
	out, passed, err := r.Test(cmd.Context(), c.Conn, p)
	if err != nil {
		return c.explain(cmd, err)
	}
	if err := writeValue(cmd.OutOrStdout(), out, f.output); err != nil {
		return err
	}
	if !passed {
		return i18n.Wrap(resource.ErrTestFailed, "test.failed", nil)
	}
	return nil
}
