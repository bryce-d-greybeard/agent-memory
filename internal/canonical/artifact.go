package canonical

import "errors"

var (
	ErrMissingArtifactID         = errors.New("artifact requires id")
	ErrMissingArtifactRecordID   = errors.New("artifact requires record id")
	ErrMissingArtifactMediaType  = errors.New("artifact requires media type")
	ErrMissingArtifactStorageRef = errors.New("artifact requires storage ref")
	ErrMissingArtifactHash       = errors.New("artifact requires content hash")
)

// Artifact captures canonical metadata for a media/blob attachment associated with a record.
type Artifact struct {
	ID          string
	RecordID    RecordID
	MediaType   string
	StorageRef  string
	ContentHash string
	Width       int
	Height      int
	SizeBytes   int64
	SourceName  string
}

func (a Artifact) Validate() error {
	if a.ID == "" {
		return ErrMissingArtifactID
	}
	if a.RecordID == "" {
		return ErrMissingArtifactRecordID
	}
	if a.MediaType == "" {
		return ErrMissingArtifactMediaType
	}
	if a.StorageRef == "" {
		return ErrMissingArtifactStorageRef
	}
	if a.ContentHash == "" {
		return ErrMissingArtifactHash
	}
	return nil
}
