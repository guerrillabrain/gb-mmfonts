// GB.mmfonts webapp: applies the server-wide font configured by System Admins
// across the entire Mattermost web/desktop interface while preserving icon fonts and monospace code blocks.
(function () {
    'use strict';

    var PLUGIN_ID = 'io.bohica.font';
    var STYLE_ID = 'bohica-font-plugin-style';
    var API_URL = '/plugins/' + PLUGIN_ID + '/api/v1/font';
    var FONT_BASE = '/plugins/' + PLUGIN_ID + '/fonts/';
    var WS_EVENT = 'custom_' + PLUGIN_ID + '_font_changed';
    var MONO_STACK = "'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, Courier, monospace";

    function buildCSS(font) {
        if (!font || !font.font_family) {
            return '';
        }
        var lines = [];
        if (Array.isArray(font.faces)) {
            for (var i = 0; i < font.faces.length; i++) {
                var face = font.faces[i];
                if (!face || !face.family || !face.file) {
                    continue;
                }
                lines.push(
                    '@font-face{' +
                    'font-family:"' + face.family.replace(/"/g, '') + '";' +
                    'src:url("' + FONT_BASE + encodeURIComponent(face.file) + '") format("woff2");' +
                    'font-weight:' + (face.weight || '400') + ';' +
                    'font-style:' + (face.style || 'normal') + ';' +
                    'font-display:swap;' +
                    '}'
                );
            }
        }

        var fam = font.font_family;
        lines.push(
            ':root{' +
            '--bohica-app-font:' + fam + ';' +
            '--font-family-body:' + fam + ';' +
            '--font-family-heading:' + fam + ';' +
            '}'
        );

        // Apply to entire Mattermost UI while leaving icon fonts, emoji, and SVG untouched.
        lines.push(
            'html,body,#root,' +
            'body *:not(code):not(pre):not(kbd):not(samp):not(.post-code):not(.post-code *):not(.hljs):not(.hljs *)' +
            ':not(.icon):not([class^="icon-"]):not([class*=" icon-"])' +
            ':not(.fa):not(.fas):not(.far):not(.fab):not(.glyphicon)' +
            ':not(.emoticon):not(.emoji):not(.Emoji):not(svg):not(svg *){' +
            'font-family:var(--bohica-app-font) !important;' +
            '}'
        );

        // Explicitly keep code blocks and inline code readable in monospace.
        lines.push(
            'code,pre,kbd,samp,.post-code,.post-code *,.hljs,.hljs *{font-family:' + MONO_STACK + ' !important;}'
        );

        return lines.join('\n');
    }

    function applyFont(font) {
        if (!font || !font.font_family) {
            return;
        }
        try {
            var el = document.getElementById(STYLE_ID);
            if (!el) {
                el = document.createElement('style');
                el.id = STYLE_ID;
                el.type = 'text/css';
                (document.head || document.documentElement).appendChild(el);
            }
            el.textContent = buildCSS(font);
            if (document.documentElement) {
                document.documentElement.setAttribute('data-bohica-font', font.id || '');
            }
        } catch (e) { /* ignore */ }
    }

    function removeFont() {
        try {
            var el = document.getElementById(STYLE_ID);
            if (el && el.parentNode) {
                el.parentNode.removeChild(el);
            }
            if (document.documentElement) {
                document.documentElement.removeAttribute('data-bohica-font');
            }
        } catch (e) { /* ignore */ }
    }

    function fetchAndApply() {
        try {
            fetch(API_URL, { credentials: 'same-origin', cache: 'no-store' })
                .then(function (r) { return r.ok ? r.json() : null; })
                .then(function (data) {
                    if (data && data.font) {
                        applyFont(data.font);
                    }
                })
                .catch(function () { /* ignore */ });
        } catch (e) { /* ignore */ }
    }

    function BohicaFontPlugin() {}

    BohicaFontPlugin.prototype.initialize = function (registry) {
        fetchAndApply();
        if (registry && typeof registry.registerWebSocketEventHandler === 'function') {
            registry.registerWebSocketEventHandler(WS_EVENT, function (msg) {
                try {
                    if (msg && msg.data && msg.data.payload) {
                        var parsed = JSON.parse(msg.data.payload);
                        if (parsed && parsed.font) {
                            applyFont(parsed.font);
                            return;
                        }
                    }
                } catch (e) { /* fallback to fetch */ }
                fetchAndApply();
            });
        }
    };

    BohicaFontPlugin.prototype.uninitialize = function () {
        removeFont();
    };

    if (typeof window !== 'undefined' && typeof window.registerPlugin === 'function') {
        window.registerPlugin(PLUGIN_ID, new BohicaFontPlugin());
    }
})();
