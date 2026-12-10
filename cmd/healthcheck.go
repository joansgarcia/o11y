package cmd

import (
	"fmt"
	"net/http"
	"time"

	"github.com/spf13/cobra"
)

const healthcheckTimeout = 5 * time.Second

func newHealthcheck() *cobra.Command {
	var addr string

	healthcheck := &cobra.Command{
		Use:   "healthcheck",
		Short: "Check that the server on --http is healthy: exit 0 if it is, 1 if not",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			req, err := http.NewRequestWithContext(cmd.Context(), http.MethodGet, "http://"+addr+"/api/health", nil)
			if err != nil {
				return err
			}
			client := &http.Client{Timeout: healthcheckTimeout}
			res, err := client.Do(req)
			if err != nil {
				return err
			}
			defer func() { _ = res.Body.Close() }()

			if res.StatusCode != http.StatusOK {
				return fmt.Errorf("server on %s is unhealthy: %s", addr, res.Status)
			}
			return nil
		},
	}

	healthcheck.Flags().StringVar(&addr, "http", defaultAddr, "TCP address the server listens on")

	return healthcheck
}
