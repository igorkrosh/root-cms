package page

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type fakeTemplates struct {
	content      TemplateContent
	problems     []Problem
	err          error
	currentCalls int
	gotVersionID uuid.UUID
	gotBlocks    []Block
}

func (f *fakeTemplates) Current(context.Context, uuid.UUID, uuid.UUID) (TemplateContent, error) {
	f.currentCalls++
	return f.content, f.err
}

func (f *fakeTemplates) Validate(
	_ context.Context,
	_, templateVersionID uuid.UUID,
	blocks []Block,
) ([]Block, []Problem, error) {
	f.gotVersionID = templateVersionID
	f.gotBlocks = blocks
	return blocks, f.problems, nil
}

func TestCreateFromTemplateInstantiatesSlots(t *testing.T) {
	templateID := uuid.New()
	versionID := uuid.New()
	store := &fakeStore{detail: PageDetail{Page: Page{ID: uuid.New()}}}
	templates := &fakeTemplates{content: TemplateContent{
		TemplateVersionID: versionID,
		Layout:            "base",
		Blocks: []Block{{
			ID:     "a",
			SlotID: "intro",
			Type:   "hero",
			Props:  map[string]any{"heading": "Hi"},
		}},
	}}
	svc := NewService(store, &fakeAccess{allowed: true}, &fakeValidator{}, templates)

	_, err := svc.Create(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		"/news/hello",
		"Hello",
		SEO{},
		&templateID,
		nil,
	)

	require.NoError(t, err)
	require.Equal(t, templateID, store.createdPage.TemplateID)
	require.Equal(t, versionID, store.createdVersion.TemplateVersionID)
	require.Equal(t, "base", store.createdVersion.Layout)
	require.Len(t, store.createdVersion.Blocks, 1)
	require.Equal(t, "intro", store.createdVersion.Blocks[0].SlotID)
	require.Equal(t, 1, templates.currentCalls)
}

func TestCreateFromTemplateValidatesProvidedBlocks(t *testing.T) {
	templateID := uuid.New()
	versionID := uuid.New()
	store := &fakeStore{detail: PageDetail{Page: Page{ID: uuid.New()}}}
	templates := &fakeTemplates{content: TemplateContent{
		TemplateVersionID: versionID,
		Layout:            "base",
		Blocks:            []Block{},
	}}
	svc := NewService(store, &fakeAccess{allowed: true}, &fakeValidator{}, templates)
	blocks := []Block{{
		ID:     "a",
		SlotID: "intro",
		Type:   "hero",
		Props:  map[string]any{"heading": "Hi"},
	}}

	_, err := svc.Create(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		"/news/hello",
		"Hello",
		SEO{},
		&templateID,
		blocks,
	)

	require.NoError(t, err)
	require.Equal(t, versionID, templates.gotVersionID)
	require.Equal(t, blocks, templates.gotBlocks)
}

func TestCreateRejectsUnknownTemplate(t *testing.T) {
	templateID := uuid.New()
	templates := &fakeTemplates{err: ErrTemplateNotFound}
	svc := NewService(
		&fakeStore{},
		&fakeAccess{allowed: true},
		&fakeValidator{},
		templates,
	)

	_, err := svc.Create(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		"/news/hello",
		"Hello",
		SEO{},
		&templateID,
		nil,
	)

	require.ErrorIs(t, err, ErrTemplateNotFound)
}

func TestSaveVersionUsesPinnedTemplateVersion(t *testing.T) {
	pinned := uuid.New()
	store := &fakeStore{ver: Version{
		ID:                uuid.New(),
		TemplateVersionID: pinned,
		Layout:            "base",
		Name:              "v1",
	}}
	templates := &fakeTemplates{}
	svc := NewService(store, &fakeAccess{allowed: true}, &fakeValidator{}, templates)
	blocks := []Block{{
		ID:     "a",
		SlotID: "intro",
		Type:   "hero",
		Props:  map[string]any{"heading": "Hi"},
	}}

	_, err := svc.SaveVersion(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		uuid.New(),
		store.ver.ID,
		"Hello",
		SEO{},
		blocks,
		nil,
		1,
	)

	require.NoError(t, err)
	require.Equal(t, pinned, templates.gotVersionID)
	require.Equal(t, blocks, store.savedVersion.Blocks)
}

func TestCreateBlankVersionOnBoundPageUsesCurrentTemplate(t *testing.T) {
	templateID := uuid.New()
	versionID := uuid.New()
	store := &fakeStore{detail: PageDetail{Page: Page{TemplateID: templateID}}}
	templates := &fakeTemplates{content: TemplateContent{
		TemplateVersionID: versionID,
		Layout:            "base",
		Blocks: []Block{{
			ID:     "a",
			SlotID: "intro",
			Type:   "hero",
			Props:  map[string]any{"heading": "Hi"},
		}},
	}}
	svc := NewService(store, &fakeAccess{allowed: true}, &fakeValidator{}, templates)

	created, err := svc.CreateVersion(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		uuid.New(),
		nil,
		"Hello",
		SEO{},
		nil,
		"",
	)

	require.NoError(t, err)
	require.Equal(t, versionID, created.TemplateVersionID)
	require.Equal(t, "base", created.Layout)
	require.Len(t, created.Blocks, 1)
	require.Equal(t, "intro", created.Blocks[0].SlotID)
}
