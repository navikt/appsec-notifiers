package main

import (
	"context"

	"github.com/navikt/appsec-notifiers/internal/cmd/secadvnotifier"
)

func main() {
	secadvnotifier.Run(context.Background())
}
