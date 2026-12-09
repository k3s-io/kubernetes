package version

var (
	gitMajor = "1"
	gitMinor = "37"
	gitVersion   = "v1.37.4-k3s1"
	gitCommit    = "bef4c5af2fbb711bc20bc81081297ddf24219340"
	gitTreeState = "clean"
	buildDate = "2026-12-09T14:12:36Z"
)

const (
	// DefaultKubeBinaryVersion is the hard coded k8 binary version based on the latest K8s release.
	// It is supposed to be consistent with gitMajor and gitMinor, except for local tests, where gitMajor and gitMinor are "".
	// Should update for each minor release!
	DefaultKubeBinaryVersion = "1.37"
)
