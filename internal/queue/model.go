package queue

import "encoding/json"

type JobType string

const (
	JobTxt2Img           JobType = "txt2img"
	JobFromImage         JobType = "from_image"
	JobCompound          JobType = "compound"
	JobLook              JobType = "look"
	JobEdit              JobType = "edit"
	JobStylistFrame      JobType = "stylist_frame"
	JobStylistPlan       JobType = "stylist_plan"
	JobRetouch           JobType = "retouch"
	JobPostSave          JobType = "post_save"
	JobUpscale4K         JobType = "upscale_4k"
	JobResolutionUpscale JobType = "resolution_upscale"
)

type JobStatus string

const (
	StatusPending   JobStatus = "pending"
	StatusRunning   JobStatus = "running"
	StatusCompleted JobStatus = "completed"
	StatusFailed    JobStatus = "failed"
	StatusCancelled JobStatus = "cancelled"
	StatusPaused    JobStatus = "paused"
)

type Job struct {
	ID             int64     `json:"id"`
	Type           JobType   `json:"type"`
	Status         JobStatus `json:"status"`
	Params         string    `json:"params"`
	Progress       float64   `json:"progress"`
	ProgressDetail string    `json:"progress_detail"`
	Result         string    `json:"result"`
	Error          string    `json:"error"`
	Source         string    `json:"source"`
	CreatedAt      string    `json:"created_at"`
	StartedAt      *string   `json:"started_at,omitempty"`
	CompletedAt    *string   `json:"completed_at,omitempty"`
	RetryCount     int       `json:"retry_count"`
	MaxRetries     int       `json:"max_retries"`
	NextRetry      *string   `json:"next_retry,omitempty"`
	SessionID      int64     `json:"-"`
}

type JobResult struct {
	Planning                json.RawMessage `json:"planning,omitempty"`
	ImageBase64             string          `json:"image_base64,omitempty"`
	FilePath                string          `json:"file_path,omitempty"`
	SessionItemID           int64           `json:"session_item_id,omitempty"`
	Info                    string          `json:"info,omitempty"`
	QualityUpscaleSkipped   bool            `json:"quality_upscale_skipped,omitempty"`
	QualityRedenoiseSkipped bool            `json:"quality_redenoise_skipped,omitempty"`
	IdeaPrompt              string          `json:"idea_prompt,omitempty"`
	IdeaNegativePrompt      string          `json:"idea_negative_prompt,omitempty"`
	Frame                   json.RawMessage `json:"frame,omitempty"`
	FaceSwap                string          `json:"face_swap,omitempty"`
}
