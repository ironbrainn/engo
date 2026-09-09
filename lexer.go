package main

import (
	"strings"
	"unicode"
)

var noiseWords = map[string]bool {
	"a": true, "an": true, "the"
}