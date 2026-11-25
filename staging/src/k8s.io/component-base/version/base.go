package version

var (
	gitMajor = "1"
	gitMinor = "35"
	gitVersion   = "v1.35.11-k3s1"
	gitCommit    = "82eee57c7b8557d9dfbae914ae2ad1f1b2178dee"
	gitTreeState = "clean"
	buildDate = "2026-11-25T16:07:51Z"
)

const (
	// DefaultKubeBinaryVersion is the hard coded k8 binary version based on the latest K8s release.
	// It is supposed to be consistent with gitMajor and gitMinor, except for local tests, where gitMajor and gitMinor are "".
	// Should update for each minor release!
	DefaultKubeBinaryVersion = "1.35"
)
