package cmd

import (
	"fmt"
	"os"

	"github.com/ikphilip/drupal-to-md/config"
	client "github.com/ikphilip/drupal-to-md/drupal"
	"github.com/ikphilip/drupal-to-md/transform"
	"github.com/ikphilip/drupal-to-md/writer"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "drupal-export",
	Short: "Export Drupal content to Markdown files",
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.Config{
			SiteURL:      siteURL,
			ContentType:  contentType,
			OutputDir:    outputDir,
			Username:     username,
			Password:     password,
			OutputFormat: outputFormat,
		}
		c := client.New(cfg)
		var nextURL *string

		for {
			data, err := c.Fetch(nextURL)
			if err != nil {
				fmt.Fprintln(os.Stderr, "fetch error:", err)
				os.Exit(1)
			}

			response, err := transform.Parse(data)

			if err != nil {
				fmt.Fprintln(os.Stderr, "parse error:", err)
				os.Exit(1)
			}

			fmt.Printf("Parsed %d nodes\n", len(response.Data))
			var t transform.Transformer
			if outputFormat == "json" {
				t = transform.JSONTransformer{}
			} else {
				t = transform.MarkdownTransformer{}
			}

			for _, node := range response.Data {
				md, err := t.Transform(node)
				if err != nil {
					fmt.Fprintln(os.Stderr, "transform error:", err)
					os.Exit(1)
				}

				err = writer.Write(cfg.OutputDir, cfg.ContentType, cfg.OutputFormat, node.Attributes.Title, md)
				if err != nil {
					fmt.Fprintln(os.Stderr, "write error:", err)
					os.Exit(1)
				}
			}

			// If there is more content then retrieve it.
			if response.Links.Next != nil {
				nextURL = &response.Links.Next.Href
			} else {
				break
			}
		}
	},
}

func Loop(cfg config.Config, data []transform.Node) {

}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var (
	siteURL      string
	contentType  string
	outputDir    string
	username     string
	password     string
	outputFormat string
)

func init() {
	rootCmd.Flags().StringVar(&siteURL, "url", "", "Drupal base URL (required)")
	rootCmd.Flags().StringVar(&contentType, "type", "", "The content type to export, e.g. article")
	rootCmd.Flags().StringVar(&outputDir, "out", "./content", "Output directory")
	rootCmd.Flags().StringVar(&username, "user", "", "Basic auth username")
	rootCmd.Flags().StringVar(&password, "pass", "", "Basic auth password")
	rootCmd.Flags().StringVar(&outputFormat, "outputFormat", "markdown", "Output format")

	rootCmd.MarkFlagRequired("url")
	rootCmd.MarkFlagRequired("type")
}
