package domain

import (
	"regexp"
	"slices"
)

// Look is what the penguin of an agent wears: one piece in each part of the body.
type Look struct {
	Head   string `json:"head"`
	Face   string `json:"face"`
	Neck   string `json:"neck"`
	Outfit string `json:"outfit"`
	Hand   string `json:"hand"`
	// Tints has the color of a piece, by part. A part that is absent keeps the original color.
	Tints map[string]string `json:"tints,omitempty"`
}

// Pieces the interface knows how to draw.
var lookPieces = map[string][]string{
	"head":   {"none", "beanie", "cap", "trapper", "detective", "chef", "crown", "beret", "hardhat", "gradcap", "visor", "headphones"},
	"face":   {"none", "glasses", "round", "sunglasses", "goggles", "monocle"},
	"neck":   {"none", "scarf", "bandana", "tie", "badge", "bowtie"},
	"outfit": {"none", "hoodie", "puffer", "vest", "labcoat", "overalls", "suit"},
	"hand":   {"mug", "none", "magnifier", "clipboard", "brush", "wrench", "megaphone"},
}

var tintFormat = regexp.MustCompile(`^#[0-9a-f]{6}$`)

func (l Look) validate() error {
	for part, piece := range map[string]string{"head": l.Head, "face": l.Face, "neck": l.Neck, "outfit": l.Outfit, "hand": l.Hand} {
		if !slices.Contains(lookPieces[part], piece) {
			return invalid("look", "unknown piece for the "+part)
		}
	}
	for part, tint := range l.Tints {
		if lookPieces[part] == nil || !tintFormat.MatchString(tint) {
			return invalid("look", "unknown color of a piece")
		}
	}
	return nil
}
