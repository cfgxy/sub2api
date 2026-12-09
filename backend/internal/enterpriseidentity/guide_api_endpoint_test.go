package enterpriseidentity

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestGuideAPIEndpointReadsTenantPresetWithPlatformDefault(t *testing.T) {
	svc, mock := newMockService(t)
	const query = `(?s)SELECT COALESCE\(preset\.guide_api_base_url, defaults\.guide_api_base_url\).*LEFT JOIN enterprise_brand_presets AS preset ON preset\.id = brand\.source_preset_id.*LEFT JOIN enterprise_brand_presets AS defaults ON defaults\.code = 'painuoyun_default'.*WHERE tenant\.id = \$1`
	for _, fixture := range []struct {
		id  int64
		url string
	}{
		{42, "https://api.token1024.top"},
		{51, "https://api.ainoriahub.com"},
	} {
		mock.ExpectQuery(query).WithArgs(fixture.id).
			WillReturnRows(sqlmock.NewRows([]string{"base_url"}).AddRow(fixture.url))
		endpoint, err := svc.guideAPIEndpoint(context.Background(), fixture.id)
		require.NoError(t, err)
		require.Equal(t, fixture.url, endpoint)
	}
	require.NoError(t, mock.ExpectationsWereMet())
}
