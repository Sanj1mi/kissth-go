// Package domain holds the types shared by every layer. It imports nothing
// from the rest of the project.
package domain

// Scheme is a colour scheme in the format Caelestia keeps in
// ~/.local/state/caelestia/scheme.json. Colours maps a role to a hex value
// without the leading '#'.
type Scheme struct {
	Name    string            `json:"name"`
	Flavour string            `json:"flavour"`
	Mode    string            `json:"mode"`
	Variant string            `json:"variant"`
	Colours map[string]string `json:"colours"`
}

// Our own scheme lives at <schemes dir>/Name/Flavour/<mode>.txt.
const (
	Name    = "kissth"
	Flavour = "auto"
)
