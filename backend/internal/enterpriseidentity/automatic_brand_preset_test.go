package enterpriseidentity

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestAutomaticBrandPresetCodeOnlyMatchesToken1024TenantHosts(t *testing.T) {
	for _, host := range []string{"a.token1024.top", "acme-2.token1024.top"} {
		require.Equal(t, token1024PresetCode, automaticBrandPresetCode(host), host)
	}
	for _, host := range []string{"token1024.top", "www.token1024.top", "api.token1024.top", "a.ainoriahub.com", "a.token1024.top" + ".example.com", "two.labels.token1024.top", "-a.token1024.top"} {
		require.Empty(t, automaticBrandPresetCode(host), host)
	}
}

func TestNewEnterpriseResolvesBrandPresetByHost(t *testing.T) {
	const id = "00000000-0000-0000-0000-000000000600"
	for _, tc := range []struct {
		name, host, selected, query, code string
		args                              []string
		wantError                         bool
	}{
		{"automatic reseller", "acme.token1024.top", "", `WHERE code = \$1`, token1024PresetCode, []string{token1024PresetCode}, false},
		{"platform domain unchanged", "acme.ainoriahub.com", "", `WHERE is_default = TRUE`, defaultPainuoyunPresetCode, nil, false},
		{"explicit selection still works", "acme.token1024.top", id, `WHERE id = \$1`, defaultPainuoyunPresetCode, []string{id}, false},
		{"Token1024 preset is not available for other domains", "acme.ainoriahub.com", id, `WHERE id = \$1`, token1024PresetCode, []string{id}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, mock := newMockService(t)
			mock.ExpectBegin()
			q := mock.ExpectQuery(tc.query)
			if len(tc.args) > 0 {
				q.WithArgs(tc.args[0])
			}
			q.WillReturnRows(presetMockRows(id, tc.code, "fixture", true, false, BrandPresetStatusActive, "fixture", true, "fixture", "neutral"))
			mock.ExpectRollback()
			tx, err := svc.db.BeginTx(context.Background(), nil)
			require.NoError(t, err)
			defer tx.Rollback()
			preset, err := svc.resolvePresetForCreateEnterprise(context.Background(), tx, tc.host, tc.selected)
			if tc.wantError {
				require.ErrorIs(t, err, errInvalidPreset)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.code, preset.Code)
			}
			require.NoError(t, tx.Rollback())
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestNewEnterpriseDoesNotFallBackWhenToken1024PresetUnavailable(t *testing.T) {
	svc, mock := newMockService(t)
	mock.ExpectBegin()
	mock.ExpectQuery(`WHERE code = \$1`).WithArgs(token1024PresetCode).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectRollback()
	tx, err := svc.db.BeginTx(context.Background(), nil)
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = svc.resolvePresetForCreateEnterprise(context.Background(), tx, "acme.token1024.top", "")
	require.ErrorIs(t, err, errInvalidPreset)
	require.NoError(t, tx.Rollback())
	require.NoError(t, mock.ExpectationsWereMet())
}
