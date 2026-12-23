package main

import (
	"encoding/json"
	"net/http"
	"path"
	"strings"
	"sync"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
)

const (
	pluginID      = "io.bohica.font"
	pluginVersion = "26.12.1"
	wsEventName   = "font_changed"
)

type Configuration struct {
	FontFamily string
}

type Plugin struct {
	plugin.MattermostPlugin

	mu   sync.RWMutex
	font FontSpec
}

type fontResponse struct {
	PluginID      string   `json:"plugin_id"`
	PluginVersion string   `json:"plugin_version"`
	Font          FontSpec `json:"font"`
}

func (p *Plugin) OnActivate() error {
	if err := p.OnConfigurationChange(); err != nil {
		p.setFont(resolveFont(DefaultFontID))
	}
	if p.API != nil {
		p.API.LogInfo("GB.mmfonts plugin activated", "version", pluginVersion, "font", p.getFont().ID)
	}
	return nil
}

func (p *Plugin) OnConfigurationChange() error {
	cfg := new(Configuration)
	if p.API != nil {
		if err := p.API.LoadPluginConfiguration(cfg); err != nil {
			p.setFont(resolveFont(DefaultFontID))
			return err
		}
	}
	spec := resolveFont(cfg.FontFamily)
	prev := p.setFont(spec)

	if p.API != nil && prev.ID != "" && prev.ID != spec.ID {
		payload, err := json.Marshal(fontResponse{
			PluginID:      pluginID,
			PluginVersion: pluginVersion,
			Font:          spec,
		})
		if err == nil {
			p.API.PublishWebSocketEvent(wsEventName, map[string]interface{}{
				"font_id": spec.ID,
				"payload": string(payload),
			}, &model.WebsocketBroadcast{})
		}
	}
	return nil
}

func (p *Plugin) setFont(spec FontSpec) FontSpec {
	p.mu.Lock()
	defer p.mu.Unlock()
	prev := p.font
	p.font = spec
	return prev
}

func (p *Plugin) getFont() FontSpec {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.font.ID == "" {
		return resolveFont(DefaultFontID)
	}
	return p.font
}

func (p *Plugin) ServeHTTP(_ *plugin.Context, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	switch {
	case r.URL.Path == "/api/v1/font":
		p.handleGetFont(w)
	case r.URL.Path == "/api/v1/fonts":
		p.handleListFonts(w)
	case strings.HasPrefix(r.URL.Path, "/fonts/"):
		p.handleFontAsset(w, r)
	case strings.HasPrefix(r.URL.Path, "/licenses/"):
		p.handleLicenseAsset(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (p *Plugin) handleGetFont(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(fontResponse{
		PluginID:      pluginID,
		PluginVersion: pluginVersion,
		Font:          p.getFont(),
	})
}

func (p *Plugin) handleListFonts(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"plugin_id":      pluginID,
		"plugin_version": pluginVersion,
		"default":        DefaultFontID,
		"active":         p.getFont().ID,
		"fonts":          fontCatalog,
	})
}

func (p *Plugin) handleFontAsset(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/fonts/")
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, "..") || !strings.HasSuffix(name, ".woff2") {
		http.NotFound(w, r)
		return
	}
	clean := path.Base(name)
	data, err := embeddedFonts.ReadFile("fonts/" + clean)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "font/woff2")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = w.Write(data)
}

func (p *Plugin) handleLicenseAsset(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/licenses/")
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, "..") || !strings.HasSuffix(name, ".txt") {
		http.NotFound(w, r)
		return
	}
	clean := path.Base(name)
	data, err := embeddedLicenses.ReadFile("licenses/" + clean)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = w.Write(data)
}
