package vite

import (
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"os"
	"strings"
)

type ManifestEntry struct {
	File           string   `json:"file"`
	Src            string   `json:"src"`
	IsEntry        bool     `json:"isEntry"`
	CSS            []string `json:"css"`
	Imports        []string `json:"imports"`
	DynamicImports []string `json:"dynamicImports"`
}

type ViteAssets struct {
	manifest    map[string]ManifestEntry
	development bool
	devServer   string
	base        string
}

func New(development bool, manifestPath string) (*ViteAssets, error) {
	v := &ViteAssets{
		development: development,
		devServer:   "http://localhost:5173",
		base:        "/static/",
	}

	if development {
		return v, nil
	}

	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("read vite manifest: %w", err)
	}

	if err := json.Unmarshal(data, &v.manifest); err != nil {
		return nil, fmt.Errorf("decode vite manifest: %w", err)
	}

	if !development && len(v.manifest) == 0 {
		return nil, fmt.Errorf("vite manifest is empty")
	}

	return v, nil
}

// This method is complicated because it recursively searches through
// the manifest file in order to preload chunks mimicking what vite does
// when it creates an html index file. The go app creates the entry file though.
func (v *ViteAssets) Entry(name string) (template.HTML, error) {
	if v.development {
		return assetTag(v.devServer + v.base + name), nil
	}

	entry, ok := v.manifest[name]
	if !ok {
		return "", fmt.Errorf("vite entry not found: %s", name)
	}

	if strings.HasSuffix(entry.File, ".css") {
		return assetTag(v.base + entry.File), nil
	}

	var output strings.Builder
	visited := make(map[string]bool)
	stylesheets := make(map[string]bool)
	preloads := make(map[string]bool)

	var collect func(string) error

	collect = func(key string) error {
		if visited[key] {
			return nil
		}

		visited[key] = true

		chunk, ok := v.manifest[key]
		if !ok {
			return fmt.Errorf("vite chunk not found: %s", key)
		}

		for _, css := range chunk.CSS {
			if stylesheets[css] {
				continue
			}

			stylesheets[css] = true

			fmt.Fprintf(
				&output,
				"<link rel=\"stylesheet\" href=\"%s\">\n",
				html.EscapeString(v.base+css),
			)
		}

		for _, key := range chunk.Imports {
			if err := collect(key); err != nil {
				return err
			}

			imported := v.manifest[key]

			if !preloads[imported.File] {
				preloads[imported.File] = true

				fmt.Fprintf(
					&output,
					"<link rel=\"modulepreload\" href=\"%s\">\n",
					html.EscapeString(v.base+imported.File),
				)
			}
		}

		return nil
	}

	if err := collect(name); err != nil {
		return "", err
	}

	output.WriteString(string(assetTag(v.base + entry.File)))

	return template.HTML(output.String()), nil
}

func (v *ViteAssets) Client() template.HTML {
	if !v.development {
		return ""
	}

	base := v.devServer + v.base

	// Enable React Refresh when introducing React islands.
	/*
		return template.HTML(fmt.Sprintf(`
			<script type="module">
				import RefreshRuntime from "%s@react-refresh";
				RefreshRuntime.injectIntoGlobalHook(window);
				window.$RefreshReg$ = () => {};
				window.$RefreshSig$ = () => (type) => type;
				window.__vite_plugin_react_preamble_installed__ = true;
			</script>
			<script type="module" src="%s@vite/client"></script>
		`, base, base))
	*/

	return assetTag(base + "@vite/client")
}

func assetTag(url string) template.HTML {
	escaped := html.EscapeString(url)

	if strings.HasSuffix(url, ".css") {
		return template.HTML(fmt.Sprintf(
			`<link rel="stylesheet" href="%s">`, escaped,
		))
	}

	return template.HTML(fmt.Sprintf(
		`<script type="module" src="%s"></script>`, escaped,
	))
}
