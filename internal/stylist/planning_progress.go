package stylist

type PlanningProgress struct {
	Stage       string `json:"stage"`
	Series      int    `json:"series,omitempty"`
	SeriesCount int    `json:"series_count,omitempty"`
	Shot        int    `json:"shot,omitempty"`
	ShotCount   int    `json:"shot_count,omitempty"`
	Attempt     int    `json:"attempt,omitempty"`
	MaxAttempts int    `json:"max_attempts,omitempty"`
	Field       string `json:"field,omitempty"`
	Shoot       int    `json:"shoot,omitempty"`
	ShootCount  int    `json:"shoot_count,omitempty"`
}

type planningReporter interface {
	ReportPlanningProgress(PlanningProgress)
}

type progressIdeas struct {
	Ideas
	report func(PlanningProgress)
}

func WithPlanningProgress(chat Ideas, report func(PlanningProgress)) Ideas {
	if report == nil {
		return chat
	}
	return progressIdeas{Ideas: chat, report: report}
}

func (c progressIdeas) ReportPlanningProgress(progress PlanningProgress) {
	c.report(progress)
}

func ReportPlanningProgress(chat Ideas, progress PlanningProgress) {
	if reporter, ok := chat.(planningReporter); ok {
		reporter.ReportPlanningProgress(progress)
	}
}

func (c suggestBudgetChat) ReportPlanningProgress(progress PlanningProgress) {
	ReportPlanningProgress(c.Ideas, progress)
}
