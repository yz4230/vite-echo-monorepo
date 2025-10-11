package handlers

import (
	"context"
	"slices"
	"sync/atomic"

	"github.com/yz4230/vite-echo-monorepo/api"
)

type PetstoreHandler struct {
	latestID *atomic.Int64
	db       map[int64]*api.Pet
}

func NewPetstoreHandler() api.Handler {
	return &PetstoreHandler{
		latestID: &atomic.Int64{},
		db:       make(map[int64]*api.Pet),
	}
}

// PetsCreate implements api.Handler.
func (p *PetstoreHandler) PetsCreate(ctx context.Context, req *api.CreatePet) (*api.Pet, error) {
	id := p.latestID.Add(1)
	pet := &api.Pet{
		ID:        id,
		Name:      req.Name,
		PhotoUrls: req.PhotoUrls,
		Tags:      req.Tags,
		Status:    req.Status,
	}
	p.db[id] = pet
	return pet, nil
}

// PetsDelete implements api.Handler.
func (p *PetstoreHandler) PetsDelete(ctx context.Context, params api.PetsDeleteParams) (api.PetsDeleteRes, error) {
	if _, ok := p.db[params.ID]; !ok {
		return &api.PetsDeleteNotFound{}, nil
	}
	delete(p.db, params.ID)
	return &api.PetsDeleteNoContent{}, nil
}

// PetsGet implements api.Handler.
func (p *PetstoreHandler) PetsGet(ctx context.Context, params api.PetsGetParams) (api.PetsGetRes, error) {
	if pet, ok := p.db[params.ID]; ok {
		return pet, nil
	}
	return &api.PetsGetNotFound{}, nil
}

// PetsList implements api.Handler.
func (p *PetstoreHandler) PetsList(ctx context.Context) ([]api.Pet, error) {
	pets := make([]api.Pet, 0, len(p.db))
	for _, pet := range p.db {
		pets = append(pets, *pet)
	}
	slices.SortFunc(pets, func(a, b api.Pet) int { return int(a.ID - b.ID) })
	return pets, nil
}

// PetsUpdate implements api.Handler.
func (p *PetstoreHandler) PetsUpdate(ctx context.Context, req *api.UpdatePet, params api.PetsUpdateParams) (api.PetsUpdateRes, error) {
	if pet, ok := p.db[params.ID]; ok {
		pet = &api.Pet{
			ID:        params.ID,
			Name:      req.Name,
			PhotoUrls: req.PhotoUrls,
			Tags:      req.Tags,
			Status:    req.Status,
		}
		p.db[params.ID] = pet
		return pet, nil
	}
	return &api.PetsUpdateNotFound{}, nil
}
