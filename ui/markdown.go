package ui

import (
	"strconv"

	"charm.land/glamour/v2/ansi"
	glamourstyles "charm.land/glamour/v2/styles"
)

// Chroma styles take only hex colors. Chroma's terminal16 formatter turns these
// values back into ANSI colors 0 to 15.
var basicHex = [16]string{
	"#000000", "#7f0000", "#007f00", "#7f7fe0", "#00007f", "#7f007f", "#007f7f", "#e5e5e5",
	"#555555", "#ff0000", "#00ff00", "#ffff00", "#0000ff", "#ff00ff", "#00ffff", "#ffffff",
}

func markdownStyle() ansi.StyleConfig {
	// This copy shares its pointers with glamour's global style. Assign new
	// pointers, and never change the values that the shared ones point to.
	s := glamourstyles.DarkStyleConfig

	s.Document.Color = nil

	s.Heading.Color = new(accentColor)
	s.H1.Color = new(accentColor)
	s.H1.BackgroundColor = nil
	s.H6.Color = new(mutedColor)

	s.HorizontalRule.Color = new(mutedColor)

	s.LinkText.Color = new(infoColor)
	s.LinkText.Bold = nil
	s.LinkText.Underline = new(true)
	s.Link.Color = new(mutedColor)
	s.Link.Underline = nil

	s.Image.Color = new(infoColor)
	s.ImageText.Color = new(mutedColor)

	s.Code.Color = new(infoColor)
	s.Code.BackgroundColor = nil

	s.CodeBlock.Color = new(mutedColor)
	s.CodeBlock.Chroma = &ansi.Chroma{
		Error:               chromaColor(errorColor),
		Comment:             chromaColor(mutedColor),
		CommentPreproc:      chromaColor(mutedColor),
		Keyword:             chromaColor(accentColor),
		KeywordReserved:     chromaColor(accentColor),
		KeywordNamespace:    chromaColor(accentColor),
		KeywordType:         chromaColor(accentColor),
		LiteralNumber:       chromaColor(infoColor),
		LiteralString:       chromaColor(infoColor),
		LiteralStringEscape: chromaColor(infoColor),
	}

	return s
}

func chromaHex(index string) string {
	i, err := strconv.Atoi(index)
	if err != nil || i < 0 || i >= len(basicHex) {
		return ""
	}
	return basicHex[i]
}

func chromaColor(index string) ansi.StylePrimitive {
	return ansi.StylePrimitive{Color: new(chromaHex(index))}
}
