package compiler

import (
	"io"

	gitclient "github.com/go-git/go-git/v6/plumbing/client"

	"github.com/go-git/go-git/v6"

	"bgscan-builder/internal/netutil"
)

// CloneProject clones bgscan into destDir, reusing the shared HTTP client
// so the fetch benefits from the DNS fallback like every other download.
func CloneProject(destDir string) error {
	_, err := git.PlainClone(destDir, &git.CloneOptions{
		URL: "https://github.com/MohsenBg/bgscan.git",
		ClientOptions: []gitclient.Option{
			gitclient.WithHTTPClient(netutil.DefaultHTTPClient()),
		},
		Progress:          io.Discard,
		SingleBranch:      true,
		RecurseSubmodules: git.DefaultSubmoduleRecursionDepth,
		Depth:             1,
	})
	return err
}
