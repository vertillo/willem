package audio

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
)

type CoverStore struct{ Dir string }

func (s CoverStore) Save(data []byte) (string, error) {
	if _, err := ValidateArtwork(data); err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	id := hex.EncodeToString(sum[:])
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(s.Dir, ".upload-")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), filepath.Join(s.Dir, id))
	}
	if err != nil {
		return "", err
	}
	return id, nil
}

func (s CoverStore) Artwork(id string) (Artwork, error) {
	decoded, err := hex.DecodeString(id)
	if err != nil || len(decoded) != sha256.Size {
		return Artwork{}, errors.New("invalid artwork ID")
	}
	file, err := os.Open(filepath.Join(s.Dir, id))
	if err != nil {
		return Artwork{}, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxArtworkBytes+1))
	if err != nil {
		return Artwork{}, err
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != id {
		return Artwork{}, errors.New("stored artwork does not match its ID")
	}
	return ValidateArtwork(data)
}
