package tests

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/skudra-go/ant"
	"github.com/skudra-go/ant/internal/testdb"
)

// owned is unexported, as a helper type private to a package often is. Its
// exported fields are promoted to the model that embeds it (#388).
type owned struct {
	CreatedBy string
	note      string
}

// Document embeds owned.
type Document struct {
	ID    int64
	Title string
	owned
}

func (Document) Configure(b *ant.ModelBuilder[Document]) { b.Key(&Documents.ID).NotGenerated() }

type DocumentDB struct {
	ant.Context
	Documents ant.Table[Document]
}

var Documents = ant.Fields[Document]()

func TestConformanceUnexportedEmbeddedStructIsMapped(t *testing.T) {
	testdb.ForEach(t, func(t *testing.T, target testdb.Target) {
		ctx := t.Context()

		_, err := target.DB.ExecContext(
			ctx,
			`CREATE TABLE documents (id BIGINT PRIMARY KEY, title VARCHAR(40) NOT NULL, created_by VARCHAR(40) NOT NULL)`,
		)
		require.NoError(t, err)

		t.Cleanup(func() {
			_, _ = target.DB.ExecContext(context.Background(), "DROP TABLE documents")
		})

		db, err := ant.Open[DocumentDB](ctx, target.Dialect, target.DSN)
		require.NoError(t, err)
		t.Cleanup(func() { db.Close() })

		doc := &Document{ID: 1, Title: "Q3 plan"}
		doc.CreatedBy = "ann"
		doc.note = "not a column"
		require.NoError(t, db.Documents.Insert(ctx, doc))

		got, err := db.Documents.Find(ctx, int64(1))
		require.NoError(t, err)
		require.Equal(t, "ann", got.CreatedBy)
		require.Empty(t, got.note)

		byAnn, err := db.Documents.Where(ant.Eq(&Documents.CreatedBy, "ann")).All(ctx)
		require.NoError(t, err)
		require.Len(t, byAnn, 1)
	})
}
