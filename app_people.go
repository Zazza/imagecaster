package main

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Zazza/imagecaster/internal/people"
	"github.com/Zazza/imagecaster/internal/serverclient"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const peopleCallTimeout = 30 * time.Second

func (a *App) peopleSvc() *people.Service {
	return people.New(a.serverClient, a.serverClient.GetBaseURL, func() string {
		id, err := a.presets.InstallID()
		if err != nil {
			a.log.Warn("people: install id: %s", err)
		}
		return id
	})
}

func (a *App) peopleCtx(timeout time.Duration) (context.Context, context.CancelFunc) {
	base := a.ctx
	if base == nil {
		base = context.Background()
	}
	if timeout <= 0 {
		return context.WithCancel(base)
	}
	return context.WithTimeout(base, timeout)
}

func (a *App) TrainingStatus() string {
	if a.serverClient.GetBaseURL() == "" {
		return "no_server"
	}
	info, err := serverclient.Probe(a.serverClient.GetBaseURL())
	if err != nil {
		return "unreachable"
	}
	for _, f := range info.Features {
		if f == "lora_train" {
			return "ok"
		}
	}
	return "not_installed"
}

func (a *App) InstallServerComponent(key string) error {
	if a.serverClient == nil || a.serverClient.GetBaseURL() == "" {
		return errors.New("server not configured")
	}
	return a.serverClient.Install(key)
}

func (a *App) PickPeopleFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Папка с фото человека"})
}

var facePhotoFilter = runtime.FileFilter{DisplayName: "Images", Pattern: "*.jpg;*.jpeg;*.png;*.webp"}

func (a *App) PickFacePhotos() ([]string, error) {
	return pickedFacePhotos(runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Фото лица человека",
		Filters: []runtime.FileFilter{facePhotoFilter},
	}))
}

func pickedFacePhotos(paths []string, err error) ([]string, error) {
	if err != nil {
		return nil, err
	}
	if paths == nil {
		return []string{}, nil
	}
	return paths, nil
}

func (a *App) TrainPerson(folder, name, display, gender, base string, hold bool) (*serverclient.TrainJob, error) {
	return a.trainPerson(folder, name, display, gender, base, hold, false)
}

func (a *App) TrainPersonReplace(folder, name, display, gender, base string, hold bool) (*serverclient.TrainJob, error) {
	return a.trainPerson(folder, name, display, gender, base, hold, true)
}

func (a *App) trainPerson(folder, name, display, gender, base string, hold, replace bool) (*serverclient.TrainJob, error) {
	if a.serverClient.GetBaseURL() == "" {
		return nil, errors.New("сервер Imagecaster не настроен")
	}
	ctx, cancel := a.peopleCtx(0)
	defer cancel()
	train := a.peopleSvc().Train
	if replace {
		train = a.peopleSvc().TrainReplace
	}
	job, err := train(ctx, folder, name, display, gender, base, hold)
	if err != nil {
		a.log.Warn("people: train %q: %s", name, err)
	}
	return job, err
}

func (a *App) TrainingBases() ([]string, error) {
	ctx, cancel := a.peopleCtx(peopleCallTimeout)
	defer cancel()
	bases, err := a.peopleSvc().Bases(ctx)
	if err != nil {
		a.log.Warn("people: bases: %s", err)
	}
	return bases, err
}

func (a *App) ListTrainingJobs() ([]serverclient.TrainJob, error) {
	ctx, cancel := a.peopleCtx(peopleCallTimeout)
	defer cancel()
	return a.peopleSvc().Jobs(ctx)
}

func (a *App) CancelTraining(id string) (*serverclient.TrainJob, error) {
	ctx, cancel := a.peopleCtx(peopleCallTimeout)
	defer cancel()
	return a.peopleSvc().Cancel(ctx, id)
}

func (a *App) PauseTraining(id string) (*serverclient.TrainJob, error) {
	ctx, cancel := a.peopleCtx(peopleCallTimeout)
	defer cancel()
	return a.peopleSvc().Pause(ctx, id)
}

func (a *App) ResumeTraining(id string) (*serverclient.TrainJob, error) {
	ctx, cancel := a.peopleCtx(peopleCallTimeout)
	defer cancel()
	return a.peopleSvc().Resume(ctx, id)
}

func (a *App) RenamePerson(oldName, newName string) error {
	ctx, cancel := a.peopleCtx(peopleCallTimeout)
	defer cancel()
	svc := a.peopleSvc()
	before, lerr := svc.List(ctx)
	if lerr != nil {
		a.log.Warn("people: rename %q: list before: %s", oldName, lerr)
	}
	if err := svc.Rename(ctx, oldName, newName); err != nil {
		return err
	}
	if a.presets == nil || lerr != nil {
		return nil
	}
	after, aerr := svc.List(ctx)
	if aerr != nil {
		a.log.Warn("people: rename %q: list after: %s", oldName, aerr)
		return nil
	}
	for _, x := range after {
		if strings.EqualFold(x.Name, strings.TrimSpace(newName)) {
			if rerr := followSetKey(a.presets, before, after, oldName, people.Key(x)); rerr != nil {
				a.log.Warn("people: rename %q: photo set: %s", oldName, rerr)
			}
		}
	}
	return nil
}

func (a *App) SetPersonDisplay(name, display string, replace bool) (*serverclient.Person, error) {
	ctx, cancel := a.peopleCtx(peopleCallTimeout)
	defer cancel()
	svc := a.peopleSvc()
	before, lerr := svc.List(ctx)
	if lerr != nil {
		a.log.Warn("people: display %q: list before: %s", name, lerr)
	}
	p, err := svc.SetDisplay(ctx, name, display, replace)
	if err != nil {
		a.log.Warn("people: display %q: %s", name, err)
		return p, err
	}
	if p != nil && a.presets != nil {
		after, aerr := svc.List(ctx)
		if aerr != nil {
			a.log.Warn("people: display %q: list after: %s", name, aerr)
			return p, nil
		}
		if rerr := followSetKey(a.presets, before, after, name, people.Key(*p)); rerr != nil {
			a.log.Warn("people: display %q: photo set: %s", name, rerr)
		}
	}
	return p, nil
}

type setRenamer interface {
	RenamePersonPhotos(oldKey, newKey string) error
}

func followSetKey(st setRenamer, before, after []serverclient.Person, name, newKey string) error {
	oldKey := ""
	for _, b := range before {
		if b.Name == name {
			oldKey = people.Key(b)
		}
	}
	if oldKey == "" || oldKey == newKey {
		return nil
	}
	for _, x := range after {
		if strings.EqualFold(people.Key(x), oldKey) {
			return nil
		}
	}
	return st.RenamePersonPhotos(oldKey, newKey)
}

func (a *App) ListPeople() ([]serverclient.Person, error) {
	if a.serverClient.GetBaseURL() == "" {
		return []serverclient.Person{}, nil
	}
	ctx, cancel := a.peopleCtx(peopleCallTimeout)
	defer cancel()
	return a.peopleSvc().List(ctx)
}

func (a *App) DeletePerson(name string) error {
	ctx, cancel := a.peopleCtx(peopleCallTimeout)
	defer cancel()
	return a.peopleSvc().Delete(ctx, name)
}

func (a *App) AddPersonIdentity(folder, name string) (*serverclient.Person, error) {
	if a.serverClient.GetBaseURL() == "" {
		return nil, errors.New("сервер Imagecaster не настроен")
	}
	ctx, cancel := a.peopleCtx(0)
	defer cancel()
	p, err := a.peopleSvc().AddIdentity(ctx, folder, name)
	if err != nil {
		a.log.Warn("people: identity %q: %s", name, err)
	}
	return p, err
}

func (a *App) AddPersonIdentityFiles(files []string, name string) (*serverclient.Person, error) {
	if a.serverClient.GetBaseURL() == "" {
		return nil, errors.New("сервер Imagecaster не настроен")
	}
	ctx, cancel := a.peopleCtx(0)
	defer cancel()
	p, err := a.peopleSvc().AddIdentityFiles(ctx, files, name)
	if err != nil {
		a.log.Warn("people: identity files %q: %s", name, err)
	}
	return p, err
}

func (a *App) CreatePerson(name, gender, base, display string) (*serverclient.Person, error) {
	if a.serverClient.GetBaseURL() == "" {
		return nil, errors.New("сервер Imagecaster не настроен")
	}
	ctx, cancel := a.peopleCtx(peopleCallTimeout)
	defer cancel()
	p, err := a.peopleSvc().Create(ctx, name, gender, base, display)
	if err != nil {
		a.log.Warn("people: create %q: %s", name, err)
	}
	return p, err
}

func (a *App) PersonWithoutLoraStatus() string {
	if a.serverClient.GetBaseURL() == "" {
		return "no_server"
	}
	info, err := serverclient.Probe(a.serverClient.GetBaseURL())
	if err != nil {
		return "unreachable"
	}
	for _, f := range info.Features {
		if f == "person_without_lora" {
			return "ok"
		}
	}
	return "not_installed"
}

func (a *App) FaceSwapStatus() string {
	if a.serverClient.GetBaseURL() == "" {
		return "no_server"
	}
	info, err := serverclient.Probe(a.serverClient.GetBaseURL())
	if err != nil {
		return "unreachable"
	}
	for _, f := range info.Features {
		if f == "face_swap" {
			return "ok"
		}
	}
	return "not_installed"
}
