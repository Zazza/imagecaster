package main

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Zazza/imagecaster/internal/generation"
	"github.com/Zazza/imagecaster/internal/llm"
	"github.com/Zazza/imagecaster/internal/queue"
	"github.com/Zazza/imagecaster/internal/stylist"
)

const (
	StylistPlanningModePlan         = "plan"
	StylistPlanningModeSuggest      = "suggest"
	StylistPlanningModeRegenerate   = "regenerate"
	stylistPlanningModeCollection   = "collection"
	stylistPlanningSource           = "stylist_planning"
	stylistCollectionPlanningSource = "stylist_collection_planning"
)

type StylistPlanningRequest struct {
	ClientState         json.RawMessage        `json:"client_state,omitempty"`
	Mode                string                 `json:"mode"`
	Plan                stylist.PlanRequest    `json:"plan"`
	Suggest             stylist.SuggestRequest `json:"suggest"`
	Index               int                    `json:"index"`
	CollectionRequestID string                 `json:"collection_request_id,omitempty"`
}

type StylistPlanningResult struct {
	Mode       string                 `json:"mode"`
	Plan       *StylistPlanResult     `json:"plan,omitempty"`
	Suggestion *stylist.SuggestResult `json:"suggestion,omitempty"`
	Series     *StylistSeriesResult   `json:"series,omitempty"`
}

func (a *App) EnqueueStylistPlanning(req StylistPlanningRequest) (int64, error) {
	if a.queueSvc == nil || a.presets == nil {
		return 0, errors.New("очередь недоступна")
	}
	if len(req.ClientState) > stylistPlanMax || (len(req.ClientState) > 0 && !json.Valid(req.ClientState)) {
		return 0, errors.New("снимок плана повреждён или слишком большой")
	}
	plan := req.Plan
	switch req.Mode {
	case StylistPlanningModeSuggest:
		plan = req.Suggest.Plan
	case StylistPlanningModePlan, StylistPlanningModeRegenerate:
	default:
		return 0, errors.New("неизвестный режим планирования")
	}
	if err := stylist.CheckFrames(plan.Frames); err != nil {
		return 0, err
	}
	if err := stylist.CheckCustom(plan); err != nil {
		return 0, err
	}
	if req.Mode == StylistPlanningModeRegenerate && req.Index < 0 {
		return 0, errors.New("неизвестная серия")
	}
	if (req.Mode == StylistPlanningModeSuggest || len(plan.AutoAspects()) > 0 || stylist.PlanNeedsTranslation(plan)) && llmNotLocal(a.config) {
		return 0, errors.New("планирование доступно только с локальным ИИ")
	}
	if plan.Seed == 0 {
		plan.Seed = time.Now().UnixNano()
	}
	if req.Mode == StylistPlanningModeSuggest {
		req.Suggest.Plan = plan
	} else {
		req.Plan = plan
	}
	return a.queueSvc.EnqueueLabeled(queue.JobStylistPlan, req, stylistPlanningSource, "Стилист: подготовка плана")
}

func (a *App) GetLatestStylistPlanning() (*queue.Job, error) {
	if a.queueSvc == nil {
		return nil, errors.New("очередь недоступна")
	}
	return a.queueSvc.LatestPlanning(stylistPlanningSource)
}

func (a *App) ConsumeStylistPlanning(id int64) error {
	if a.queueSvc == nil {
		return errors.New("очередь недоступна")
	}
	return a.queueSvc.ConsumePlanning(id, stylistPlanningSource)
}

func (a *App) suggestWithGeneration(gen *generation.Service, req stylist.SuggestRequest, reporters ...func(stylist.PlanningProgress)) (*stylist.SuggestResult, error) {
	if llmNotLocal(a.config) {
		return nil, errors.New("автоподбор доступен только с локальным ИИ")
	}
	if gen == nil {
		return nil, errors.New("ИИ для автоподбора недоступен")
	}
	var report func(stylist.PlanningProgress)
	if len(reporters) > 0 {
		report = reporters[0]
	}
	chat := stylist.WithPlanningProgress(llm.ForPlanningContext(gen.PlanningContext(), gen.LLM()), report)
	stylist.ReportPlanningProgress(chat, stylist.PlanningProgress{Stage: "selecting"})
	options, err := a.stylistShootOptions(req.Plan.Person, req.LoraOff())
	if err != nil {
		return nil, err
	}
	base, err := a.stylistBase()
	if err != nil {
		return nil, err
	}
	model, err := gen.StylistPlannerModel()
	if err != nil {
		return nil, err
	}
	result, err := stylist.Suggest(chat, model, req, base, options)
	if stopped := gen.PlanningContext().Err(); stopped != nil {
		return nil, stopped
	}
	return result, err
}

func (a *App) stylistPlanningHandler() queue.Handler {
	return func(gen *generation.Service, job *queue.Job) (*queue.JobResult, error) {
		var req StylistPlanningRequest
		if err := json.Unmarshal([]byte(job.Params), &req); err != nil {
			return nil, err
		}
		if gen == nil {
			return nil, errors.New("планировщик недоступен")
		}
		report := func(progress stylist.PlanningProgress) {
			if gen.PlanningContext().Err() != nil || a.queueSvc == nil {
				return
			}
			if err := a.queueSvc.UpdatePlanningProgress(job.ID, progress); err != nil {
				a.logStylist(err)
			}
		}
		report(stylist.PlanningProgress{Stage: "selecting"})
		if req.Mode == stylistPlanningModeCollection {
			service, err := a.collectionService()
			if err != nil {
				return nil, err
			}
			err = service.runQueued(gen.PlanningContext(), job.ID, req.CollectionRequestID, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
				service.mu.Lock()
				if service.state == nil || service.state.Status != collectionPlanning || service.state.PlanningJobID != job.ID {
					service.mu.Unlock()
					return nil, context.Canceled
				}
				shoot, total := len(service.state.Items)+1, service.state.Count
				if service.state.PendingItemID != 0 {
					for i, item := range service.state.Items {
						if item.ID == service.state.PendingItemID {
							shoot = i + 1
							break
						}
					}
				}
				service.mu.Unlock()
				return a.suggestWithGeneration(gen, req, func(progress stylist.PlanningProgress) {
					progress.Shoot, progress.ShootCount = shoot, total
					report(progress)
				})
			})
			return &queue.JobResult{}, err
		}
		out := StylistPlanningResult{Mode: req.Mode}
		var err error
		switch req.Mode {
		case StylistPlanningModeSuggest:
			out.Suggestion, err = a.suggestWithGeneration(gen, req.Suggest, report)
		case StylistPlanningModePlan, StylistPlanningModeRegenerate:
			var base *stylist.Base
			base, err = a.stylistBase()
			if err != nil {
				return nil, err
			}
			model := ""
			chat := stylist.WithPlanningProgress(llm.ForPlanningContext(gen.PlanningContext(), gen.LLM()), report)
			if len(req.Plan.AutoAspects()) > 0 || stylist.PlanNeedsTranslation(req.Plan) {
				if llmNotLocal(a.config) {
					return nil, errors.New("планирование доступно только с локальным ИИ")
				}
				model, err = gen.StylistPlannerModel()
				if err != nil {
					return nil, err
				}
				req.Plan, err = stylist.TranslatePlanConstraints(chat, model, req.Plan)
				if err != nil {
					return nil, err
				}
			}
			if req.Mode == StylistPlanningModePlan {
				report(stylist.PlanningProgress{Stage: "planning"})
				out.Plan, err = planStylist(chat, model, req.Plan, base, a.logStylist)
			} else {
				report(stylist.PlanningProgress{Stage: "planning", Series: req.Index + 1})
				out.Series, err = regenerateStylistSeries(chat, model, req.Plan, base, req.Index, a.logStylist)
			}
		default:
			return nil, errors.New("неизвестный режим планирования")
		}
		if stopped := gen.PlanningContext().Err(); stopped != nil {
			return nil, stopped
		}
		if err != nil {
			return nil, err
		}
		raw, err := json.Marshal(out)
		if err != nil {
			return nil, err
		}
		return &queue.JobResult{Planning: raw}, nil
	}
}
