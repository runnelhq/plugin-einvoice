package detect

import (
	"regexp"
	"strings"
)

// Profiles.
const (
	ProfileXRechnung = "XRECHNUNG"
	ProfileEN16931   = "EN16931"
	ProfileBasic     = "BASIC"
	ProfileBasicWL   = "BASICWL"
	ProfileMinimum   = "MINIMUM"
	ProfileExtended  = "EXTENDED"
	ProfilePeppol    = "PEPPOL"
	ProfileUnknown   = "UNKNOWN"
)

// Standards.
const (
	StandardXRechnung = "XRechnung"
	StandardFacturX   = "ZUGFeRD/Factur-X"
	StandardPeppol    = "Peppol BIS Billing"
	StandardEN16931   = "EN 16931"
)

// Profile is what the identifier of the specification (BT-24) says.
type Profile struct {
	Name     string
	Standard string
	Version  string // e.g. 3.0 for XRechnung; empty where the identifier has none
	// EInvoice is false for profiles that are no e-invoice after EN 16931 (and the German
	// UStG): MINIMUM and BASIC WL carry only some data of the invoice.
	EInvoice bool
	// Extension is true for XRechnung with the extension of KoSIT.
	Extension bool
	Warnings  []string
}

// Current versions; others are read with a warning.
const (
	currentXRechnung = "3.0"
	currentPeppol    = "3.0"
)

const (
	en16931   = "urn:cen.eu:en16931:2017"
	compliant = en16931 + "#compliant#"
)

// facturX are the identifiers of ZUGFeRD 2.1 and later (Factur-X 1.0) and of ZUGFeRD 2.0
// (urn:zugferd.de:2p0). The profile EN 16931 has the bare identifier of the standard.
var facturX = map[string]Profile{
	"urn:factur-x.eu:1p0:minimum":                        {Name: ProfileMinimum},
	"urn:factur-x.eu:1p0:basicwl":                        {Name: ProfileBasicWL},
	compliant + "urn:factur-x.eu:1p0:basic":              {Name: ProfileBasic, EInvoice: true},
	en16931:                                              {Name: ProfileEN16931, EInvoice: true},
	en16931 + "#conformant#urn:factur-x.eu:1p0:extended": {Name: ProfileExtended, EInvoice: true},
	"urn:zugferd.de:2p0:minimum":                         {Name: ProfileMinimum, Version: "2.0"},
	"urn:zugferd.de:2p0:basicwl":                         {Name: ProfileBasicWL, Version: "2.0"},
	compliant + "urn:zugferd.de:2p0:basic":               {Name: ProfileBasic, Version: "2.0", EInvoice: true},
	en16931 + "#conformant#urn:zugferd.de:2p0:extended":  {Name: ProfileExtended, Version: "2.0", EInvoice: true},
}

var (
	xrechnungID = regexp.MustCompile(`^` + regexp.QuoteMeta(compliant) + `urn:(?:xeinkauf\.de|xoev-de):kosit:(?:standard:)?xrechnung_(\d+\.\d+)(#.*)?$`)
	peppolID    = regexp.MustCompile(`^` + regexp.QuoteMeta(compliant) + `urn:fdc:peppol\.eu:2017:poacc:billing:(\d+\.\d+)$`)
)

// ProfileOf interprets the identifier of the specification (BT-24).
func ProfileOf(id string) Profile {
	id = strings.TrimSpace(id)
	if p, ok := facturX[id]; ok {
		p.Standard = StandardFacturX
		if !p.EInvoice {
			p.Warnings = append(p.Warnings, "the profile "+p.Name+" is no e-invoice after EN 16931 (it carries only part of the invoice); in Germany it does not count as an e-invoice")
		}
		if p.Name == ProfileExtended {
			p.Warnings = append(p.Warnings, "the profile EXTENDED has fields beyond EN 16931; only the fields of EN 16931 are read")
		}
		return p
	}
	if m := xrechnungID.FindStringSubmatch(id); m != nil {
		p := Profile{Name: ProfileXRechnung, Standard: StandardXRechnung, Version: m[1], EInvoice: true}
		p.Extension = strings.Contains(m[2], ":kosit:extension:xrechnung_")
		p.Warnings = versionWarnings("XRechnung", p.Version, currentXRechnung)
		if p.Extension {
			p.Warnings = append(p.Warnings, "the invoice uses the extension of XRechnung; only the fields of EN 16931 are read")
		}
		return p
	}
	if m := peppolID.FindStringSubmatch(id); m != nil {
		p := Profile{Name: ProfilePeppol, Standard: StandardPeppol, Version: m[1], EInvoice: true}
		p.Warnings = versionWarnings("Peppol BIS Billing", p.Version, currentPeppol)
		return p
	}
	if strings.HasPrefix(id, compliant) || strings.HasPrefix(id, en16931+"#conformant#") {
		return Profile{Name: ProfileEN16931, Standard: StandardEN16931, EInvoice: true, Warnings: []string{
			"the specification " + id + " is not known in detail; it is read as EN 16931",
		}}
	}
	return Profile{Name: ProfileUnknown}
}

func versionWarnings(name, version, current string) []string {
	switch c := compareVersions(version, current); {
	case c < 0:
		return []string{name + " " + version + " is outdated (current: " + current + ")"}
	case c > 0:
		return []string{name + " " + version + " is newer than the versions this plugin knows (up to " + current + "); it is read like " + current}
	}
	return nil
}

// compareVersions compares versions "major.minor" with numbers of at most a few digits.
func compareVersions(a, b string) int {
	am, an, _ := strings.Cut(a, ".")
	bm, bn, _ := strings.Cut(b, ".")
	if c := compareNumbers(am, bm); c != 0 {
		return c
	}
	return compareNumbers(an, bn)
}

func compareNumbers(a, b string) int {
	a = strings.TrimLeft(a, "0")
	b = strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(a, b)
}
