// Command mcpsmoke is a one-off MCP client smoke test against the running
// icons HTTP server. It is a dev tool, not part of the app.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	url := flag.String("url", "http://127.0.0.1:9393/mcp", "streamable HTTP endpoint")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	transport := &mcp.StreamableClientTransport{Endpoint: *url}
	client := mcp.NewClient(&mcp.Implementation{Name: "smoke", Version: "0"}, nil)
	sess, err := client.Connect(ctx, transport, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "connect:", err)
		os.Exit(1)
	}
	defer sess.Close()

	tools, err := sess.ListTools(ctx, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "list tools:", err)
		os.Exit(1)
	}
	for _, t := range tools.Tools {
		fmt.Println("tool:", t.Name)
	}

	call := func(name string, args map[string]any, out any) {
		res, err := sess.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			fmt.Fprintln(os.Stderr, name+":", err)
			os.Exit(1)
		}
		if res.IsError {
			fmt.Fprintln(os.Stderr, name+": tool error:", res.Content)
			os.Exit(1)
		}
		raw, _ := json.Marshal(res.StructuredContent)
		if err := json.Unmarshal(raw, out); err != nil {
			fmt.Fprintln(os.Stderr, name+": unmarshal:", err)
			os.Exit(1)
		}
	}

	var sr struct {
		Total int `json:"total"`
		Icons []struct {
			Set  string `json:"set"`
			Name string `json:"name"`
		} `json:"icons"`
	}
	call("search_icons", map[string]any{"query": "beer"}, &sr)
	fmt.Printf("search beer: total=%d first=%s/%s\n", sr.Total, sr.Icons[0].Set, sr.Icons[0].Name)

	var gr struct {
		SVG string `json:"svg"`
	}
	call("get_icon_svg", map[string]any{"set": "go", "name": "GoZap", "color": "#FF5722"}, &gr)
	fmt.Printf("svg: %.60s... len=%d\n", gr.SVG, len(gr.SVG))

	var pr struct {
		Path      string `json:"path"`
		PNGBase64 string `json:"pngBase64"`
		Size      int    `json:"size"`
	}
	call("export_icon_png", map[string]any{"set": "go", "name": "GoZap", "size": 64}, &pr)
	fmt.Printf("png: size=%d base64len=%d\n", pr.Size, len(pr.PNGBase64))

	// Export to a directory via the path parameter: file must exist on disk.
	outDir, err := os.MkdirTemp("", "mcpsmoke-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "tempdir:", err)
		os.Exit(1)
	}
	defer os.RemoveAll(outDir)
	call("export_icon_png", map[string]any{"set": "go", "name": "GoZap", "size": 64, "path": outDir}, &pr)
	fi, err := os.Stat(pr.Path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "export file:", err)
		os.Exit(1)
	}
	fmt.Printf("png file: %s size=%d bytes=%d\n", pr.Path, pr.Size, fi.Size())

	// Iconify-sourced set: search within it and rasterize one icon.
	var sir struct {
		Total int `json:"total"`
		Icons []struct {
			Set  string `json:"set"`
			Name string `json:"name"`
		} `json:"icons"`
	}
	call("search_icons", map[string]any{"query": "home", "set": "solar"}, &sir)
	fmt.Printf("search solar home: total=%d first=%s/%s\n", sir.Total, sir.Icons[0].Set, sir.Icons[0].Name)
	call("export_icon_png", map[string]any{"set": "solar", "name": sir.Icons[0].Name, "size": 64}, &pr)
	fmt.Printf("png solar: size=%d base64len=%d\n", pr.Size, len(pr.PNGBase64))

	// Export to an explicit file path with a missing parent directory.
	explicit := filepath.Join(outDir, "nested", "beer.png")
	call("export_icon_png", map[string]any{"set": "fa6", "name": "FaBeer", "path": explicit}, &pr)
	if _, err := os.Stat(explicit); err != nil {
		fmt.Fprintln(os.Stderr, "export explicit:", err)
		os.Exit(1)
	}
	fmt.Printf("png file: %s size=%d\n", pr.Path, pr.Size)

	var ls struct {
		Version string `json:"version"`
		Total   int    `json:"total"`
		Sets    []struct {
			ID     string `json:"id"`
			Source string `json:"source"`
		} `json:"sets"`
	}
	call("list_sets", map[string]any{}, &ls)
	iconifySets := 0
	for _, s := range ls.Sets {
		if s.Source == "iconify" {
			iconifySets++
		}
	}
	fmt.Printf("sets: version=%s total=%d count=%d iconify=%d\n", ls.Version, ls.Total, len(ls.Sets), iconifySets)
	fmt.Println("SMOKE_OK")
}
