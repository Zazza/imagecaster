package main

import (
	"errors"

	"github.com/Zazza/imagecaster/internal/config"
	"github.com/Zazza/imagecaster/internal/mcp"
	"github.com/Zazza/imagecaster/internal/queue"
	"github.com/Zazza/imagecaster/internal/stylist"
)

type collectingStylistQueue struct{ items []queue.BatchItem }

func (q *collectingStylistQueue) EnqueueLabeled(kind queue.JobType, params any, source, label string) (int64, error) {
	if _, ok := params.(mcp.ShootFrameParams); !ok {
		return 0, errors.New("неизвестные параметры кадра")
	}
	q.items = append(q.items, queue.BatchItem{Type: kind, Params: params, Source: source, Label: label})
	return int64(len(q.items)), nil
}

func (a *App) collectionService() (*stylistCollectionService, error) {
	if a.presets == nil || a.queueSvc == nil {
		return nil, errStylistNoDB
	}
	a.collectionOnce.Do(func() {
		a.collection = newStylistCollectionService(a.presets, a.queueSvc, a.StylistSuggest, func(req StylistShootRequest) ([]queue.BatchItem, error) {
			ctx, cancel := a.peopleCtx(stylistPagePeopleWait)
			defer cancel()
			q := &collectingStylistQueue{}
			_, err := stylistShoot(ctx, a.peopleSvc(), appPipelines{a.presets}, q, sdNotLocal(a.config), req)
			return q.items, err
		})
		a.collection.queued = true
	})
	return a.collection, nil
}

func (a *App) collectionLocal() error {
	if a.config == nil || llmNotLocal(a.config) {
		return errors.New("автоподбор доступен только с локальным ИИ")
	}
	return nil
}

func (a *App) StylistCollectionStart(req StylistCollectionRequest) (*StylistCollection, error) {
	if err := a.collectionLocal(); err != nil {
		return nil, err
	}
	if len(req.Shoot.Garment) > config.MaxImageBase64Len {
		return nil, config.ImageTooLarge("image")
	}
	s, err := a.collectionService()
	if err != nil {
		return nil, err
	}
	req.SessionID = 0
	if req.Shoot.Garment != "" {
		req.Shoot.Garment, err = shrinkGarment(req.Shoot.Garment)
		if err != nil {
			return nil, err
		}
	}
	return s.Start(req)
}

func (a *App) StylistCollectionGet() (*StylistCollection, error) {
	s, err := a.collectionService()
	if err != nil {
		return nil, err
	}
	return s.Get()
}

func (a *App) StylistCollectionClear() error {
	s, err := a.collectionService()
	if err != nil {
		return err
	}
	return s.Clear()
}
func (a *App) StylistCollectionPause() (*StylistCollection, error) {
	s, err := a.collectionService()
	if err != nil {
		return nil, err
	}
	return s.Pause()
}
func (a *App) StylistCollectionResume() (*StylistCollection, error) {
	if err := a.collectionLocal(); err != nil {
		return nil, err
	}
	s, err := a.collectionService()
	if err != nil {
		return nil, err
	}
	return s.Resume()
}
func (a *App) StylistCollectionUpdateItem(id int, revision int64, plan stylist.SuggestResult) (*StylistCollection, error) {
	s, err := a.collectionService()
	if err != nil {
		return nil, err
	}
	return s.UpdateItem(id, revision, plan)
}
func (a *App) StylistCollectionDeleteItem(id int, revision int64) (*StylistCollection, error) {
	s, err := a.collectionService()
	if err != nil {
		return nil, err
	}
	return s.DeleteItem(id, revision)
}
func (a *App) StylistCollectionRegenerateItem(id int, revision int64) (*StylistCollection, error) {
	if err := a.collectionLocal(); err != nil {
		return nil, err
	}
	s, err := a.collectionService()
	if err != nil {
		return nil, err
	}
	return s.RegenerateItem(id, revision)
}
func (a *App) StylistCollectionLaunch(revision int64) ([]int64, error) {
	s, err := a.collectionService()
	if err != nil {
		return nil, err
	}
	if sdNotLocal(a.config) {
		return nil, errStylistPageNotLocal
	}
	return s.Launch(revision)
}
