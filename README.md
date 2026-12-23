# GB.mmfonts

GB.mmfonts is a Mattermost plugin that applies one application font across the whole Mattermost web and desktop interface for every user. A System Admin picks the font from a pull-down in the System Console. The default is Roboto.

Available fonts, in order: Roboto (default), Inter, Open Sans, Arial, Poppins, Montserrat, Google Sans, Helvetica Neue, Geist, Helvetica, PingFang SC, Lato, Source Sans, Proxima Nova, Times New Roman.

Roboto, Inter, Open Sans, Poppins, Montserrat, Geist, Lato, and Source Sans are bundled with the plugin as WOFF2 files and served by it. The other fonts use the font installed on each user's device, with a fallback stack. Code blocks stay monospace. Mobile apps do not load web plugins.

## Requirements

- Mattermost Server 7.8.0 or later
- Go 1.27 or later to build the server component

## Build

```sh
cd server
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/plugin-linux-amd64 .
cd ..
mkdir -p stage/io.bohica.font/server/dist stage/io.bohica.font/webapp/dist
cp plugin.json stage/io.bohica.font/
cp server/dist/plugin-linux-amd64 stage/io.bohica.font/server/dist/
cp webapp/dist/main.js stage/io.bohica.font/webapp/dist/
cp -r licenses stage/io.bohica.font/
tar -czf io.bohica.font-$(python3 -c "import json;print(json.load(open('plugin.json'))['version'])").tar.gz -C stage io.bohica.font
```

The bundled fonts in `server/fonts/` and their licenses in `server/licenses/` are embedded into the server binary at build time.

The webapp bundle in `webapp/dist/main.js` is plain JavaScript and needs no build step. Keep it identical to `webapp/src/index.js`.

Run the tests with `cd server && go test ./...`.

## Install

Upload the bundle in System Console > Plugins, or place it in the plugin file store and restart Mattermost. Then choose the font under System Console > Plugins > GB.mmfonts.

## Font licenses

The bundled fonts are licensed under the SIL Open Font License 1.1. Their license texts are in `licenses/` and are also served by the plugin.
