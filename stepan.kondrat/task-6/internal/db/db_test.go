package db_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/StKondrat/task-6/internal/db"
)

func TestDBServiceNames(t *testing.T) {
	t.Parallel()

	methods := []struct {
		name  string
		query string
		call  func(db.DBService) ([]string, error)
	}{
		{"GetNames", "SELECT name FROM users", db.DBService.GetNames},
		{"GetUniqueNames", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			testNames(t, method.query, method.call)
		})
	}
}

func testNames(t *testing.T, query string, call func(db.DBService) ([]string, error)) {
	t.Helper()

	failure := errors.New("database failure")

	cases := []struct {
		name    string
		setup   func(*sqlmock.ExpectedQuery)
		want    []string
		wantErr error
		message string
	}{
		{
			name: "returns names",
			setup: func(expect *sqlmock.ExpectedQuery) {
				expect.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Ivan"))
			},
			want: []string{"Anna", "Ivan"},
		},
		{
			name: "query fails",
			setup: func(expect *sqlmock.ExpectedQuery) {
				expect.WillReturnError(failure)
			},
			wantErr: failure,
			message: "db query:",
		},
		{
			name: "scanning fails",
			setup: func(expect *sqlmock.ExpectedQuery) {
				expect.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))
			},
			message: "rows scanning:",
		},
		{
			name: "iteration fails",
			setup: func(expect *sqlmock.ExpectedQuery) {
				expect.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Anna").RowError(0, failure))
			},
			wantErr: failure,
			message: "rows error:",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			if err != nil {
				t.Fatal(err)
			}

			t.Cleanup(func() {
				mock.ExpectClose()

				if err := conn.Close(); err != nil {
					t.Error(err)
				}

				if err := mock.ExpectationsWereMet(); err != nil {
					t.Error(err)
				}
			})

			tc.setup(mock.ExpectQuery(query))
			got, err := call(db.New(conn))

			if tc.message == "" {
				if err != nil || !slices.Equal(got, tc.want) {
					t.Fatalf("got (%v, %v), want (%v, nil)", got, err, tc.want)
				}

				return
			}

			if got != nil || err == nil || !strings.HasPrefix(err.Error(), tc.message) {
				t.Fatalf("got (%v, %v), want nil and an error starting with %q", got, err, tc.message)
			}

			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want wrapped %v", err, tc.wantErr)
			}
		})
	}
}
