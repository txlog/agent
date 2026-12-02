package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/txlog/agent/host"
	"github.com/txlog/agent/server"
)

var (
	cfgFile string
	// Set by initConfig, before any command runs.
	api          *server.Client
	checkVersion bool
)

var rootCmd = &cobra.Command{
	Use: "txlog",
	CompletionOptions: cobra.CompletionOptions{
		DisableDefaultCmd: true,
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is /etc/txlog.yaml)")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.AddConfigPath("/etc")
		viper.SetConfigType("yaml")
		viper.SetConfigName("txlog")
	}
	viper.SetDefault("agent.check_version", true)

	if err := viper.ReadInConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading config file:", err.Error())
		os.Exit(1)
	}

	if !viper.IsSet("server.url") {
		fmt.Fprintln(os.Stderr, "Error reading config file:", "server.url was not set")
		os.Exit(1)
	}

	checkVersion = viper.GetBool("agent.check_version")
	auth := server.Auth{
		APIKey:   viper.GetString("server.api_key"),
		Username: viper.GetString("server.username"),
		Password: viper.GetString("server.password"),
	}
	api = server.New(viper.GetString("server.url"), auth)

	if auth.APIKey != "" {
		if err := api.RequireVersion(server.MinVersionAPIKey); err != nil {
			fmt.Fprintln(os.Stderr, "API key compatibility error:", err.Error())
			fmt.Fprintln(os.Stderr, "Upgrade the server or use basic authentication instead.")
			os.Exit(1)
		}
	}
}

// identify returns the identity of this host, or exits.
func identify() host.Identity {
	h, err := host.Identify()
	if err != nil {
		color.Red("✗ Error identifying host: %v", err)
		os.Exit(1)
	}
	return h
}
