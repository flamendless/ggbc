package version

var (
	Commit = "unknown"
	Tag    = ""
)

func String() string {
	if Tag != "" {
		return Tag
	}
	if len(Commit) > 8 {
		return Commit[:8]
	}
	return Commit
}
