package sqlserver_test

import (
	"testing"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// unionClause stands in for clause.Union to check the clause order
type unionClause struct{ sql string }

func (unionClause) Name() string { return "UNION" }

func (u unionClause) Build(builder clause.Builder) { builder.WriteString(u.sql) }

func (u unionClause) MergeClause(c *clause.Clause) {
	c.Name = ""
	c.Expression = u
}

func TestUnionClauseOrder(t *testing.T) {
	db, err := gorm.Open(sqlserver.Open("sqlserver://localhost"), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}

	stmt := db.Table("users").Where("age > ?", 10).Group("name").
		Clauses(unionClause{sql: "UNION ALL SELECT name FROM admins"}).
		Order("name").Limit(10).Find(&[]map[string]interface{}{}).Statement

	expected := `SELECT * FROM "users" WHERE age > @p1 GROUP BY "name" UNION ALL SELECT name FROM admins ORDER BY name OFFSET 0 ROW FETCH NEXT 10 ROWS ONLY`
	if sql := stmt.SQL.String(); sql != expected {
		t.Errorf("expected %v, got %v", expected, sql)
	}
}
