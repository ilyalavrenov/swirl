package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/ilyalavrenov/swirl/internal/gdi"
	"github.com/ilyalavrenov/swirl/internal/ipbin"
)

func writeGameName(gdiPath string) (string, error) {
	sheet, err := gdi.Parse(gdiPath)
	if err != nil {
		return "", err
	}

	// Only track 1 carries the IP.BIN bootstrap.
	i := slices.IndexFunc(sheet.Tracks, func(t gdi.Track) bool { return t.Number == 1 })
	if i < 0 {
		return "", fmt.Errorf("%s: no track 1 to read a name from", gdiPath)
	}

	workingDir := filepath.Dir(gdiPath)

	name, err := ipbin.ProductName(filepath.Join(workingDir, sheet.Tracks[i].Filename))
	if err != nil {
		return "", err
	}

	if err := writeNameFile(filepath.Join(workingDir, "name.txt"), name); err != nil {
		return "", err
	}

	return name, nil
}

func writeNameFile(path, name string) error {
	out, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create name.txt: %w", err)
	}
	// Closed below so a failed flush is reported; this defer covers only the error paths.
	defer out.Close()

	if _, err := out.WriteString(name); err != nil {
		return fmt.Errorf("write name.txt: %w", err)
	}

	if err := out.Close(); err != nil {
		return fmt.Errorf("flush name.txt: %w", err)
	}

	return nil
}
