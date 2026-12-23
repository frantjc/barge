package barge

import (
	"github.com/spf13/pflag"
	"helm.sh/helm/v3/pkg/cli"
)

var (
	helm = cli.New()
)

func AddFlags(fs *pflag.FlagSet) {
	hfs := pflag.NewFlagSet("helm", pflag.ContinueOnError)
	helm.AddFlags(hfs)
	hfs.VisitAll(func(f *pflag.Flag) {
		// barge's own persistent --debug sets its log level. Helm's would
		// replace it on every subcommand, and barge doesn't read helm.Debug.
		if f.Name != "debug" {
			fs.AddFlag(f)
		}
	})
}

func HelmSettings() *cli.EnvSettings {
	return helm
}
