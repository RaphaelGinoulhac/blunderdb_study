// Command quizexport turns blunderDB collections into the quiz file the web app reads.
package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/kevung/blunderdb/pkg/blunderdb/database"
)

// idSpace keeps position ids from different databases apart: friend number n starts at n*idSpace.
const idSpace = 1_000_000_000

type quizFile struct {
	Collections []quizCollection    `json:"collections"`
	Questions   map[int64]*question `json:"questions"`
}

type quizCollection struct {
	Name        string  `json:"name"`
	QuestionIDs []int64 `json:"questionIds"`
}

type nameList []string

func (n *nameList) String() string     { return strings.Join(*n, ", ") }
func (n *nameList) Set(s string) error { *n = append(*n, s); return nil }

func main() {
	log.SetFlags(0)
	var names, friends nameList
	dbPath := flag.String("db", "", "blunderDB file (.db)")
	out := flag.String("out", "quiz.json", "quiz file to write")
	exportDB := flag.String("export-db", "", "write the collections to a new blunderDB file instead")
	flag.Var(&names, "collection", "collection to export (repeat for several)")
	flag.Var(&friends, "friend", "another player's .db, shown as one collection named after the file (repeat for several)")
	flag.Parse()

	if *exportDB != "" {
		if err := exportCollectionDB(*dbPath, *exportDB, names); err != nil {
			log.Fatal("Error: ", err)
		}
		return
	}
	if err := run(*dbPath, *out, names, friends); err != nil {
		log.Fatal("Error: ", err)
	}
}

func run(dbPath, out string, names, friends []string) error {
	if dbPath == "" {
		return errors.New("--db is required")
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
	quiz := &quizFile{Questions: map[int64]*question{}}
	for _, c := range collections {
		if err := addCollection(quiz, db, c.Name, []database.Collection{c}, 0); err != nil {
			return err
		}
	}
	for i, path := range friends {
		if err := addFriend(quiz, path, int64(i+1)*idSpace); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	if len(quiz.Questions) == 0 {
		return errors.New("no usable position in these collections, nothing written")
	}
	data, err := json.Marshal(quiz)
	if err != nil {
		return err
	}
	return os.WriteFile(out, data, 0o644)
}

// openCopy opens a temporary copy, because opening a file in blunderDB can upgrade it for good.
// VACUUM INTO also picks up changes that a running blunderDB has not merged into the file yet.
func openCopy(path string) (*database.Database, func(), error) {
	if _, err := os.Stat(path); err != nil {
		return nil, nil, err
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, nil, err
	}
	dir, err := os.MkdirTemp("", "quizexport-")
	if err != nil {
		return nil, nil, err
	}
	removeDir := func() { os.RemoveAll(dir) }
	copyPath := filepath.Join(dir, "copy.db")

	source := url.URL{Scheme: "file", Path: absPath, RawQuery: "mode=ro"}
	src, err := sql.Open("sqlite", source.String())
	if err != nil {
		removeDir()
		return nil, nil, err
	}
	defer src.Close()
	if _, err := src.Exec("VACUUM INTO ?", copyPath); err != nil {
		removeDir()
		return nil, nil, fmt.Errorf("copying %s: %w", path, err)
	}

	db := database.NewDatabase()
	if err := db.OpenDatabase(copyPath); err != nil {
		removeDir()
		return nil, nil, fmt.Errorf("opening the copy of %s: %w", path, err)
	}
	return db, func() { db.Close(); removeDir() }, nil
}

func selectCollections(db *database.Database, names []string) ([]database.Collection, error) {
	all, err := db.GetAllCollections()
	if err != nil {
		return nil, err
	}
	byName := map[string]database.Collection{}
	available := "Available collections:"
	for _, c := range all {
		byName[c.Name] = c
		available += "\n  " + c.Name
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("name at least one --collection. %s", available)
	}

	var selected []database.Collection
	for _, name := range names {
		c, found := byName[name]
		if !found {
			return nil, fmt.Errorf("no collection named %q. %s", name, available)
		}
		selected = append(selected, c)
	}
	return selected, nil
}

// addFriend adds every collection of another player's database as one collection, named after
// the file. Like in the main database, player 1 is taken to be the owner of the file.
func addFriend(quiz *quizFile, path string, idOffset int64) error {
	label := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	for _, c := range quiz.Collections {
		if c.Name == label {
			return fmt.Errorf("there is already a collection called %q, rename the file", label)
		}
	}
	db, cleanup, err := openCopy(path)
	if err != nil {
		return err
	}
	defer cleanup()

	collections, err := db.GetAllCollections()
	if err != nil {
		return err
	}
	if len(collections) == 0 {
		return errors.New("it has no collection, run ./make-blunders.sh on it first")
	}
	for _, c := range collections {
		fmt.Printf("%s: taking their collection %q\n", label, c.Name)
	}
	return addCollection(quiz, db, label, collections, idOffset)
}

// addCollection adds one quiz collection made of the positions of the given blunderDB collections.
func addCollection(quiz *quizFile, db *database.Database, label string, collections []database.Collection, idOffset int64) error {
	players, err := loadDeciders(db)
	if err != nil {
		return err
	}
	seen := map[int64]bool{}
	ids := []int64{}
	for _, c := range collections {
		positions, err := db.GetCollectionPositions(c.ID)
		if err != nil {
			return fmt.Errorf("reading %q: %w", c.Name, err)
		}
		for _, pos := range positions {
			if seen[pos.ID] {
				continue
			}
			seen[pos.ID] = true
			q, err := loadQuestion(db, pos, players)
			if err != nil {
				fmt.Printf("  skipped position %d in %q: %v\n", pos.ID, label, err)
				continue
			}
			id := idOffset + pos.ID
			quiz.Questions[id] = q
			ids = append(ids, id)
		}
	}
	fmt.Printf("%s: %d of %d positions\n", label, len(ids), len(seen))
	if len(ids) > 0 {
		quiz.Collections = append(quiz.Collections, quizCollection{Name: label, QuestionIDs: ids})
	}
	return nil
}

func loadQuestion(db *database.Database, pos database.Position, players map[int64][]int32) (*question, error) {
	analysis, err := db.LoadAnalysis(pos.ID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && analysis == nil) {
		return nil, errNoAnalysis
	}
	if err != nil {
		return nil, err
	}
	q, err := newQuestion(pos, analysis)
	if err != nil {
		return nil, err
	}
	q.Decider = deciderFor(players[pos.ID])
	q.Comment, err = loadComments(db, pos.ID)
	return q, err
}

// loadComments joins every comment of a position, oldest first. blunderDB's LoadComment
// returns only the oldest one.
func loadComments(db *database.Database, positionID int64) (string, error) {
	entries, err := db.GetCommentsByPosition(positionID) // newest first
	if err != nil {
		return "", err
	}
	texts := make([]string, len(entries))
	for i, entry := range entries {
		texts[len(entries)-1-i] = entry.Text
	}
	return strings.Join(texts, "\n\n"), nil
}
