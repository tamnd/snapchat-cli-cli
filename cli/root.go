// Package cli assembles the snap command tree from the snapchat-cli
// domain on top of the any-cli/kit framework.
package cli

import (
	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/snapchat-cli-cli/snapchat-cli"
)

// Build metadata, set via -ldflags at release time.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// NewApp assembles the kit application from the snapchat-cli domain. The
// domain's Register installs the client factory and every operation, so the
// binary and a host (ant, which blank-imports the package) share one source of
// truth. kit.Run turns the App into the CLI, plus the serve and mcp surfaces and
// the typed-error-to-exit-code mapping.
//
// To add a command, declare it in snapchat-cli/domain.go with kit.Handle and it
// appears here automatically. Reach for app.AddCommand only for a verb that does
// not fit the emit-records shape, the way version does below.
func NewApp() *kit.App {
	id := snapchat-cli.Domain{}.Info().Identity
	id.Version = Version

	app := kit.New(id)
	(snapchat-cli.Domain{}).Register(app)
	app.AddCommand(newVersionCmd())
	return app
}
