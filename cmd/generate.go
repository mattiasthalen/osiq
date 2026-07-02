// cmd/generate.go

package cmd

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/mattiasthalen/osiq/.ckeletin/pkg/config"
	"github.com/mattiasthalen/osiq/internal/config/commands"
	"github.com/mattiasthalen/osiq/internal/generate"
)

var generateCmd = MustNewCommand(commands.GenerateMetadata, runGenerate)

func init() {
	MustAddToRoot(generateCmd)
}

func runGenerate(cmd *cobra.Command, args []string) error {
	in := getConfigValueWithFlags[string](cmd, "in", config.KeyAppGenerateInput)
	if in == "" {
		return fmt.Errorf("--in is required: path to the OSI semantic model")
	}
	out := getConfigValueWithFlags[string](cmd, "out", config.KeyAppGenerateOutput)
	strict := getConfigValueWithFlags[bool](cmd, "strict", config.KeyAppGenerateStrict)

	connections, defaultConnection := GetConnectionMapping()
	res, err := generate.Run(generate.Options{
		ModelPath:         in,
		Connections:       connections,
		DefaultConnection: defaultConnection,
		GeneratedAt:       time.Now().Format("2006-01-02"),
	})
	if err != nil {
		return err
	}

	if err := writeGeneratedQVS(cmd, out, res.QVS); err != nil {
		return err
	}

	printGenerateSummary(cmd.ErrOrStderr(), res)

	if strict && len(res.Untranslated) > 0 {
		return fmt.Errorf("%d metric(s) untranslated (use --strict=false to emit stubs anyway)", len(res.Untranslated))
	}
	return nil
}

// writeGeneratedQVS writes the generated QVS to stdout (out == "") or to the
// given file path.
func writeGeneratedQVS(cmd *cobra.Command, out string, qvs []byte) error {
	if out == "" {
		_, err := cmd.OutOrStdout().Write(qvs)
		return err
	}
	// #nosec G306 -- generated .qvs is a shareable output artifact, not sensitive data
	if err := os.WriteFile(out, qvs, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", out, err)
	}
	return nil
}

// printGenerateSummary writes the counts/warnings/untranslated report to errOut.
func printGenerateSummary(errOut io.Writer, res *generate.Result) {
	_, _ = fmt.Fprintf(errOut, "osiq: %d datasets, %d measures, %d dimensions, %d untranslated, %d warnings\n",
		res.Datasets, res.Measures, res.Dimensions, len(res.Untranslated), len(res.Warnings))
	for _, w := range res.Warnings {
		_, _ = fmt.Fprintln(errOut, "warning: "+w)
	}
	for _, u := range res.Untranslated {
		_, _ = fmt.Fprintln(errOut, "untranslated: "+u.Name+" — "+u.Reason)
	}
}
