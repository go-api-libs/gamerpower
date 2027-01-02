package ir

import (
	"net/http"
	"slices"
	"strings"

	"github.com/MarkRosemaker/openapi"
)

// successTypes are the media types of a success the client reads, each once.
func (rs Responses) successTypes() []string {
	var types []string

	for _, r := range rs {
		switch {
		case !r.IsSuccess:
		case r.Answer != nil:
			for _, v := range r.Answer.Variants {
				types = append(types, v.ContentType)
			}
		case r.ContentType != "":
			types = append(types, r.ContentType)
		}
	}

	slices.Sort(types)

	return slices.Compact(types)
}

// chosenBy reports whether p is an Accept header by which a caller chooses between the media types of a success.
func (rs Responses) chosenBy(p *openapi.Parameter) bool {
	return p.In == openapi.ParameterLocationHeader && http.CanonicalHeaderKey(p.Name) == "Accept" && len(rs.successTypes()) > 1
}

// Accept is the media type the client asks for: the one a success comes in, or "" where it comes in none or in
// several. It is "" too for a range, for JSON by another name, see extensionJSON, as an API that calls it text/html may
// answer a request for that with a page, and for bytes or a stream: the type of a file is what comes in the end, often
// from another host, and an API may refuse to be asked for it.
func (op Operation) Accept() string {
	types := op.Responses.successTypes()
	if len(types) != 1 || strings.Contains(types[0], "*") || slices.ContainsFunc(op.Responses, func(r Response) bool {
		return r.IsSuccess && r.Answer == nil &&
			(r.IsRawBytes || r.IsStream || r.IsJSON() && !strings.Contains(r.ContentType, "json"))
	}) {
		return ""
	}

	return types[0]
}
