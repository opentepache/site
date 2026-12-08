// Package version da la versión de opentepache-site (FR-018): la fija
// release.yml con -ldflags "-X opentepache-site/internal/version.Version=X.Y.Z".
package version

// Version es X.Y.Z en un release y "dev" en una compilación local.
var Version = "dev"
