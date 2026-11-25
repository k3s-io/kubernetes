package version

var (
	gitMajor = "1"
	gitMinor = "36"
	gitVersion   = "v1.36.7-k3s1"
	gitCommit    = "6d8d5b3cc47f0cdf823eeda813992f2a4a504cd6"
	gitTreeState = "clean"
	buildDate = "2026-11-25T16:09:50Z"
)

const (
	// DefaultKubeBinaryVersion is the hard coded k8 binary version based on the latest K8s release.
	// It is supposed to be consistent with gitMajor and gitMinor, except for local tests, where gitMajor and gitMinor are "".
	// Should update for each minor release!
	DefaultKubeBinaryVersion = "1.36"
)
