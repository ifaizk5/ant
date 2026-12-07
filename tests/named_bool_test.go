package tests

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/skudra-go/ant"
	"github.com/skudra-go/ant/internal/testdb"
)

// Active is a bool by another name. MySQL, MariaDB and SQLite return a boolean
// column as an int64, which database/sql converts into a bool but not into a
// named bool (#390).
type Active bool

// Member has a named bool, and a pointer to one.
type Member struct {
	ID     int64
	Name   string
	Active Active
	Paused *Active
}

func (Member) Configure(b *ant.ModelBuilder[Member]) { b.Key(&Members.ID).NotGenerated() }

type MemberDB struct {
	ant.Context
	Members ant.Table[Member]
}

var Members = ant.Fields[Member]()

func TestConformanceNamedBoolReads(t *testing.T) {
	testdb.ForEach(t, func(t *testing.T, target testdb.Target) {
		ctx := t.Context()

		boolean := "BOOLEAN"

		if target.Name == "sqlserver" {
			boolean = "BIT"
		}

		_, err := target.DB.ExecContext(
			ctx,
			`CREATE TABLE members (id BIGINT PRIMARY KEY, name VARCHAR(40) NOT NULL, active `+boolean+` NOT NULL, paused `+boolean+`)`,
		)
		require.NoError(t, err)

		t.Cleanup(func() {
			_, _ = target.DB.ExecContext(context.Background(), "DROP TABLE members")
		})

		db, err := ant.Open[MemberDB](ctx, target.Dialect, target.DSN)
		require.NoError(t, err)
		t.Cleanup(func() { db.Close() })

		paused := Active(true)
		require.NoError(t, db.Members.Insert(ctx, &Member{
			ID:     1,
			Name:   "ann",
			Active: true,
			Paused: &paused,
		}))

		require.NoError(t, db.Members.Insert(ctx, &Member{ID: 2, Name: "bob"}))

		ann, err := db.Members.Find(ctx, int64(1))
		require.NoError(t, err)
		require.Equal(t, Active(true), ann.Active)
		require.NotNil(t, ann.Paused)
		require.Equal(t, Active(true), *ann.Paused)

		bob, err := db.Members.Find(ctx, int64(2))
		require.NoError(t, err)
		require.Equal(t, Active(false), bob.Active)
		require.Nil(t, bob.Paused)

		active, err := ant.Pluck(
			ctx,
			db.Members.Where(ant.Eq(&Members.ID, int64(1))),
			&Members.Active,
		)
		require.NoError(t, err)
		require.Equal(t, []Active{true}, active)
	})
}
