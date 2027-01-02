# data — Unified Data Format Facade

`import('data')` provides a single import point for all data format libraries.

## Quick Start

```oak
Data := import('data')

// CSV
rows := Data.CSV.parse('a,b\n1,2')
checkedRows := Data.CSV.loadChecked('people.csv', {name: [:string, :required]})
settings := Data.Config.loadChecked(:json, 'settings.json', {port: [:int, :required]})
text := Data.CSV.serialize([[1, 2], [3, 4]])

// JSON
obj := Data.JSON.parse('{"key": "value"}')

// YAML
obj := Data.YAML.parse('name: Alice\nage: 30')

// TOML
obj := Data.TOML.parse('[server]\nport = 8080')

// XML
nodes := Data.XML.parse('<root><item>hi</item></root>')

// INI
obj := Data.INI.parse('[db]\nhost = localhost')

// Markdown
html := Data.Markdown.parse('# Hello')

// MessagePack
raw := Data.MessagePack.serialize({ key: 'value' })
```

## Available Modules

| Property | Underlying Module | Formats |
|----------|-------------------|---------|
| `CSV` | `data-csv` | CSV string parsing and checked file loading |
| `CSS` | `data-css` | Declaration lists and restricted stylesheet construction |
| `HTML` | `data-html` | HTML fragment construction |
| `Config` | `config-files` | Bounded JSON, INI, TOML and YAML file loading |
| `JSON` | `json` | JSON |
| `TOML` | `data-toml` | TOML v1.0 |
| `XML` | `data-xml` | XML |
| `INI` | `data-ini` | INI |
| `YAML` | `data-yaml` | YAML |
| `Markdown` | `md` | Markdown |
| `MessagePack` | `msgpack` | MessagePack |

`data.CSV` is the same module as `import('data-csv')`; existing parsing APIs
are unchanged. Checked loading uses the existing permissive parsers, not strict
validation of the source syntax. `data.Config` provides single, batch,
fail-fast and schema-checked reads. The facade now imports the file-loading and
macro dependencies along with the format modules, which can increase startup
cost; direct per-format imports remain supported. See the linked pages for
reader limits, errors and Virtual callback details.

## See Also

- [data-csv](data-csv.md)
- [HTML fragments](data-html.md)
- [CSS declaration lists](data-css.md)
- [HTML/XML/CSS source highlighting](web-languages.md)
- [checked CSV files](csv-files.md)
- [configuration files](config-files.md)
- [data-ini](data-ini.md)
- [data-toml](data-toml.md)
- [data-xml](data-xml.md)
- [data-yaml](data-yaml.md)
- [json](json.md)
- [msgpack](msgpack.md)
- [md](md.md)
