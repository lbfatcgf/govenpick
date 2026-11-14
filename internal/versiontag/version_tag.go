package versiontag

type VersionTagElement struct {
	Version string        `json:"version"`
	Stable  bool          `json:"stable"`
	Files   []VersionInfo `json:"files"`
}

type VersionInfo struct {
	Filename string `json:"filename"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Version  string `json:"version"`
	Sha256   string `json:"sha256"`
	Size     int64  `json:"size"`
	Kind     string `json:"kind"`
}
