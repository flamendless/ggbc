// Package build documents required Go build tags for this module.
package build

// SQLite requires CGO and the sqlite_fts5 tag for lesson full-text search triggers.
const SQLiteBuildTags = "sqlite_fts5"