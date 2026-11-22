package library

import "time"

type Tags = map[string][]string

type Roots struct {
	Inbox, Library, Data string
}

type Track struct {
	ID           string     `json:"id"`
	Root         string     `json:"root"`
	RelativePath string     `json:"relativePath"`
	Revision     int64      `json:"revision"`
	Format       string     `json:"format"`
	Tags         Tags       `json:"tags"`
	DurationMS   int64      `json:"durationMs"`
	CoverID      string     `json:"coverId,omitempty"`
	Status       string     `json:"status"`
	StatusReason string     `json:"statusReason,omitempty"`
	Writable     bool       `json:"writable"`
	ArrivedAt    time.Time  `json:"arrivedAt"`
	FinalizedAt  *time.Time `json:"finalizedAt,omitempty"`
	ProbeError   string     `json:"probeError,omitempty"`
	Stamp        FileStamp  `json:"-"`
	FileDigest   string     `json:"-"`
}

type FileStamp struct {
	Size, ModifiedNS int64
	Device, Inode    uint64
}
