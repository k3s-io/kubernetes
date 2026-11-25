package version

var (
	gitMajor = "1"
	gitMinor = "37"
	gitVersion   = "v1.37.3-k3s1"
	gitCommit    = "ea4cbd2c182d5da56f78b3e49566a2ae298dc37a"
	gitTreeState = "clean"
	buildDate = "2026-11-25T16:13:47Z"
)

const (
	// DefaultKubeBinaryVersion is the hard coded k8 binary version based on the latest K8s release.
	// It is supposed to be consistent with gitMajor and gitMinor, except for local tests, where gitMajor and gitMinor are "".
	// Should update for each minor release!
	DefaultKubeBinaryVersion = "1.37"
)
