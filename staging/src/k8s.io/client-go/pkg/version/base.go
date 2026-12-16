package version

var (
	gitMajor = "1"
	gitMinor = "38"
	gitVersion   = "v1.38.0-k3s1"
	gitCommit    = "67fd0a85c6faec35f6d4ccafe8ed3d88fb9b8186"
	gitTreeState = "clean"
	buildDate = "2026-12-16T19:08:07Z"
)

const (
	// DefaultKubeBinaryVersion is the hard coded k8 binary version based on the latest K8s release.
	// It is supposed to be consistent with gitMajor and gitMinor, except for local tests, where gitMajor and gitMinor are "".
	// Should update for each minor release!
	DefaultKubeBinaryVersion = "1.38"
)
