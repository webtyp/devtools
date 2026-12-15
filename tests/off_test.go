//go:build !dev

package tests

import (
	"testing"

	"webtyp.com/ddl"
	devtools "webtyp.com/devtools/backend"
)

func TestServerEmptyInProduction(t *testing.T) {
	mounts := devtools.Server(ddl.Schema{})
	if mounts != nil {
		t.Fatalf("devtools.Server(ddl.Schema{}) in production gave %v, want nil", mounts)
	}
}
