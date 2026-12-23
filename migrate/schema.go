package migrate

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"

	"github.com/pressly/goose/v3/lock"
	"gorm.io/gorm"

	"github.com/cogikyo/hgmx/cli"
	"github.com/cogikyo/hgmx/pg"
)

// Schema registers a package's target models, enums and optional init SQL.
type Schema struct {
	Name   string
	Enums  []Enum
	Models []any
	Init   fs.FS // Embed the init directory, or leave nil when no SQL is needed.
}

// Enum creates or extends an enum before model and init changes run.
// [github.com/cogikyo/hgmx/pg.Enum] implements Enum.
type Enum interface {
	Create(tx *gorm.DB) error
}

type script struct {
	file string
	sql  []byte
}

type phases struct{ pre, post []script }

// Run returns a migrate command for [cli.Dispatch] that runs [Up] on "up".
// It opens and closes a pool from PG* env via [pg.Open] and rejects other args.
func Run(schemas ...Schema) cli.Command {
	return func(ctx context.Context, args []string) (err error) {
		if len(args) > 0 && (args[0] == "down" || args[0] == "status") {
			return cli.Usage("migrate %s is unsupported: models and init files define the schema, and up applies them", args[0])
		}
		if len(args) != 1 || args[0] != "up" {
			return cli.Usage("usage: migrate up")
		}
		db, err := pg.Open(slog.Default())
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, pg.Close(context.WithoutCancel(ctx), db)) }()
		return Up(ctx, db, schemas, os.Stdout)
	}
}

// Up applies schemas to db in slice order; PGDATABASE must be set.
// One connection holds the migration lock across two transactions.
// The first commits all enums, which survive failure of the second.
// The second runs pre SQL, AutoMigrate and post SQL.
// On existing tables, AutoMigrate may only add nullable columns and non-unique indexes.
// Up refuses any other change and rolls the second back.
// Before any DDL, it refuses a table that two schemas register or that AutoMigrate would build from different types.
// It also refuses when a table differs from what its models define, since AutoMigrate skips some changes.
// Init files run on every up and must be idempotent and transactional.
func Up(ctx context.Context, db *gorm.DB, schemas []Schema, out io.Writer) (err error) {
	files := make([]phases, len(schemas))
	names := make(map[string]bool, len(schemas))
	for i, s := range schemas {
		if s.Name == "" {
			return fmt.Errorf("schema %d has no name", i+1)
		}
		if names[s.Name] {
			return fmt.Errorf("duplicate schema %q", s.Name)
		}
		names[s.Name] = true
		if files[i], err = read(s.Init); err != nil {
			return fmt.Errorf("schema %s: %w", s.Name, err)
		}
	}
	if os.Getenv("PGDATABASE") == "" {
		return errors.New("PGDATABASE is unset; refusing to migrate the default database")
	}
	kept, err := parse(db, schemas)
	if err != nil {
		return err
	}

	err = db.Session(&gorm.Session{Context: ctx, NewDB: true}).Connection(func(conn *gorm.DB) (err error) {
		// Share legacy Command's lock.
		if err := conn.Exec("SELECT pg_advisory_lock(?)", lock.DefaultLockID).Error; err != nil {
			return err
		}
		defer func() {
			unlock := conn.WithContext(context.WithoutCancel(ctx)).Exec("SELECT pg_advisory_unlock(?)", lock.DefaultLockID).Error
			err = errors.Join(err, unlock)
		}()

		err = conn.Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec("SET LOCAL lock_timeout = '5s'").Error; err != nil {
				return err
			}
			for _, s := range schemas {
				for _, e := range s.Enums {
					if err := e.Create(tx); err != nil {
						return fmt.Errorf("schema %s: enum: %w", s.Name, err)
					}
				}
			}
			return nil
		})
		if err != nil {
			return err
		}

		return conn.Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec("SET LOCAL lock_timeout = '5s'").Error; err != nil {
				return err
			}
			var xid string
			if err := tx.Raw("SELECT pg_current_xact_id()::text").Scan(&xid).Error; err != nil {
				return err
			}
			exec := func(s Schema, scripts []script) error {
				for _, f := range scripts {
					if _, err := tx.Statement.ConnPool.ExecContext(ctx, string(f.sql)); err != nil {
						return fmt.Errorf("schema %s: %s: %w", s.Name, f.file, err)
					}
					// Detect SQL that ended the transaction instead of trusting Exec.
					var now string
					if err := tx.Raw("SELECT pg_current_xact_id()::text").Scan(&now).Error; err != nil {
						return fmt.Errorf("schema %s: %s: %w", s.Name, f.file, err)
					}
					if now != xid {
						return fmt.Errorf("schema %s: %s ended the migration transaction; init files must not COMMIT or ROLLBACK", s.Name, f.file)
					}
				}
				return nil
			}
			for i, s := range schemas {
				if err := exec(s, files[i].pre); err != nil {
					return err
				}
				before, err := snapshot(tx)
				if err != nil {
					return fmt.Errorf("schema %s: catalog: %w", s.Name, err)
				}
				if err := tx.AutoMigrate(s.Models...); err != nil {
					return fmt.Errorf("schema %s: models: %w", s.Name, err)
				}
				after, err := snapshot(tx)
				if err != nil {
					return fmt.Errorf("schema %s: catalog: %w", s.Name, err)
				}
				if changes := before.changes(after); len(changes) > 0 {
					return fmt.Errorf("schema %s: models change existing tables beyond nullable columns and non-unique indexes; make these changes in init/pre SQL:\n\t%s", s.Name, strings.Join(changes, "\n\t"))
				}
				if err := exec(s, files[i].post); err != nil {
					return err
				}
			}
			if !slices.ContainsFunc(schemas, func(s Schema) bool { return len(s.Models) > 0 }) {
				return nil
			}
			want, err := build(tx, schemas, kept)
			if err != nil {
				return fmt.Errorf("model comparison: %w", err)
			}
			live, err := snapshot(tx)
			if err != nil {
				return fmt.Errorf("model comparison: catalog: %w", err)
			}
			if drift := live.drift(want); len(drift) > 0 {
				return fmt.Errorf("tables differ from their models; change the table in init/pre SQL or the model's tags, or tag a field gorm:\"-:migration\" so Up ignores its column:\n\t%s", strings.Join(drift, "\n\t"))
			}
			return nil
		})
	})
	if err != nil {
		return err
	}
	for i, s := range schemas {
		fmt.Fprintf(out, "up %s (%d models, %d init files)\n", s.Name, len(s.Models), len(files[i].pre)+len(files[i].post))
	}
	return nil
}

// parse returns the table and column of each field tagged -:migration.
// It refuses schema-qualified table names and tables that two schemas define.
// It runs before the first AutoMigrate because parsing a has-many parent adds the foreign key
// to its child's model, and an earlier schema may register that child.
func parse(db *gorm.DB, schemas []Schema) (map[[2]string]bool, error) {
	kept := map[[2]string]bool{}
	registered := map[string]string{}
	for _, s := range schemas {
		for _, model := range s.Models {
			stmt := &gorm.Statement{DB: db}
			if err := stmt.Parse(model); err != nil {
				return nil, fmt.Errorf("schema %s: models: %w", s.Name, err)
			}
			table := stmt.Schema.Table
			if first, ok := registered[table]; ok && first != s.Name {
				return nil, conflict(first, s.Name, table)
			}
			registered[table] = s.Name
			for _, f := range stmt.Schema.Fields {
				if f.IgnoreMigration {
					kept[[2]string{table, f.DBName}] = true
				}
			}
		}
	}

	type claim struct {
		schema string
		model  reflect.Type
	}
	planned := map[string]claim{}
	// AutoMigrate also migrates models that relations reach, so an unregistered copy could change another schema's table.
	migrator := db.Migrator().(interface{ ReorderModels([]any, bool) []any })
	for _, s := range schemas {
		for _, model := range migrator.ReorderModels(s.Models, true) {
			stmt := &gorm.Statement{DB: db}
			if err := stmt.Parse(model); err != nil {
				return nil, fmt.Errorf("schema %s: models: %w", s.Name, err)
			}
			table := stmt.Schema.Table
			if strings.Contains(table, ".") {
				return nil, fmt.Errorf("schema %s: table %s names a schema; table names carry no schema", s.Name, table)
			}
			c := claim{s.Name, stmt.Schema.ModelType}
			first, ok := planned[table]
			if !ok {
				planned[table] = c
			} else if first.schema != c.schema && first.model != c.model {
				return nil, conflict(first.schema, c.schema, table)
			}
		}
	}
	return kept, nil
}

func conflict(a, b, table string) error {
	return fmt.Errorf("schemas %s and %s both define table %s; register its model in one schema, and refer to it from the other by that Go type or by a foreign key in init/post SQL", a, b, table)
}

const scratch = "hgmx_models"

// build AutoMigrates every schema's models into an empty scratch schema, reads it and rolls it back.
func build(tx *gorm.DB, schemas []Schema, kept map[[2]string]bool) (models, error) {
	m := models{schema: map[string]string{}, kept: kept}
	if err := tx.Exec("SAVEPOINT " + scratch).Error; err != nil {
		return m, err
	}
	if err := tx.Exec("CREATE SCHEMA " + scratch).Error; err != nil {
		return m, err
	}
	// Until the rollback the scratch schema leads the path: AutoMigrate finds no tables and
	// creates them there, snapshot reads them, and enums still resolve from the live schema.
	if err := tx.Exec("SELECT set_config('search_path', ? || ', ' || current_setting('search_path'), true)", scratch).Error; err != nil {
		return m, err
	}
	for _, s := range schemas {
		if err := tx.AutoMigrate(s.Models...); err != nil {
			return m, fmt.Errorf("schema %s: models: %w", s.Name, err)
		}
		c, err := snapshot(tx)
		if err != nil {
			return m, fmt.Errorf("schema %s: catalog: %w", s.Name, err)
		}
		for table := range c {
			if _, ok := m.schema[table]; !ok {
				m.schema[table] = s.Name
			}
		}
		m.catalog = c
	}
	return m, tx.Exec("ROLLBACK TO SAVEPOINT " + scratch).Error
}

func read(fsys fs.FS) (phases, error) {
	var p phases
	if fsys == nil {
		return p, nil
	}
	root, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return p, err
	}
	for _, e := range root {
		if e.Name() != "init" || !e.IsDir() {
			return p, fmt.Errorf("%s is outside init/", e.Name())
		}
	}
	if fsys, err = fs.Sub(fsys, "init"); err != nil {
		return p, err
	}
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return p, err
	}
	for _, e := range entries {
		var scripts *[]script
		switch e.Name() {
		case "pre":
			scripts = &p.pre
		case "post":
			scripts = &p.post
		}
		if scripts == nil || !e.IsDir() {
			return p, fmt.Errorf("init holds %s; want only pre/ and post/ directories", e.Name())
		}
		files, err := fs.ReadDir(fsys, e.Name())
		if err != nil {
			return p, err
		}
		for _, f := range files {
			file := path.Join(e.Name(), f.Name())
			if !f.Type().IsRegular() || path.Ext(file) != ".sql" {
				return p, fmt.Errorf("init holds %s; want only .sql files", file)
			}
			sql, err := fs.ReadFile(fsys, file)
			if err != nil {
				return p, err
			}
			*scripts = append(*scripts, script{file, sql})
		}
	}
	return p, nil
}
