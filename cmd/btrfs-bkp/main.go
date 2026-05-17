package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// version is set during build via ldflags
var version = "dev"

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "btrfs-bkp",
	Short: "btrfs-bkp is a Go CLI tool for creating and managing backups of btrfs subvolumes",
	Long:  `btrfs-bkp creates local read-only snapshots and optionally ships them to a remote destination as compressed btrfs send streams.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	//	Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	rootCmd.PersistentFlags().String("config", "/etc/btrfs-bkp", "Config directory")
	rootCmd.PersistentFlags().String("state", "/var/lib/btrfs-bkp/state.json", "State file path")
	rootCmd.PersistentFlags().Bool("dry-run", false, "Print actions without executing btrfs/xz commands or writing state")
	rootCmd.PersistentFlags().Bool("verbose", false, "Enable structured key=value log output to stderr")
	rootCmd.PersistentFlags().Bool("version", false, "Print version and exit")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}