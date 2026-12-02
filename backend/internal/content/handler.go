package content

import (
	"context"

	"root-cms/internal/shared/httpx"
	"root-cms/internal/shared/oapi"
)

// Handler implements the content endpoints of the generated contract.
type Handler struct {
	registry *Registry
}

// NewHandler binds the handler to the registry.
func NewHandler(registry *Registry) *Handler {
	return &Handler{registry: registry}
}

// ListComponents returns the available block types for discovery.
func (h *Handler) ListComponents(
	ctx context.Context,
	_ oapi.ListComponentsRequestObject,
) (oapi.ListComponentsResponseObject, error) {
	if _, ok := httpx.PrincipalFromContext(ctx); !ok {
		return oapi.ListComponents401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	items := make([]oapi.Component, 0, len(h.registry.Components()))
	for _, component := range h.registry.Components() {
		description := component.Description
		items = append(items, oapi.Component{
			Type:        component.Type,
			Title:       component.Title,
			Description: &description,
			Schema:      component.Schema,
			Example:     component.Example,
		})
	}

	return oapi.ListComponents200JSONResponse(oapi.ComponentList{Items: items}), nil
}

func apiError(code, message string) oapi.Error {
	return oapi.Error{Code: code, Message: message}
}
