package migrate

import (
	"fmt"
	"slices"

	"gorm.io/gorm"
)

const facts = `
WITH t AS (
	SELECT c.oid, c.oid::regclass::text AS name
	FROM pg_class c
	JOIN pg_namespace n ON n.oid = c.relnamespace
	WHERE c.relkind IN ('r', 'p') AND n.nspname !~ '^pg_' AND n.nspname <> 'information_schema'
)
SELECT t.name AS "table", 'column ' || quote_ident(a.attname) AS object,
	format_type(a.atttypid, a.atttypmod)
		|| CASE WHEN a.attnotnull THEN ' NOT NULL' ELSE '' END
		|| coalesce(' DEFAULT ' || pg_get_expr(d.adbin, d.adrelid), '') AS def,
	NOT a.attnotnull AS addable
FROM t
JOIN pg_attribute a ON a.attrelid = t.oid
LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
WHERE a.attnum > 0 AND NOT a.attisdropped
UNION ALL
SELECT t.name, 'constraint ' || quote_ident(k.conname), pg_get_constraintdef(k.oid), false
FROM t
JOIN pg_constraint k ON k.conrelid = t.oid
WHERE k.contype <> 'n'
UNION ALL
SELECT t.name, 'index ' || quote_ident(ic.relname), pg_get_indexdef(i.indexrelid), NOT i.indisunique
FROM t
JOIN pg_index i ON i.indrelid = t.oid
JOIN pg_class ic ON ic.oid = i.indexrelid
WHERE NOT EXISTS (
	SELECT FROM pg_constraint k
	WHERE k.conrelid = i.indrelid AND k.conindid = i.indexrelid AND k.contype IN ('p', 'u', 'x')
)`

type fact struct {
	Table, Object, Def string
	Addable            bool
}

type catalog map[string]map[string]fact

func snapshot(tx *gorm.DB) (catalog, error) {
	var rows []fact
	if err := tx.Raw(facts).Scan(&rows).Error; err != nil {
		return nil, err
	}
	c := catalog{}
	for _, f := range rows {
		if c[f.Table] == nil {
			c[f.Table] = map[string]fact{}
		}
		c[f.Table][f.Object] = f
	}
	return c, nil
}

func (c catalog) changes(after catalog) []string {
	var out []string
	for table, was := range c {
		now := after[table]
		for object, f := range was {
			g, ok := now[object]
			switch {
			case !ok:
				out = append(out, fmt.Sprintf("%s: drops %s %s", table, object, f.Def))
			case g.Def != f.Def:
				out = append(out, fmt.Sprintf("%s: changes %s from %s to %s", table, object, f.Def, g.Def))
			}
		}
		for object, g := range now {
			if _, ok := was[object]; !ok && !g.Addable {
				out = append(out, fmt.Sprintf("%s: adds %s %s", table, object, g.Def))
			}
		}
	}
	slices.Sort(out)
	return out
}
