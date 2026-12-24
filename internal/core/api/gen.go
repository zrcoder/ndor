package api

// prelude.Base must exist before qexp loads api/*; go generate ./... visits api first.
//go:generate go -C ../prelude run ./internal/gen
//go:generate go tool qexp -outdir ../exported -pkgpath ndor ./ndor
//go:generate go tool qexp -outdir ../exported -pkgpath turtle ./turtle
//go:generate go tool qexp -outdir ../exported -pkgpath flow ./flow
