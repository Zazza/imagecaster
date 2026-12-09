package people

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/Zazza/imagecaster/internal/lanonly"
	"github.com/Zazza/imagecaster/internal/serverclient"
)

const (
	MinPhotos         = 10
	MaxPhotos         = 100
	MinIdentityPhotos = 5
)

var (
	ErrNotLocal           = errors.New("сервер не в локальной сети: фото людей отправляются только на локальный сервер")
	ErrPhotoCount         = errors.New("в папке должно быть от 10 до 100 фото (jpg, png, webp)")
	ErrIdentityCount      = errors.New("в папке должно быть от 5 до 100 фото (jpg, png, webp)")
	ErrIdentityFilesCount = fmt.Errorf("выберите от %d до %d фото (jpg, png, webp)", MinIdentityPhotos, MaxPhotos)
	ErrTooFewFaces        = errors.New("на фото мало чётко видных лиц: нужно хотя бы несколько фото, где лицо крупно и смотрит в камеру")
	ErrNoFaceModels       = errors.New("на сервере не установлены модели подмены лица: скачайте их в каталоге, раздел «Подмена лица»")
)

var photoExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}

type API interface {
	SubmitTraining(ctx context.Context, r serverclient.TrainRequest) (*serverclient.TrainJob, error)
	TrainingJobs(ctx context.Context, client string) ([]serverclient.TrainJob, error)
	CancelTraining(ctx context.Context, id string) (*serverclient.TrainJob, error)
	PauseTraining(ctx context.Context, id string) (*serverclient.TrainJob, error)
	ResumeTraining(ctx context.Context, id string) (*serverclient.TrainJob, error)
	RenamePerson(ctx context.Context, oldName, newName string) (*serverclient.Person, error)
	SetPersonDisplay(ctx context.Context, name, display string, replace bool) (*serverclient.Person, error)
	People(ctx context.Context) ([]serverclient.Person, error)
	DeletePerson(ctx context.Context, name string) error
	UploadIdentity(ctx context.Context, name string, photos []string) (*serverclient.Person, error)
	TrainingBases(ctx context.Context) ([]string, error)
	RollbackPerson(ctx context.Context, name string) (*serverclient.Person, error)
	CreatePerson(ctx context.Context, name, gender, base, display string) (*serverclient.Person, error)
}

type Service struct {
	api       API
	serverURL func() string
	installID func() string
}

func New(api API, serverURL func() string, installID func() string) *Service {
	return &Service{api: api, serverURL: serverURL, installID: installID}
}

func CollectPhotos(dir string) ([]string, error) {
	out, err := listPhotos(dir)
	if err != nil {
		return nil, err
	}
	if len(out) < MinPhotos || len(out) > MaxPhotos {
		return nil, fmt.Errorf("%w: найдено %d", ErrPhotoCount, len(out))
	}
	return out, nil
}

func listPhotos(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !e.Type().IsRegular() || !photoExts[strings.ToLower(filepath.Ext(e.Name()))] {
			continue
		}
		out = append(out, filepath.Join(dir, e.Name()))
	}
	sort.Strings(out)
	return out, nil
}

func photoFiles(files []string) []string {
	var out []string
	for _, f := range files {
		info, err := os.Lstat(f)
		if err != nil || !info.Mode().IsRegular() || !photoExts[strings.ToLower(filepath.Ext(f))] {
			continue
		}
		out = append(out, f)
	}
	sort.Strings(out)
	return slices.Compact(out)
}

func (s *Service) local() bool {
	u := s.serverURL()
	return lanonly.IsLocalURL(u) && !lanonly.ViaProxy(u)
}

func (s *Service) Train(ctx context.Context, folder, name, display, gender, base string, hold bool) (*serverclient.TrainJob, error) {
	return s.train(ctx, folder, name, display, gender, base, hold, false)
}

func (s *Service) TrainReplace(ctx context.Context, folder, name, display, gender, base string, hold bool) (*serverclient.TrainJob, error) {
	return s.train(ctx, folder, name, display, gender, base, hold, true)
}

func (s *Service) train(ctx context.Context, folder, name, display, gender, base string, hold, replace bool) (*serverclient.TrainJob, error) {
	if !s.local() {
		return nil, ErrNotLocal
	}
	photos, err := CollectPhotos(folder)
	if err != nil {
		return nil, err
	}
	id := s.installID()
	name = strings.ToLower(strings.TrimSpace(name))
	return s.api.SubmitTraining(ctx, serverclient.TrainRequest{
		Name:           name,
		Gender:         gender,
		Base:           base,
		Client:         id,
		ClientRef:      id + ":train:" + name,
		DisplayName:    strings.Join(strings.Fields(display), " "),
		DisplayReplace: replace,
		Hold:           hold,
		Photos:         photos,
	})
}

func (s *Service) Jobs(ctx context.Context) ([]serverclient.TrainJob, error) {
	return s.api.TrainingJobs(ctx, s.installID())
}

func (s *Service) Cancel(ctx context.Context, id string) (*serverclient.TrainJob, error) {
	return s.api.CancelTraining(ctx, id)
}

func (s *Service) Pause(ctx context.Context, id string) (*serverclient.TrainJob, error) {
	return s.api.PauseTraining(ctx, id)
}

func (s *Service) Resume(ctx context.Context, id string) (*serverclient.TrainJob, error) {
	return s.api.ResumeTraining(ctx, id)
}

func (s *Service) Rename(ctx context.Context, oldName, newName string) error {
	_, err := s.api.RenamePerson(ctx, oldName, strings.ToLower(strings.TrimSpace(newName)))
	return err
}

func (s *Service) SetDisplay(ctx context.Context, name, display string, replace bool) (*serverclient.Person, error) {
	return s.api.SetPersonDisplay(ctx, name, strings.Join(strings.Fields(display), " "), replace)
}

func (s *Service) List(ctx context.Context) ([]serverclient.Person, error) {
	return s.api.People(ctx)
}

func (s *Service) Delete(ctx context.Context, name string) error {
	return s.api.DeletePerson(ctx, name)
}

func (s *Service) Bases(ctx context.Context) ([]string, error) {
	return s.api.TrainingBases(ctx)
}

func (s *Service) AddIdentity(ctx context.Context, folder, name string) (*serverclient.Person, error) {
	if !s.local() {
		return nil, ErrNotLocal
	}
	photos, err := listPhotos(folder)
	if err != nil {
		return nil, err
	}
	if len(photos) < MinIdentityPhotos || len(photos) > MaxPhotos {
		return nil, fmt.Errorf("%w: найдено %d", ErrIdentityCount, len(photos))
	}
	return s.uploadIdentity(ctx, name, photos)
}

func (s *Service) AddIdentityFiles(ctx context.Context, files []string, name string) (*serverclient.Person, error) {
	if !s.local() {
		return nil, ErrNotLocal
	}
	photos := photoFiles(files)
	if len(photos) < MinIdentityPhotos || len(photos) > MaxPhotos {
		return nil, fmt.Errorf("%w: подходящих фото %d", ErrIdentityFilesCount, len(photos))
	}
	return s.uploadIdentity(ctx, name, photos)
}

func (s *Service) uploadIdentity(ctx context.Context, name string, photos []string) (*serverclient.Person, error) {
	p, err := s.api.UploadIdentity(ctx, name, photos)
	var apiErr *serverclient.TrainAPIError
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case "too_few_faces":
			return nil, ErrTooFewFaces
		case "face_models_missing":
			return nil, ErrNoFaceModels
		}
	}
	return p, err
}

type TrainSetRequest struct {
	Folder   string
	Name     string
	Display  string
	Gender   string
	Base     string
	Mode     string
	Hold     bool
	Replace  bool
	PhotosAt *time.Time
}

func (s *Service) TrainSet(ctx context.Context, r TrainSetRequest) (*serverclient.TrainJob, error) {
	if !s.local() {
		return nil, ErrNotLocal
	}
	photos, err := listPhotos(r.Folder)
	if err != nil {
		return nil, err
	}
	if n := len(photos); n < MinPhotos || n > MaxPhotos {
		return nil, fmt.Errorf("%w: найдено %d", ErrPhotoCount, n)
	}
	id := s.installID()
	name := strings.ToLower(strings.TrimSpace(r.Name))
	return s.api.SubmitTraining(ctx, serverclient.TrainRequest{
		Name:           name,
		Gender:         r.Gender,
		Base:           r.Base,
		Client:         id,
		ClientRef:      id + ":train:" + name,
		DisplayName:    strings.Join(strings.Fields(r.Display), " "),
		DisplayReplace: r.Replace,
		Hold:           r.Hold,
		Photos:         photos,
		Mode:           r.Mode,
		PhotosAt:       r.PhotosAt,
	})
}

func (s *Service) Create(ctx context.Context, name, gender, base, display string) (*serverclient.Person, error) {
	if !s.local() {
		return nil, ErrNotLocal
	}
	name = strings.ToLower(strings.TrimSpace(name))
	return s.api.CreatePerson(ctx, name, gender, base, strings.Join(strings.Fields(display), " "))
}

func (s *Service) Rollback(ctx context.Context, name string) (*serverclient.Person, error) {
	return s.api.RollbackPerson(ctx, name)
}
