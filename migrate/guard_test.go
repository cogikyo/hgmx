package migrate_test

import (
	"slices"
	"strings"
	"testing"

	"gorm.io/gorm"

	"github.com/cogikyo/hgmx/migrate"
)

type thing struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);not null;unique"`
	Qty     int    `gorm:"not null;default:1"`
	OwnerID string
	Note    string
}

type thingNameNullable struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);unique"`
	Qty     int    `gorm:"not null;default:1"`
	OwnerID string
	Note    string
}

type thingNoteRequired struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);not null;unique"`
	Qty     int    `gorm:"not null;default:1"`
	OwnerID string
	Note    string `gorm:"not null;default:'-'"`
}

type thingNameShared struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);not null"`
	Qty     int    `gorm:"not null;default:1"`
	OwnerID string
	Note    string
}

type thingNameWide struct {
	ID      int64
	Name    string `gorm:"type:varchar(40);not null;unique"`
	Qty     int    `gorm:"not null;default:1"`
	OwnerID string
	Note    string
}

type thingQtyTwo struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);not null;unique"`
	Qty     int    `gorm:"not null;default:2"`
	OwnerID string
	Note    string
}

type thingExtraRequired struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);not null;unique"`
	Qty     int    `gorm:"not null;default:1"`
	OwnerID string
	Note    string
	Extra   string `gorm:"not null"`
}

type thingExtra struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);not null;unique"`
	Qty     int    `gorm:"not null;default:1"`
	OwnerID string
	Note    string
	Extra   string
}

type thingQtyPositive struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);not null;unique"`
	Qty     int    `gorm:"not null;default:1;check:qty > 0"`
	OwnerID string
	Note    string
}

type thingQtyAboveOne struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);not null;unique"`
	Qty     int    `gorm:"not null;default:1;check:qty > 1"`
	OwnerID string
	Note    string
}

type thingNoteUnique struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);not null;unique"`
	Qty     int    `gorm:"not null;default:1"`
	OwnerID string
	Note    string `gorm:"unique"`
}

type thingNoteUniqueIndex struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);not null;unique"`
	Qty     int    `gorm:"not null;default:1"`
	OwnerID string
	Note    string `gorm:"uniqueIndex"`
}

type thingNoteIndex struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);not null;unique"`
	Qty     int    `gorm:"not null;default:1"`
	OwnerID string
	Note    string `gorm:"index"`
}

type thingOwned struct {
	ID      int64
	Name    string `gorm:"type:varchar(20);not null;unique"`
	Qty     int    `gorm:"not null;default:1"`
	OwnerID string
	Owner   *owner `gorm:"constraint:OnDelete:CASCADE"`
	Note    string
}

func (thing) TableName() string                { return "things" }
func (thingNameNullable) TableName() string    { return "things" }
func (thingNoteRequired) TableName() string    { return "things" }
func (thingNameShared) TableName() string      { return "things" }
func (thingNameWide) TableName() string        { return "things" }
func (thingQtyTwo) TableName() string          { return "things" }
func (thingExtraRequired) TableName() string   { return "things" }
func (thingExtra) TableName() string           { return "things" }
func (thingQtyPositive) TableName() string     { return "things" }
func (thingQtyAboveOne) TableName() string     { return "things" }
func (thingNoteUnique) TableName() string      { return "things" }
func (thingNoteUniqueIndex) TableName() string { return "things" }
func (thingNoteIndex) TableName() string       { return "things" }
func (thingOwned) TableName() string           { return "things" }

type rich struct {
	ID      int64
	Name    string `gorm:"not null;unique"`
	Code    string `gorm:"uniqueIndex"`
	Qty     int    `gorm:"not null;default:1;check:qty > 0"`
	Tag     string `gorm:"index"`
	OwnerID string `gorm:"not null"`
	Owner   *owner `gorm:"constraint:OnDelete:CASCADE"`
}

const schemaCatalog = `
SELECT format('relation %s %s', c.relname, c.relkind)
FROM pg_class c
WHERE c.relnamespace = current_schema()::regnamespace
UNION ALL
SELECT format('column %s.%s %s%s%s', c.relname, a.attname, format_type(a.atttypid, a.atttypmod),
	CASE WHEN a.attnotnull THEN ' not null' ELSE '' END, ' default ' || pg_get_expr(d.adbin, d.adrelid))
FROM pg_attribute a
JOIN pg_class c ON c.oid = a.attrelid
LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
WHERE c.relnamespace = current_schema()::regnamespace AND c.relkind = 'r' AND a.attnum > 0 AND NOT a.attisdropped
UNION ALL
SELECT format('constraint %s.%s %s', c.relname, k.conname, pg_get_constraintdef(k.oid))
FROM pg_constraint k
JOIN pg_class c ON c.oid = k.conrelid
WHERE c.relnamespace = current_schema()::regnamespace
UNION ALL
SELECT format('index %s', pg_get_indexdef(i.indexrelid))
FROM pg_index i
JOIN pg_class c ON c.oid = i.indrelid
WHERE c.relnamespace = current_schema()::regnamespace
ORDER BY 1`

func schemaLines(t *testing.T, db *gorm.DB) []string {
	t.Helper()
	var lines []string
	if err := db.Raw(schemaCatalog).Scan(&lines).Error; err != nil {
		t.Fatal(err)
	}
	return lines
}

func TestGuard(t *testing.T) {
	site := func(pre string, models ...any) migrate.Schema {
		s := migrate.Schema{Name: "site", Models: models}
		if pre != "" {
			s.Init = files(map[string]string{"init/pre/fix.sql": pre})
		}
		return s
	}
	base := []migrate.Schema{site("", &owner{}, &thing{})}
	for _, tc := range []struct {
		name    string
		was     []migrate.Schema
		now     []migrate.Schema
		refused string
		has     string
	}{
		{
			name:    "not null dropped",
			was:     base,
			now:     []migrate.Schema{site("", &owner{}, &thingNameNullable{})},
			refused: "things: changes column name from character varying(20) NOT NULL to character varying(20)",
		},
		{
			name:    "not null added",
			was:     base,
			now:     []migrate.Schema{site("", &owner{}, &thingNoteRequired{})},
			refused: "things: changes column note from text to text NOT NULL DEFAULT '-'::text",
		},
		{
			name:    "default-named unique dropped",
			was:     base,
			now:     []migrate.Schema{site("", &owner{}, &thingNameShared{})},
			refused: "things: drops constraint things_name_key UNIQUE (name)",
		},
		{
			name:    "varchar widened",
			was:     base,
			now:     []migrate.Schema{site("", &owner{}, &thingNameWide{})},
			refused: "things: changes column name from character varying(20) NOT NULL to character varying(40) NOT NULL",
		},
		{
			name:    "default changed",
			was:     base,
			now:     []migrate.Schema{site("", &owner{}, &thingQtyTwo{})},
			refused: "things: changes column qty from bigint NOT NULL DEFAULT 1 to bigint NOT NULL DEFAULT 2",
		},
		{
			name:    "new not null column",
			was:     base,
			now:     []migrate.Schema{site("", &owner{}, &thingExtraRequired{})},
			refused: "things: adds column extra text NOT NULL",
		},
		{
			name:    "new check",
			was:     base,
			now:     []migrate.Schema{site("", &owner{}, &thingQtyPositive{})},
			refused: "things: adds constraint things_qty_check CHECK ((qty > 0))",
		},
		{
			name:    "new unique",
			was:     base,
			now:     []migrate.Schema{site("", &owner{}, &thingNoteUnique{})},
			refused: "things: adds constraint things_note_key UNIQUE (note)",
		},
		{
			name:    "new unique index",
			was:     base,
			now:     []migrate.Schema{site("", &owner{}, &thingNoteUniqueIndex{})},
			refused: "things: adds index things_note_idx CREATE UNIQUE INDEX things_note_idx ON public.things USING btree (note)",
		},
		{
			name:    "new foreign key",
			was:     base,
			now:     []migrate.Schema{site("", &owner{}, &thingOwned{})},
			refused: "things: adds constraint things_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES owners(id) ON DELETE CASCADE",
		},
		{
			name: "new table with every constraint kind",
			was:  base,
			now:  []migrate.Schema{site("", &owner{}, &thing{}, &rich{})},
			has:  "constraint riches.riches_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES owners(id) ON DELETE CASCADE",
		},
		{
			name: "new nullable column",
			was:  base,
			now:  []migrate.Schema{site("", &owner{}, &thingExtra{})},
			has:  "column things.extra text",
		},
		{
			name: "new plain index",
			was:  base,
			now:  []migrate.Schema{site("", &owner{}, &thingNoteIndex{})},
			has:  "index CREATE INDEX things_note_idx ON public.things USING btree (note)",
		},
		{
			name: "earlier post file alters an object",
			was:  []migrate.Schema{{Name: "auth", Models: []any{&owner{}}}},
			now: []migrate.Schema{
				{Name: "auth", Models: []any{&owner{}}, Init: files(map[string]string{
					"init/post/name.sql": `
						ALTER TABLE owners DROP CONSTRAINT IF EXISTS owners_name_check;
						ALTER TABLE owners ADD CONSTRAINT owners_name_check CHECK (name <> '');
					`,
				})},
				site("", &thing{}),
			},
			has: "constraint owners.owners_name_check CHECK ((name <> ''::text))",
		},
		{
			name: "raw table adopted by a matching model",
			now: []migrate.Schema{site(`CREATE TABLE IF NOT EXISTS things (
				id bigserial PRIMARY KEY,
				name varchar(20) NOT NULL CONSTRAINT things_name_key UNIQUE,
				qty bigint NOT NULL DEFAULT 1,
				owner_id text,
				note text
			)`, &owner{}, &thing{})},
			has: "constraint things.things_name_key UNIQUE (name)",
		},
		{
			name: "pre file replaces a check under the tag's name",
			was:  []migrate.Schema{site("", &owner{}, &thingQtyPositive{})},
			now: []migrate.Schema{site(`
				ALTER TABLE IF EXISTS things DROP CONSTRAINT IF EXISTS things_qty_check;
				ALTER TABLE IF EXISTS things ADD CONSTRAINT things_qty_check CHECK (qty > 1);
			`, &owner{}, &thingQtyAboveOne{})},
			has: "constraint things.things_qty_check CHECK ((qty > 1))",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := open(t)
			if tc.was != nil {
				if err := up(t, db, tc.was...); err != nil {
					t.Fatal(err)
				}
			}
			before := schemaLines(t, db)
			err := up(t, db, tc.now...)
			if tc.refused != "" {
				if err == nil || !strings.Contains(err.Error(), "schema site: ") || !strings.Contains(err.Error(), "init/pre") || !strings.Contains(err.Error(), "\n\t"+tc.refused) {
					t.Fatalf("up: err %v, want refusal %q", err, tc.refused)
				}
				if after := schemaLines(t, db); !slices.Equal(after, before) {
					t.Errorf("refused up changed the catalog\nbefore:\n%s\nafter:\n%s", strings.Join(before, "\n"), strings.Join(after, "\n"))
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := up(t, db, tc.now...); err != nil {
				t.Fatalf("rerun: %v", err)
			}
			if lines := schemaLines(t, db); !slices.Contains(lines, tc.has) {
				t.Errorf("catalog lacks %q:\n%s", tc.has, strings.Join(lines, "\n"))
			}
		})
	}
}
