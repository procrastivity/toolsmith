// Package new implements the `toolsmith new [name]` verb. With a name it
// retains the fresh-target behavior ported from contrib/new-tool.sh,
// retired at cutover (Stage 7 of toolsmith-binary).
// engineering/implementation/binary-port-spec.md records the script's behavior — cite it, not
// the shell, for anything that isn't obvious from the code. It
// instantiates the shipped chassis skeleton as a new tool: create the
// repository and check git's identity in it (initGitRepo), copy the tree,
// rename the placeholder paths, rewrite the three placeholder spellings,
// restore the real module files, make the first commit (commitGit), and
// print the checklist of judgment steps the rename cannot do.
//
// The repository comes first, not last as in the oracle (port spec §4.2
// step 8), because only a check inside the new repository predicts whether
// its commit will succeed (initGitRepo). Parity retired at cutover
// (725e94e), so the order is free to change.
//
// With no name it writes into a mostly-bare current directory without
// changing Git state or replacing existing planning files.
//
// The verb's real output is the produced directory tree, not stdout — its
// only stdout is the trailing checklist (port spec §5.2, §9.2).
// golden_test.go's TestGoldenNew pins both: it diffs the produced tree
// against a model built from the shipped skeleton (compareTrees) and pins
// the checklist bytes against testdata/golden/new/.
package new

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/procrastivity/toolsmith/internal/cliflags"
	"github.com/procrastivity/toolsmith/internal/iostreams"
	"github.com/procrastivity/toolsmith/internal/surface"
)

// Command constructs the `toolsmith new [name]` verb. streams is the writer
// pair threaded in at construction (C2.1).
//
// Exit codes follow CONTRACT.md C2.4, not the oracle's flat 1 (port spec §1
// judgment call 3, §9.3): Cobra's own path exits 2 for a bad flag, a
// missing value, --dir without a name and a second positional argument; the
// existing-target guard exits 3 as a refusal; validation.* and
// not-found.* failures (a bad name, the placeholder name, git missing or
// unidentified) exit 1; internal.* failures (internal.instantiate,
// internal.skeleton-missing, internal.git-failed) exit 4, an unexpected
// break rather than something the caller did. The oracle's single exit
// code is an artifact of one die() helper with two happy-path callers, and
// reproducing it would mean suppressing Cobra's usage path to preserve an
// accident nobody observed. This divergence is recorded as D3 in
// engineering/implementation/binary-parity-divergences.md.
func Command(streams *iostreams.Streams) *cobra.Command {
	var (
		targetDir string
		module    string
		nameFlag  string
		noGit     bool
		forge     string
	)

	cmd := &cobra.Command{
		Use:   "new [name]",
		Short: "instantiate the chassis skeleton as a new tool",
		Long: "instantiate the chassis skeleton as a new tool.\n\n" +
			"Names use lowercase ASCII letters and digits in hyphen-separated segments, starting with a letter. The public name becomes the binary, module default, config and share directories, and harness name. Go and Nix identifiers omit hyphens; environment prefixes replace them with underscores (docker-extras → dockerextras, DOCKER_EXTRAS). With no positional name, instantiate in the current mostly-bare directory, using its basename or --name. Existing README.md, .gitignore and LICENSE are preserved; other skeleton path conflicts are refused. In-place mode does not change Git history or the index.\n\n" +
			"--forge gitlab targets a self-hosted GitLab: CI becomes .gitlab-ci.yml, and --module <host>/<group>[/<subgroup>]/<project> is required (the web URL is https://<module>). The default, github, is unchanged.",
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.RangeArgs(0, 1)(cmd, args); err != nil {
				return err
			}
			if len(args) == 0 && cmd.Flags().Changed("dir") {
				return fmt.Errorf("--dir requires a positional <name>; --name is only for in-place mode")
			}
			if len(args) != 0 && cmd.Flags().Changed("name") {
				return fmt.Errorf("--name cannot be combined with a positional <name>; use the positional name for a new target")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			// Forge rules come first: they read no filesystem state, and a
			// wrong --forge/--module pair should not wait on (or be masked
			// by) the target-directory checks.
			if err := validateForge(forge, module); err != nil {
				return err
			}
			var p params
			var err error
			if len(args) == 0 {
				p, err = validateInPlace(nameFlag, module)
			} else {
				p, err = validate(args[0], targetDir, module, noGit)
			}
			if err != nil {
				return err
			}
			p.forge = forge

			skel, err := skeletonTree(forge)
			if err != nil {
				return err
			}

			if skel.overrideShadowsForge {
				// Stderr, never stdout: stdout is the verb's own (C2.1).
				if _, err := fmt.Fprintf(streams.Err, "toolsmith: new: note: a _skeleton override is in use; copies of .github/, scripts/install.sh, contrib/release, contrib/publish-unstable and the two scripts tests in it are replaced by the shipped forge overlay; move them to %s/_forge/%s/ to customize them\n", "$XDG_CONFIG_HOME/toolsmith", forge); err != nil {
					return err
				}
			}

			// Render every file before the first write or `git init`, so a
			// file that fails to format leaves nothing on disk.
			files, err := renderTree(p, skel)
			if err != nil {
				return err
			}

			// gitStep runs one git phase and passes git's own output to
			// stderr (commitGit's comment says why not stdout).
			var gitOut bytes.Buffer
			gitStep := func(step func(params, *bytes.Buffer) error) error {
				stepErr := step(p, &gitOut)
				if _, err := streams.Err.Write(gitOut.Bytes()); err != nil {
					return err
				}
				gitOut.Reset()
				return stepErr
			}

			if p.doGit {
				if err := gitStep(initGitRepo); err != nil {
					return err
				}
			}

			if p.inPlace {
				if err := preflightInPlace(p, skel); err != nil {
					return err
				}
			}

			if err := instantiate(p, files); err != nil {
				return err
			}

			if p.doGit {
				if err := gitStep(commitGit); err != nil {
					return err
				}
			}

			// --json binds once at root, so every verb honors it rather
			// than silently ignoring it (C2.3). The JSON value replaces
			// the checklist, so stdout still carries one thing (C2.2).
			if cliflags.FromContext(cmd.Context()).JSON {
				b, err := json.Marshal(jsonResult{
					Name:   p.name,
					Dir:    p.targetDir,
					Module: p.module,
					Git:    p.doGit,
					Forge:  jsonForge(p.forge),
				})
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(streams.Out, string(b))
				return err
			}

			_, err = fmt.Fprint(streams.Out, checklist(p))
			return err
		},
	}

	// The oracle's --dir default is a sibling of the toolsmith repository.
	// A binary has no repository, so the default is resolved in
	// validate() instead of being spelled here, and the help text says
	// what it actually is. Recorded as D5 in
	// engineering/implementation/binary-parity-divergences.md.
	cmd.Flags().StringVar(&targetDir, "dir", "", "where to create the tool (default: ./<name>; omit <name> to use the current directory)")
	cmd.Flags().StringVar(&nameFlag, "name", "", "tool name for in-place mode (default: current directory basename; cannot combine with <name> or --dir)")
	cmd.Flags().StringVar(&module, "module", "", "Go module path (default: github.com/procrastivity/<name>; required with --forge gitlab, as <host>/<group>[/<subgroup>]/<project>)")
	cmd.Flags().StringVar(&forge, "forge", defaultForge, "forge the tool's CI, release and installer target: github or gitlab (gitlab needs a non-github.com --module; the repository web URL is https://<module>)")
	cmd.Flags().BoolVar(&noGit, "no-git", false, "skip git init and the first commit")

	surface.Annotate(cmd, surface.Plumbing)
	return cmd
}

// jsonResult is new's --json success payload (C2.3): the instantiated
// tool's name, its target directory exactly as the caller wrote it, its
// module path, and whether a git repository was created and committed
// (false with --no-git or in-place mode).
type jsonResult struct {
	Name   string `json:"name"`
	Dir    string `json:"dir"`
	Module string `json:"module"`
	Git    bool   `json:"git"`
	// Forge is set only for a non-default forge, so the default output
	// keeps the shape it had before --forge existed.
	Forge string `json:"forge,omitempty"`
}

// jsonForge is the forge the JSON payload reports: empty for the default.
func jsonForge(forge string) string {
	if forge == defaultForge {
		return ""
	}
	return forge
}

// checklist is the verb's entire stdout contract, byte for byte (port
// spec §4.2 step 9, transcribed in §5.2). Three values interpolate — the
// name, the target directory as the caller wrote it, and the module —
// and every other byte is literal, the blank line after the first line
// included.
func checklist(p params) string {
	result := fmt.Sprintf(`instantiated %s at %s (module %s)

Checklist — the judgment steps the rename cannot do:
  1. grep -rn 'TODO(%s)' — fill every marker: root Short, README,
     flake meta.description, the judgment and agent-guidance assets, the
     skill description.
  2. cd %s && CGO_ENABLED=0 go build ./... && go test ./...
     (should already pass; it did in the skeleton).
  3. make deps — tidy dependencies and pin flake.nix's vendorHash;
     repeat whenever dependencies change, and commit the updated files.
  4. make hooks — installs both pre-commit stages.
  5. Decide the verb surface; register verbs in internal/cli/root.go,
     one package each, every constructor ending in surface.Annotate.
  6. For a migration (not a fresh tool): run toolsmith doc
     playbook/migrate.md and follow it — port spec, parity gate, cutover.
  7. Run toolsmith check %s and clear any findings.
  8. Add the tool to toolsmith's TOOLS.md.
`, p.name, p.targetDir, p.module, p.name, p.targetDir, p.targetDir)
	if p.inPlace {
		result += "  9. Existing README.md, .gitignore and LICENSE were left untouched where present;\n" +
			"     reconcile them with the chassis. Review and commit the new files yourself.\n"
	}
	if p.forge == "gitlab" {
		result += gitlabChecklist(p)
	}
	return result
}

// gitlabChecklist is the one-time GitLab project setup the rename cannot do
// and CI cannot do for itself. It is a separate block, after the numbered
// steps, so the GitHub checklist stays byte-identical and the in-place note
// (step 9) keeps its place. Detail lives in the playbook, which the last
// line points to; this block only names the steps.
func gitlabChecklist(p params) string {
	return fmt.Sprintf(`
GitLab setup — once per project, in this order (toolsmith doc playbook/release-and-hygiene.md has detail):
  a. Runner: a Linux runner with the Docker executor (every job sets image:).
  b. Project: create it at its web URL (its path must equal the module),
     https://%[4]s.
     Run make deps and commit the updated files (the first nix-build needs
     a pinned vendorHash); the commit needs a git identity. Add the project as
     origin, and push main.
  c. Project visibility: public. Installs, promote-stable and
     publish-unstable fetch anonymously; a private project breaks both
     tracks. Check that CI/CD, Releases and Package registry are on.
  d. Protected refs: main is protected when the first push creates it
     (confirm it); protect tags v* and bin-v*, and branches unstable and
     stable (push: Maintainers, merge: no one, no force push).
     Release-tag pipelines then use the protected cache, which matters
     because .nix-cache sets require-sigs = false.
  e. Pipeline variables: if CI/CD settings set the minimum role for
     pipeline variables to "No one allowed" (the GitLab.com default for
     new namespaces since 17.7), set it to Maintainer; otherwise the
     schedule, manual runs and glab ci run --variables cannot set
     %[1]s_UNSTABLE.
  f. Token: create a project access token (role Maintainer, scopes
     write_repository and api). Save it as the CI/CD variable
     %[2]s_UNSTABLE_TOKEN, masked and protected.
  g. Schedule: add a pipeline schedule on main that sets %[3]s_UNSTABLE=1;
     it drives the unstable track. For manual runs, install glab and run
     glab auth login --hostname %[5]s once.
  h. First release: contrib/release v0.0.0, then watch
     https://%[4]s/-/pipelines.
`, p.upperName, p.upperName, p.upperName, p.module, strings.SplitN(p.module, "/", 2)[0])
}
