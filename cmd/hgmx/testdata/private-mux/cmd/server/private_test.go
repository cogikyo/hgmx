package main

import (
	"testing"

	"github.com/cogikyo/hgmx/private"
)

func TestPrivate(t *testing.T) {
	private.Test(t, private.Site{})
}
