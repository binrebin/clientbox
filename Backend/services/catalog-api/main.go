// Command catalog-api is an M0 skeleton: it serves health endpoints only.
package main

import "github.com/voicecrm/voicecrm/libs/go/health"

func main() { health.Main("catalog-api", "8085") }
