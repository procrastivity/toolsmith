// Package skeleton prints a single shipped skeleton file without rendering it.
package skeleton

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"

	"github.com/spf13/cobra"

	"github.com/procrastivity/toolsmith/internal/asset"
	"github.com/procrastivity/toolsmith/internal/cliflags"
	"github.com/procrastivity/toolsmith/internal/iostreams"
	"github.com/procrastivity/toolsmith/internal/surface"
	"github.com/procrastivity/toolsmith/internal/toolsmitherr"
)

// Command constructs the toolsmith skeleton verb.
func Command(streams *iostreams.Streams) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "skeleton <_skeleton/path>",
		Short:   "print one shipped skeleton file verbatim, without overrides or name substitution",
		Example: "  toolsmith skeleton _skeleton/Makefile",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			missing := toolsmitherr.New("not-found.skeleton", fmt.Sprintf("no skeleton file named %q; use an exact _skeleton/ path from 'toolsmith manifest --json'", name))
			if !strings.HasPrefix(name, "_skeleton/") || !fs.ValidPath(name) {
				return missing
			}

			// Like manifest, select the whole shipped tree. A partial install
			// must not fill gaps with files from the embedded skeleton.
			tree, source, err := asset.DefaultTree(".")
			if err != nil {
				return err
			}
			// Match directory entries exactly even on case-insensitive disks.
			// As in manifest, never descend through a directory symlink.
			found := false
			err = fs.WalkDir(tree, ".", func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() && path != "." && !strings.HasPrefix(name, path+"/") {
					return fs.SkipDir
				}
				if path == name && d.Type().IsRegular() {
					found = true
					return fs.SkipAll
				}
				return nil
			})
			if err != nil {
				return err
			}
			if !found {
				return missing
			}
			data, err := fs.ReadFile(tree, name)
			if err != nil {
				return err
			}
			flags := cliflags.FromContext(cmd.Context())
			if flags.Verbose {
				if _, err := fmt.Fprintf(streams.Err, "skeleton: serving %s from %s\n", name, source); err != nil {
					return err
				}
			}
			if flags.JSON {
				return json.NewEncoder(streams.Out).Encode(struct {
					Path    string `json:"path"`
					Source  string `json:"source"`
					Content string `json:"content"`
				}{name, source.String(), string(data)})
			}
			_, err = streams.Out.Write(data)
			return err
		},
	}
	surface.Annotate(cmd, surface.Plumbing)
	return cmd
}
