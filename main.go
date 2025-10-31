package main

import (
	"log"

	"github.com/jesusgoku/jellysearch-go/cmd"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "jellysearch",
	Short: "full-text search for Jellyfin",
	Long:  "Replace Jellyfin search with full-text search",
}

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Run Jellysearch Server",
	Long:  "Run Jellysearch Server",
	Run:   cmd.ServerCmd,
}

var makeIndexCmd = &cobra.Command{
	Use:     "make-index",
	Aliases: []string{"mi"},
	Short:   "Make JellySearch Index",
	Long:    "Make JellySearch Index",
	Run:     cmd.MakeIndexCmd,
}

var searchCmd = &cobra.Command{
	Use:     "search [query]",
	Aliases: []string{"s"},
	Short:   "Search in Index",
	Long:    "Search in Index",
	Args:    cobra.ExactArgs(1),
	Run:     cmd.SearchCmd,
}

func init() {
	rootCmd.AddCommand(serverCmd, makeIndexCmd, searchCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
