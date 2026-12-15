package installer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"
)

// MarkerFile records a completed installation. It is deliberately small and
// file-based; the starter does not keep installer state in the database.
const MarkerFile = ".laratempl-starter.json"

// Marker is the installation marker's contents.
type Marker struct {
	Scaffold    string    `json:"scaffold"`
	UI          string    `json:"ui"`
	Modules     []string  `json:"modules"`
	InstalledAt time.Time `json:"installed_at"`
}

func readMarker(root string) (Marker, bool, error) {
	full, err := resolveInside(root, MarkerFile)
	if err != nil {
		return Marker{}, false, err
	}
	data, err := os.ReadFile(full)
	if errors.Is(err, fs.ErrNotExist) {
		return Marker{}, false, nil
	}
	if err != nil {
		return Marker{}, false, fmt.Errorf("read %s: %w", MarkerFile, err)
	}
	var marker Marker
	if err := json.Unmarshal(data, &marker); err != nil {
		return Marker{}, false, fmt.Errorf("parse %s: %w", MarkerFile, err)
	}
	return marker, true, nil
}

func writeMarker(root, scaffoldName, ui string, modules []string) ([]byte, error) {
	marker := Marker{
		Scaffold:    scaffoldName,
		UI:          ui,
		Modules:     modules,
		InstalledAt: time.Now().UTC().Truncate(time.Second),
	}
	data, err := json.MarshalIndent(marker, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
