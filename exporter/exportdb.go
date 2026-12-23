package main

import (
	"fmt"
	"os"

	"github.com/kevung/blunderdb/pkg/blunderdb/domain"
)

// exportCollectionDB writes the named collections, with their positions, analyses and comments,
// to a new blunderDB file. Matches are left out, so no player name goes with them.
func exportCollectionDB(dbPath, out string, names []string) error {
	if _, err := os.Stat(out); err == nil {
		return fmt.Errorf("%s already exists", out)
	}
	db, cleanup, err := openCopy(dbPath)
	if err != nil {
		return err
	}
	defer cleanup()
	collections, err := selectCollections(db, names)
	if err != nil {
		return err
	}
	ids := make([]int64, len(collections))
	for i, c := range collections {
		ids[i] = c.ID
	}
	report, err := db.ExportDatabase(domain.ExportOptions{
		ExportPath:                 out,
		CollectionIDs:              ids,
		IncludeCollections:         true,
		IncludeCollectionPositions: true,
		IncludeAnalysis:            true,
		IncludeComments:            true,
	})
	if err != nil {
		return err
	}
	fmt.Printf("wrote %s: %+v\n", out, report)
	return nil
}
