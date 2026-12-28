package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/soda92/feishu-mcp/internal/config"
	"github.com/soda92/feishu-mcp/internal/httpapi"
	"github.com/soda92/feishu-mcp/internal/inbox"
	"github.com/soda92/feishu-mcp/internal/larkcli"
	mcpserver "github.com/soda92/feishu-mcp/internal/mcp"
	"github.com/soda92/feishu-mcp/internal/state"
)

func buildService() (*inbox.Service, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	store, err := state.Open(cfg.StateDB)
	if err != nil {
		return nil, err
	}
	return inbox.New(cfg, larkcli.New(cfg), store), nil
}

func printJSON(v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

func main() {
	var noWeb bool
	root := &cobra.Command{
		Use:           "feishu-mcp",
		Short:         "Feishu MCP server backed by lark-cli",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return serve(noWeb)
		},
	}
	root.Flags().BoolVar(&noWeb, "no-web", false, "do not auto-start the local web dashboard")

	checkCmd := &cobra.Command{
		Use:   "check",
		Short: "Check config, lark-cli bot identity and local state DB",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, err := buildService()
			if err != nil {
				return err
			}
			defer svc.Store.Close()
			out, err := svc.Status(cmd.Context())
			if err != nil {
				return err
			}
			if err := printJSON(out); err != nil {
				return err
			}
			raw, _ := out["lark_cli"].(map[string]any)
			if raw != nil && raw["available"] == false {
				return fmt.Errorf("lark-cli 检查失败: %v", raw["message"])
			}
			return nil
		},
	}

	var syncChat, syncSince string
	var syncLimit, syncPageLimit int
	syncCmd := &cobra.Command{
		Use:   "sync",
		Short: "Fetch recent @bot mentions into the local inbox",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, err := buildService()
			if err != nil {
				return err
			}
			defer svc.Store.Close()
			out, err := svc.SyncMentions(cmd.Context(), inbox.SyncInput{
				ChatID: syncChat, Since: syncSince, Limit: syncLimit, PageLimit: syncPageLimit,
			})
			if err != nil {
				return err
			}
			return printJSON(out)
		},
	}
	syncCmd.Flags().StringVar(&syncChat, "chat-id", "", "chat id (default: all whitelisted chats)")
	syncCmd.Flags().StringVar(&syncSince, "since", "", "override start time (RFC3339)")
	syncCmd.Flags().IntVar(&syncLimit, "limit", 50, "max new items returned")
	syncCmd.Flags().IntVar(&syncPageLimit, "page-limit", 3, "max search pages")

	var listChat, listStatus, listOrder string
	var listUnread bool
	var listLimit int
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List mentions from the local inbox",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, err := buildService()
			if err != nil {
				return err
			}
			defer svc.Store.Close()
			out, err := svc.ListMentions(cmd.Context(), inbox.ListInput{
				ChatID: listChat, UnreadOnly: listUnread, Status: listStatus,
				Limit: listLimit, OrderAsc: listOrder == "asc",
			})
			if err != nil {
				return err
			}
			return printJSON(out)
		},
	}
	listCmd.Flags().StringVar(&listChat, "chat-id", "", "filter by chat id")
	listCmd.Flags().BoolVar(&listUnread, "unread", true, "only unread mentions")
	listCmd.Flags().StringVar(&listStatus, "status", "", "status filter when --unread=false")
	listCmd.Flags().IntVar(&listLimit, "limit", 20, "max items")
	listCmd.Flags().StringVar(&listOrder, "order", "desc", "desc or asc")

	var webAddr, webDir string
	webCmd := &cobra.Command{
		Use:   "web",
		Short: "Serve local inbox HTTP API (and built Svelte dashboard if present)",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, err := buildService()
			if err != nil {
				return err
			}
			defer svc.Store.Close()
			router := httpapi.NewRouter(svc, webDir)
			fmt.Fprintf(os.Stderr, "feishu-mcp web listening on http://%s\n", webAddr)
			return router.Run(webAddr)
		},
	}
	webCmd.Flags().StringVar(&webAddr, "addr", "127.0.0.1:17890", "listen address")
	webCmd.Flags().StringVar(&webDir, "web-dir", "", "override Svelte dashboard directory (default: embedded build)")

	root.AddCommand(checkCmd, syncCmd, listCmd, webCmd)
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func serve(noWeb bool) error {
	svc, err := buildService()
	if err != nil {
		return err
	}
	defer svc.Store.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if svc.Cfg.WebAutoStart && !noWeb {
		httpapi.StartBackground(ctx, svc, svc.Cfg.WebAddr, "", func(format string, args ...any) {
			fmt.Fprintf(os.Stderr, format+"\n", args...)
		})
	}
	server := mcpserver.NewServer(svc)
	return server.Run(ctx, &mcp.StdioTransport{})
}
