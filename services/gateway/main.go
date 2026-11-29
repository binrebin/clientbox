// Command gateway is an M0 skeleton: it serves health endpoints only.
package main

import "github.com/voicecrm/voicecrm/libs/go/health"

func main() { health.Main("gateway", "8081") }
