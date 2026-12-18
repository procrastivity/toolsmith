package scripts

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The Home Manager module lives in two places: the source flake
// (flake.nix) and the template of the generated binary flakes
// (contrib/binary-flake.nix.in). A generated branch carries only its
// flake.nix, flake.lock and README, so the template cannot import the
// module from a file. The two copies sit between the same markers and
// must stay equal.
func TestHomeModuleCopiesMatch(t *testing.T) {
	source := homeModuleBlock(t, filepath.Join("..", "flake.nix"))
	template := homeModuleBlock(t, filepath.Join("..", "contrib", "binary-flake.nix.in"))
	if source != template {
		t.Errorf("the home-module blocks differ; copy the block from flake.nix into contrib/binary-flake.nix.in\n--- flake.nix\n%s\n--- contrib/binary-flake.nix.in\n%s", source, template)
	}
	// bf_render (contrib/lib/binary-flake.sh) fills each @NAME@ token of the
	// template and refuses one that it did not fill, so the module text must
	// hold no such token.
	if tok := regexp.MustCompile(`@[A-Z_0-9]*@`).FindString(source); tok != "" {
		t.Errorf("the home-module block holds %q, which bf_render reads as a placeholder", tok)
	}
}

func homeModuleBlock(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const begin, end = "# BEGIN home-module\n", "# END home-module\n"
	text := string(b)
	if strings.Count(text, begin) != 1 || strings.Count(text, end) != 1 {
		t.Fatalf("%s: want exactly one %q ... %q block", path, strings.TrimSpace(begin), strings.TrimSpace(end))
	}
	i := strings.Index(text, begin)
	j := strings.Index(text, end)
	if j < i {
		t.Fatalf("%s: %q comes before %q", path, strings.TrimSpace(end), strings.TrimSpace(begin))
	}
	return text[i : j+len(end)]
}
