package enterpriseidentity

import (
	"context"
	"database/sql/driver"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestPutBrandFieldsScopesLoginLayoutAndPreservesMissingValue(t *testing.T) {
	split := "split"
	for _, tc := range []struct {
		name  string
		input *string
		arg   driver.Value
	}{
		{name: "explicit split", input: &split, arg: "split"},
		{name: "legacy caller omits field", arg: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, mock := newMockService(t)
			expectBrand := func() {
				mock.ExpectQuery(`SELECT COALESCE\(NULLIF\(BTRIM\(branding.enterprise_name`).WithArgs(int64(42)).
					WillReturnRows(getBrandMockRow("Acme", "Acme", "Workspace", "", "", true, "Acme", "neutral", "", "", "", "", 0))
			}
			expectBrand()
			mock.ExpectBegin()
			mock.ExpectExec(`(?s)INSERT INTO enterprise_branding .*login_layout = COALESCE\(\$9::text, enterprise_branding.login_layout\)`).
				WithArgs(int64(42), "Acme", "Workspace", "", "", true, "Acme", "neutral", tc.arg).
				WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec(`INSERT INTO enterprise_audit_events`).WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectCommit()
			expectBrand()
			ctx := WithAuditActor(context.Background(), "enterprise_admin:42")
			_, err := svc.PutBrandFields(ctx, 42, BrandUpdateInput{
				EnterpriseName: "Acme", Title: "Workspace", LoginLayout: tc.input, BackgroundURL: publicBrandBackgroundURL,
			})
			require.NoError(t, err)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestPutBrandFieldsRejectsUnknownLoginLayout(t *testing.T) {
	svc, mock := newMockService(t)
	unknown := "wide"
	_, err := svc.PutBrandFields(context.Background(), 42, BrandUpdateInput{LoginLayout: &unknown})
	require.ErrorIs(t, err, errInvalidBrand)
	require.NoError(t, mock.ExpectationsWereMet())
}
