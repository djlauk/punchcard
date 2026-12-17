/*
Copyright © 2020 Daniel J. Lauk <daniel.lauk@gmail.com>

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program. If not, see <http://www.gnu.org/licenses/>.
*/

package cmd

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// version returns the program version, as recorded by the Go toolchain:
// the module version for `go install ...@vX.Y.Z`, and the version derived
// from the git tag for `go build` in a checkout (e.g. v0.5.0, or something
// like v0.5.1-0.20261217101500-abcdef123456+dirty between releases).
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "(devel)"
	}
	return info.Main.Version
}

var cfgFile string

// configErr holds an error from initConfig, which cannot return one.
var configErr error
var verbose bool

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "punchcard",
	Short: "A simple CLI for tracking time",
	Long: `Punchcard is a CLI tool for tracking time. You can use it for tracking
billable hours or just out of curiosity, where your time goes.`,
	Version: version(),
	// Errors are printed once, by Execute.
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Flags have been parsed and validated at this point. Errors from
		// here on are not usage errors, so don't print the usage for them.
		cmd.SilenceUsage = true
		if !needsConfig(cmd) {
			return nil
		}
		return configErr
	},
}

// needsConfig reports whether cmd reads the configuration. Commands that
// don't (help, examples, shell completion) work even with a broken config.
func needsConfig(cmd *cobra.Command) bool {
	for c := cmd; c != nil; c = c.Parent() {
		switch c.Name() {
		case "help", "examples", "completion", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd:
			return false
		}
	}
	return true
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.punchcard.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Print debug and/or progress information")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	// rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		if err != nil {
			configErr = err
			return
		}

		// Search config in home directory with name ".punchcard" (without extension).
		viper.AddConfigPath(home)
		viper.SetConfigName(".punchcard")
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in. Not finding one in the
	// default location is fine; a broken one, or a missing one that was
	// given with --config, is an error.
	if err := viper.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if cfgFile != "" || !errors.As(err, &notFound) {
			configErr = fmt.Errorf("reading config file: %w", err)
		}
		return
	}
	if verbose {
		fmt.Println("Using config file:", viper.ConfigFileUsed())
	}
}
