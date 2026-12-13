# degra

Build a file dependency graph from JSON produced by [ast-go](https://github.com/gennadyterekhov/ast-go), [ast-js](https://github.com/gennadyterekhov/ast-js), [ast-php](https://github.com/gennadyterekhov/ast-php), or [ast-py](https://github.com/gennadyterekhov/ast-py). Check the resulting graph against import-layer rules with [degra-checker](https://github.com/gennadyterekhov/degra-checker).

## Build and run

Requires Go 1.23 or later to build.

```sh
go build -o degra ./cmd
./degra --lang go --go-module github.com/gennadyterekhov/import-layers-go < examples/ast-go-no-vendor.json
./degra --lang js < examples/ast-js-no-vendor.json
./degra --lang php < examples/ast-php-no-vendor.json
./degra --lang py < examples/ast-py-no-vendor.json
```

For a directory AST, input keys supply project-relative file paths. For a single-file AST, pass its relative path with `--file-name`.

By default, stdout contains an import map, such as `{"src/main.ts":["src/lib.ts"]}`. Only files with resolved outgoing edges appear as keys. With `--graph-edges`, stdout contains an array such as `[{"from":"src/main.ts","to":"src/lib.ts"}]`. Both formats contain unique edges in path order. Empty graphs are `{}` or `[]`, respectively. Command errors go to stderr with exit code 2.

## Import resolution

Resolution uses files present in the input AST.

- **Go** resolves relative and vendored imports. Set `--go-module` to the module path from `go.mod` to resolve imports within the module. Standalone AST input has no build settings or module replacements.
- **JavaScript and TypeScript** resolve imports, re-exports, `require`, `import()`, and type imports with literal paths. Targets are searched by relative path or under `node_modules`. TypeScript path aliases and package `exports` and `main` fields require metadata beyond the AST.
- **PHP** matches `use` statements to declared classes, functions, and constants. It resolves static `include` and `require` paths, including concatenations with `__DIR__` or `__FILE__`.
- **Python** resolves absolute and relative imports, including projects with a `src` layout and recognized dynamic imports with literal module names.

## Reverse and visualize a graph

`reverse` accepts either graph format. It preserves all input nodes, including isolated nodes in an import map, and emits direct importers in path order. For example, `{"main.php":["lib.php"]}` becomes `{"lib.php":["main.php"],"main.php":[]}`.

```sh
./degra reverse < examples/output/imports-php.json > importers.json
./degra reverse --format html < examples/output/imports-php.json > importers.html
./degra reverse --format dot < examples/output/imports-php.json > importers.dot
```

Open the HTML file in a browser to explore the graph offline. Expand a directory to see its files, or search for a file by name or path to see its direct and transitive importers.

DOT arrows point from a file to its importer. Use `--no-labels` for compact nodes with full paths in tooltips. To render an SVG with [Graphviz](https://graphviz.org/download/), run `sfdp -Goverlap=prism -Gsplines=line -Tsvg importers.dot -o importers.svg`.

## Frontend integration

The `--parse-project TOOL_ROOT` command reads a JSON request with `language`, `root`, `files`, and an optional `interpreter`. It runs the corresponding AST exporter in the project directory and returns its project-mode response.

The `--project TOOL_ROOT` command reads `language`, `layers`, `trees`, and language-resolved `references`. It matches references to AST import sites, passes the graph and references to `degra-checker`, and returns `edges`, `violations`, and `violationDetails`.

Put the tool executables on `PATH` or set `IMPORT_LAYERS_TOOLS` to their directory. A checkout root can supply the JS, PHP, and Python scripts and the checker source as fallbacks.

Run tests with `go test ./...`. Run `make build_all` to build Linux, macOS, and Windows binaries in `dist/`.
