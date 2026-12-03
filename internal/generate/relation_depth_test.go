package generate

import (
	"testing"

	"gorm.io/gen/field"
	"gorm.io/gorm"
	gormtests "gorm.io/gorm/utils/tests"
)

type relationDepthRoot struct {
	ID    int64
	Child *relationDepthChild `gorm:"foreignKey:RootID"`
}

type relationDepthChild struct {
	ID         int64
	RootID     int64
	Grandchild *relationDepthGrandchild `gorm:"foreignKey:ChildID"`
}

type relationDepthGrandchild struct {
	ID      int64
	ChildID int64
	Leaf    *relationDepthLeaf `gorm:"foreignKey:GrandchildID"`
}

type relationDepthLeaf struct {
	ID           int64
	GrandchildID int64
}

type relationDepthCycleA struct {
	ID int64
	B  *relationDepthCycleB `gorm:"foreignKey:AID"`
}

type relationDepthCycleB struct {
	ID  int64
	AID int64
	A   *relationDepthCycleA `gorm:"foreignKey:AID"`
}

func TestParseStructRelationShipDepth(t *testing.T) {
	oldDepth := relationDepthLimit
	t.Cleanup(func() { relationDepthLimit = oldDepth })

	stmt := parseRelationDepthSchema(t)
	tests := []struct {
		name      string
		depth     int
		wantDepth int
	}{
		{name: "none", depth: 0, wantDepth: 0},
		{name: "direct", depth: 1, wantDepth: 1},
		{name: "two levels", depth: 2, wantDepth: 2},
		{name: "all levels", depth: -1, wantDepth: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SetRelationDepth(tt.depth)
			relations := ParseStructRelationShip(&stmt.Schema.Relationships)
			if got := relationTreeDepth(relations); got != tt.wantDepth {
				t.Fatalf("relation tree depth = %d, want %d", got, tt.wantDepth)
			}
		})
	}
}

func TestParseStructRelationShipUnlimitedHandlesCycles(t *testing.T) {
	oldDepth := relationDepthLimit
	t.Cleanup(func() { relationDepthLimit = oldDepth })
	SetRelationDepth(-1)

	db, err := gorm.Open(gormtests.DummyDialector{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	stmt := gorm.Statement{DB: db}
	if err := stmt.Parse(relationDepthCycleA{}); err != nil {
		t.Fatal(err)
	}

	relations := ParseStructRelationShip(&stmt.Schema.Relationships)
	if depth := relationTreeDepth(relations); depth == 0 || depth > 3 {
		t.Fatalf("cyclic relation tree depth = %d, want a bounded depth between 1 and 3", depth)
	}
}

func parseRelationDepthSchema(t *testing.T) *gorm.Statement {
	t.Helper()

	db, err := gorm.Open(gormtests.DummyDialector{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(relationDepthRoot{}); err != nil {
		t.Fatal(err)
	}
	return stmt
}

func relationTreeDepth(relations []field.Relation) int {
	depth := 0
	for _, relation := range relations {
		childDepth := 1 + relationTreeDepth(relation.ChildRelations())
		if childDepth > depth {
			depth = childDepth
		}
	}
	return depth
}
