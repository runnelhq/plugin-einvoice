// Command einvoice is the Runnel plugin "einvoice": it reads and checks electronic invoices
// after EN 16931 (XRechnung, ZUGFeRD/Factur-X, Peppol BIS) in their XML syntaxes CII and UBL.
// Runnel starts it; see README.md. The building blocks follow step by step (docs/PLAN.md).
package main

import (
	runnel "github.com/runnelhq/sdk-go"
)

// version must match version in einvoice.plugin.yaml (checked by a test).
const version = "0.1.0-rc.1"

func newPlugin() *runnel.Plugin {
	p := runnel.New("einvoice", version)
	addDetect(p)
	addRead(p)
	addCheck(p)
	addTransforms(p)
	return p
}

func main() { newPlugin().Main() }
