// Package svg validates an SVG upload against a small allowlist of drawing
// elements and attributes. Anything else — scripts, event handlers, embedded
// HTML, styles and external references — is rejected rather than stripped, so
// a stored file cannot run script when a browser opens it directly.
package svg

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	namespace      = "http://www.w3.org/2000/svg"
	xlinkNamespace = "http://www.w3.org/1999/xlink"
	xmlNamespace   = "http://www.w3.org/XML/1998/namespace"

	// maxElements caps a document so one upload cannot spend the parser on
	// millions of empty shapes.
	maxElements = 50000
)

// ErrInvalid reports an SVG with content outside the allowlist.
var ErrInvalid = errors.New("the SVG contains content that is not allowed")

var elements = map[string]bool{
	"svg": true, "g": true, "defs": true, "symbol": true, "use": true,
	"title": true, "desc": true,
	"path": true, "rect": true, "circle": true, "ellipse": true,
	"line": true, "polyline": true, "polygon": true,
	"text": true, "tspan": true,
	"linearGradient": true, "radialGradient": true, "stop": true,
	"clipPath": true, "mask": true, "pattern": true,
}

var attributes = map[string]bool{
	// Geometry.
	"d": true, "x": true, "y": true, "x1": true, "y1": true, "x2": true, "y2": true,
	"cx": true, "cy": true, "r": true, "rx": true, "ry": true,
	"width": true, "height": true, "points": true, "pathLength": true,
	// Viewport.
	"viewBox": true, "preserveAspectRatio": true,
	// Paint.
	"fill": true, "fill-opacity": true, "fill-rule": true,
	"stroke": true, "stroke-width": true, "stroke-opacity": true,
	"stroke-linecap": true, "stroke-linejoin": true, "stroke-miterlimit": true,
	"stroke-dasharray": true, "stroke-dashoffset": true,
	"opacity": true, "color": true,
	"transform": true, "transform-origin": true,
	// Identity and references.
	"id": true, "class": true, "href": true,
	"clip-path": true, "clip-rule": true, "clipPathUnits": true,
	"mask": true, "maskUnits": true,
	// Gradients.
	"offset": true, "stop-color": true, "stop-opacity": true,
	"gradientUnits": true, "gradientTransform": true, "spreadMethod": true,
	"fx": true, "fy": true, "fr": true,
	// Text.
	"font-family": true, "font-size": true, "font-weight": true, "font-style": true,
	"font-variant": true, "letter-spacing": true, "word-spacing": true,
	"text-anchor": true, "dominant-baseline": true, "alignment-baseline": true,
	"text-decoration": true, "direction": true, "unicode-bidi": true,
	"writing-mode": true, "dx": true, "dy": true, "rotate": true,
	"textLength": true, "lengthAdjust": true,
	// Rendering.
	"vector-effect": true, "paint-order": true, "shape-rendering": true,
	"color-interpolation": true, "overflow": true,
}

var paintRefs = map[string]bool{
	"fill": true, "stroke": true, "clip-path": true, "mask": true,
}

// Validate reads an SVG document and returns nil when every element and
// attribute is allowed. It never returns the contents: the caller stores the
// original bytes after a successful check.
func Validate(document io.Reader) error {
	decoder := xml.NewDecoder(document)
	elementsSeen := 0
	rooted := false

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalid, err)
		}

		switch token := token.(type) {
		case xml.StartElement:
			if !rooted {
				if token.Name.Local != "svg" {
					return fmt.Errorf("%w: the root element is not svg", ErrInvalid)
				}
				rooted = true
			}
			if !elements[token.Name.Local] || !knownNamespace(token.Name.Space) {
				return fmt.Errorf("%w: element %q", ErrInvalid, token.Name.Local)
			}
			for _, attribute := range token.Attr {
				if err := allowedAttribute(attribute); err != nil {
					return err
				}
			}
			if elementsSeen++; elementsSeen > maxElements {
				return fmt.Errorf("%w: too many elements", ErrInvalid)
			}
		case xml.Directive:
			return fmt.Errorf("%w: a document type is not allowed", ErrInvalid)
		case xml.ProcInst:
			if !strings.EqualFold(token.Target, "xml") {
				return fmt.Errorf("%w: processing instruction %q", ErrInvalid, token.Target)
			}
		case xml.CharData, xml.Comment, xml.EndElement:
			// Text, comments and closing tags carry nothing executable.
		}
	}

	if !rooted {
		return fmt.Errorf("%w: the document has no svg element", ErrInvalid)
	}

	return nil
}

func knownNamespace(space string) bool {
	return space == "" || space == namespace
}

func allowedAttribute(attribute xml.Attr) error {
	if attribute.Name.Local == "xmlns" || attribute.Name.Space == "xmlns" {
		return nil
	}
	if attribute.Name.Space == xlinkNamespace && attribute.Name.Local == "href" {
		return localReference(attribute)
	}
	if attribute.Name.Space == xmlNamespace {
		switch attribute.Name.Local {
		case "space", "lang":
			return nil
		}
		return fmt.Errorf("%w: attribute %q", ErrInvalid, attribute.Name.Local)
	}
	if attribute.Name.Space != "" || !attributes[attribute.Name.Local] {
		return fmt.Errorf("%w: attribute %q", ErrInvalid, attribute.Name.Local)
	}
	if attribute.Name.Local == "href" {
		return localReference(attribute)
	}
	if paintRefs[attribute.Name.Local] {
		for rest := attribute.Value; ; {
			index := strings.Index(rest, "url(")
			if index < 0 {
				break
			}
			if !strings.HasPrefix(rest[index+len("url("):], "#") {
				return fmt.Errorf("%w: external reference in %q", ErrInvalid, attribute.Name.Local)
			}
			rest = rest[index+len("url("):]
		}
	}

	return nil
}

func localReference(attribute xml.Attr) error {
	if strings.HasPrefix(strings.TrimSpace(attribute.Value), "#") {
		return nil
	}

	return fmt.Errorf("%w: external reference in %q", ErrInvalid, attribute.Name.Local)
}
