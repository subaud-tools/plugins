package plugins

import (
	"path/filepath"
	"testing"

	"github.com/subaud-tools/tools-common/claudeplugin"
)

// Each plugin is rendered by tools-common, not written by hand, from the list
// each tool's own release uses too (claudeplugin.Published): its manifest, the
// .mcp.json that runs `<tool> channel` for the tools, and the mod that
// runs `<tool> watch` and starts a turn with each event. creel has no page and
// no events, so its plugin has no mod (NoMod): the manifest and the .mcp.json
// only. Regenerate with CLAUDEPLUGIN_UPDATE=1 go test ./...
func TestPluginsAreCurrent(t *testing.T) {
	for _, s := range claudeplugin.Published() {
		t.Run(s.Name, func(t *testing.T) {
			claudeplugin.AssertCurrent(t, filepath.Join("plugins", s.Name), s)
		})
	}
}

// No plugin carries a skill: each tool's skill is embedded in its binary and
// installed with `<tool> skills install`, so the plugin holds no second copy.
func TestNoPluginCarriesASkill(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("plugins", "*", "skills"))
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dirs {
		t.Errorf("%s: a plugin carries no skill; the tool's `skills install` installs it", d)
	}
}
