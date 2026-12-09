package version

var (
	gitMajor = "1"
	gitMinor = "35"
	gitVersion   = "v1.35.12-k3s1"
	gitCommit    = "3dffa0c2473569a11e50c1cad5e708eb3ddd7338"
	gitTreeState = "clean"
	buildDate = "2026-12-09T14:08:52Z"
)

const (
	// DefaultKubeBinaryVersion is the hard coded k8 binary version based on the latest K8s release.
	// It is supposed to be consistent with gitMajor and gitMinor, except for local tests, where gitMajor and gitMinor are "".
	// Should update for each minor release!
	DefaultKubeBinaryVersion = "1.35"
)
