package core

import "testing"

func TestNoTxStatement(t *testing.T) {
	yes := []string{
		"VACUUM", "vacuum;", "VACUUM (FULL, ANALYZE) public.scraped_stories",
		"vacuum(analyze) t", "-- tidy up\nVACUUM ANALYZE t;",
		"CREATE INDEX CONCURRENTLY i ON t(a)", "create unique index concurrently i on t(a)",
		"DROP INDEX CONCURRENTLY i", "REINDEX TABLE CONCURRENTLY t", "reindex (concurrently) table t",
		"REINDEX SCHEMA public", "REINDEX DATABASE shop",
	}
	no := []string{
		"SELECT 1", "CREATE INDEX i ON t(a)", "REINDEX TABLE t", "ANALYZE t",
		"select 'vacuum'", "create table vacuum_log(id int)",
	}
	for _, q := range yes {
		st := sqlStatements(q)
		if len(st) != 1 || !noTxStatement(st[0]) {
			t.Errorf("%q: want a single no-transaction statement, got %q", q, st)
		}
	}
	for _, q := range no {
		for _, s := range sqlStatements(q) {
			if noTxStatement(s) {
				t.Errorf("%q: should run in a transaction", q)
			}
		}
	}
	if st := sqlStatements("VACUUM t; SELECT 1"); len(st) != 2 {
		t.Errorf("want 2 statements, got %q", st)
	}
}
