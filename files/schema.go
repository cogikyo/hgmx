package files

import (
	"embed"
	"time"

	"github.com/cogikyo/hgmx/migrate"
	"github.com/cogikyo/hgmx/pg"
)

//go:embed init
var sql embed.FS

// Schema registers the files tables; pass it to migrate.Run before site schemas.
var Schema = migrate.Schema{Name: "files", Models: []any{&File{}, &due{}}, Init: sql}

// File records one saved file; models link to it with an ordinary belongs-to field.
// Insert the File that Save or Upload returned, by itself or through the model that links to it.
// The insert fails with [pg.ErrForeignKey] if its bytes were not saved within the last day.
// Postgres refuses later changes to its ID, Type, Size and SHA256.
// Deleting the row also schedules its bytes for removal.
type File struct {
	ID      pg.ID
	Name    string    `gorm:"not null"` // Name is the uploader's file name, without a path or control characters.
	Type    string    `gorm:"not null"` // Type is detected from the bytes, not taken from the uploader.
	Size    int64     `gorm:"not null"`
	SHA256  []byte    `gorm:"column:sha256;not null"`
	Created time.Time `gorm:"not null"`
}

// TableName returns the table that foreign keys reference.
func (File) TableName() string { return "files" }

func (f File) key() string { return f.ID.String() + extension(f.Type) }

// due lists keys whose bytes a sweep removes: unclaimed uploads and deleted files.
type due struct {
	ID   pg.ID
	Type string    `gorm:"not null"`
	Due  time.Time `gorm:"not null;index;default:now() + interval '1 day'"`
}

func (due) TableName() string { return "files_due" }
