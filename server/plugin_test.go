package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestFontCatalogOrderAndLicenses(t *testing.T) {
	expectedOrder := []string{
		"roboto",
		"inter",
		"open-sans",
		"arial",
		"poppins",
		"montserrat",
		"google-sans",
		"helvetica-neue",
		"geist",
		"helvetica",
		"pingfang-sc",
		"lato",
		"source-sans",
		"proxima-nova",
		"times-new-roman",
	}
	require.Len(t, fontCatalog, 15)
	for i, id := range expectedOrder {
		assert.Equal(t, id, fontCatalog[i].ID, "font index %d mismatch", i)
		assert.NotEmpty(t, fontCatalog[i].FontFamily)
	}

	proprietaryOrSystem := map[string]bool{
		"arial":           true,
		"google-sans":     true,
		"helvetica-neue":  true,
		"helvetica":       true,
		"pingfang-sc":     true,
		"proxima-nova":    true,
		"times-new-roman": true,
	}

	for _, spec := range fontCatalog {
		if proprietaryOrSystem[spec.ID] {
			assert.False(t, spec.Bundled, "%s must not be bundled", spec.ID)
			assert.Empty(t, spec.Faces, "%s must not have embedded font faces", spec.ID)
		} else {
			assert.True(t, spec.Bundled, "%s should be bundled", spec.ID)
			assert.NotEmpty(t, spec.Faces, "%s should have embedded font faces", spec.ID)
			assert.NotEmpty(t, spec.LicenseFile, "%s should have license file", spec.ID)

			licData, err := embeddedLicenses.ReadFile("licenses/" + spec.LicenseFile)
			require.NoError(t, err, "missing license file for %s", spec.ID)
			assert.Contains(t, string(licData), "SIL Open Font License", "expected OFL license for %s", spec.ID)

			for _, face := range spec.Faces {
				data, err := embeddedFonts.ReadFile("fonts/" + face.File)
				require.NoError(t, err, "missing embedded font file %s", face.File)
				require.True(t, len(data) > 1000, "font file %s unexpectedly small", face.File)
				assert.True(t, bytes.HasPrefix(data, []byte("wOF2")), "font file %s missing wOF2 header", face.File)
			}
		}
	}
}

func TestResolveFontDefaultsToRoboto(t *testing.T) {
	assert.Equal(t, "roboto", resolveFont("").ID)
	assert.Equal(t, "roboto", resolveFont("unknown-font").ID)
	assert.Equal(t, "inter", resolveFont("INTER").ID)
	assert.Equal(t, "times-new-roman", resolveFont("times-new-roman").ID)
}

func TestServeHTTPFontAndAssets(t *testing.T) {
	p := &Plugin{}
	p.setFont(resolveFont(DefaultFontID))

	// GET /api/v1/font
	req := httptest.NewRequest(http.MethodGet, "/api/v1/font", nil)
	rec := httptest.NewRecorder()
	p.ServeHTTP(nil, rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp fontResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, pluginID, resp.PluginID)
	assert.Equal(t, pluginVersion, resp.PluginVersion)
	assert.Equal(t, "roboto", resp.Font.ID)
	assert.True(t, resp.Font.Bundled)

	// GET /api/v1/fonts
	req = httptest.NewRequest(http.MethodGet, "/api/v1/fonts", nil)
	rec = httptest.NewRecorder()
	p.ServeHTTP(nil, rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "times-new-roman")

	// GET /fonts/roboto-latin-wght-normal.woff2
	req = httptest.NewRequest(http.MethodGet, "/fonts/roboto-latin-wght-normal.woff2", nil)
	rec = httptest.NewRecorder()
	p.ServeHTTP(nil, rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "font/woff2", rec.Header().Get("Content-Type"))
	assert.True(t, bytes.HasPrefix(rec.Body.Bytes(), []byte("wOF2")))

	// Path traversal rejected
	req = httptest.NewRequest(http.MethodGet, "/fonts/../plugin.go", nil)
	rec = httptest.NewRecorder()
	p.ServeHTTP(nil, rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)

	// POST rejected
	req = httptest.NewRequest(http.MethodPost, "/api/v1/font", nil)
	rec = httptest.NewRecorder()
	p.ServeHTTP(nil, rec, req)
	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
}

func TestOnConfigurationChangeBroadcastsWebSocketEvent(t *testing.T) {
	api := &plugintest.API{}
	api.On("LoadPluginConfiguration", mock.AnythingOfType("*main.Configuration")).Run(func(args mock.Arguments) {
		cfg := args.Get(0).(*Configuration)
		cfg.FontFamily = "inter"
	}).Return(nil)
	api.On("PublishWebSocketEvent", wsEventName, mock.MatchedBy(func(m map[string]interface{}) bool {
		return m["font_id"] == "inter"
	}), &model.WebsocketBroadcast{}).Return()

	p := &Plugin{}
	p.SetAPI(api)
	p.setFont(resolveFont("roboto"))

	require.NoError(t, p.OnConfigurationChange())
	assert.Equal(t, "inter", p.getFont().ID)
	api.AssertExpectations(t)
}
