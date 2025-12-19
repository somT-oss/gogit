/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"gogit/utils"

	"github.com/spf13/cobra"
)

// hashFileCmd represents the hashFile command
var hashFileCmd = &cobra.Command{
	Use:   "hash-file",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		filePath := args[0]
		fileType, _ := cmd.Flags().GetString("write")
		utils.Cmd_hash_object(fileType, filePath)
	},
}

func init() {
	rootCmd.AddCommand(hashFileCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// hashFileCmd.PersistentFlags().String("foo", "f", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// hashFileCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	hashFileCmd.Flags().StringP("write", "w", "blob", "Writes the content of the file and hashes it.")
}
