package version

var (
	gitMajor = "1"
	gitMinor = "36"
	gitVersion   = "v1.36.8-k3s1"
	gitCommit    = "f51d1f44e85333d3e1c90877267d1758aa909c63"
	gitTreeState = "clean"
	buildDate = "2026-12-09T14:10:46Z"
)

const (
	// DefaultKubeBinaryVersion is the hard coded k8 binary version based on the latest K8s release.
	// It is supposed to be consistent with gitMajor and gitMinor, except for local tests, where gitMajor and gitMinor are "".
	// Should update for each minor release!
	DefaultKubeBinaryVersion = "1.36"
)
