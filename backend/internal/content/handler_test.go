package content

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"root-cms/internal/shared/httpx"
	"root-cms/internal/shared/oapi"
)

func TestListComponentsIncludesLayouts(t *testing.T) {
	handler := NewHandler(NewRegistry(), nil)
	ctx := httpx.WithPrincipal(context.Background(), httpx.Principal{
		UserID: uuid.New(),
	})

	response, err := handler.ListComponents(ctx, oapi.ListComponentsRequestObject{})
	require.NoError(t, err)

	body, ok := response.(oapi.ListComponents200JSONResponse)
	require.True(t, ok)
	require.NotEmpty(t, body.Items)
	require.Len(t, body.Layouts, 1)
	require.Equal(t, "base", body.Layouts[0].Name)
	require.Equal(t, "Base", body.Layouts[0].Title)
}
