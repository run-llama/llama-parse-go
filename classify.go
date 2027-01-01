// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package llamacloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/run-llama/llama-parse-go/internal/apijson"
	"github.com/run-llama/llama-parse-go/internal/apiquery"
	shimjson "github.com/run-llama/llama-parse-go/internal/encoding/json"
	"github.com/run-llama/llama-parse-go/internal/requestconfig"
	"github.com/run-llama/llama-parse-go/option"
	"github.com/run-llama/llama-parse-go/packages/pagination"
	"github.com/run-llama/llama-parse-go/packages/param"
	"github.com/run-llama/llama-parse-go/packages/respjson"
)

// ClassifyService contains methods and other services that help with interacting
// with the llama-cloud API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewClassifyService] method instead.
type ClassifyService struct {
	options []option.RequestOption
}

// NewClassifyService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewClassifyService(opts ...option.RequestOption) (r ClassifyService) {
	r = ClassifyService{}
	r.options = opts
	return
}

// Create a classify job.
//
// Classifies a document against a set of rules. Set `file_input` to a file ID
// (`dfl-...`) or a completed parse job ID (`pjb-...`), and provide either inline
// `configuration` with rules or a `configuration_id` referencing a saved preset.
//
// Each rule has a `type` (the label to assign) and a `description` (natural
// language criteria). The classifier returns the best matching rule with a
// confidence score.
//
// The job runs asynchronously. Poll `GET /classify/{job_id}` to check status and
// retrieve results.
func (r *ClassifyService) New(ctx context.Context, params ClassifyNewParams, opts ...option.RequestOption) (res *ClassifyNewResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "api/v2/classify"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// List classify jobs with optional filtering and pagination.
//
// Filter by `status`, `configuration_id`, specific `job_ids`, or creation date
// range.
func (r *ClassifyService) List(ctx context.Context, query ClassifyListParams, opts ...option.RequestOption) (res *pagination.PaginatedCursor[ClassifyListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "api/v2/classify"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// List classify jobs with optional filtering and pagination.
//
// Filter by `status`, `configuration_id`, specific `job_ids`, or creation date
// range.
func (r *ClassifyService) ListAutoPaging(ctx context.Context, query ClassifyListParams, opts ...option.RequestOption) *pagination.PaginatedCursorAutoPager[ClassifyListResponse] {
	return pagination.NewPaginatedCursorAutoPager(r.List(ctx, query, opts...))
}

// Delete a classify job and its result.
//
// The job must be in a terminal state (COMPLETED, FAILED, CANCELLED). Cancel a job
// that is still running before deleting it.
//
// Returns the identifiers of the deleted job.
func (r *ClassifyService) Delete(ctx context.Context, jobID string, body ClassifyDeleteParams, opts ...option.RequestOption) (res *ClassifyDeleteResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/classify/%s", url.PathEscape(jobID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Cancel a running classify job.
//
// Stops processing and marks the job as CANCELLED. Returns the updated job. Jobs
// already in a terminal state (COMPLETED, FAILED, CANCELLED) cannot be cancelled.
func (r *ClassifyService) Cancel(ctx context.Context, jobID string, body ClassifyCancelParams, opts ...option.RequestOption) (res *ClassifyCancelResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/classify/%s/cancel", url.PathEscape(jobID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Get a classify job by ID.
//
// Returns the job status, configuration, and classify result when complete. The
// result includes the matched document type, confidence score, and reasoning. Use
// `expand=usage` for credits billed against the job.
func (r *ClassifyService) Get(ctx context.Context, jobID string, query ClassifyGetParams, opts ...option.RequestOption) (res *ClassifyGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/classify/%s", url.PathEscape(jobID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Get a classify job once it reaches a status (long-polling).
//
// The request stays open until the job reaches `condition` or `timeout_seconds`
// passes, then returns the job as `GET /classify/{job_id}` does, `expand`
// included. `terminal` (the default) waits for COMPLETED, FAILED or CANCELLED;
// `running` returns once the job has started or finished.
//
// The `X-Wait-Outcome` header says why the request ended: `met` when the job
// reached the condition, `timeout` when the wait ended before the job got there
// (send the request again to keep waiting), and `skipped` when the server answered
// without waiting (pause a second or two before asking again).
func (r *ClassifyService) GetCompletion(ctx context.Context, jobID string, query ClassifyGetCompletionParams, opts ...option.RequestOption) (res *ClassifyGetCompletionResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/classify/%s/completion", url.PathEscape(jobID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Configuration for a classify job.
type ClassifyConfiguration struct {
	// Classify rules to evaluate against the document (at least one required)
	Rules []ClassifyConfigurationRule `json:"rules" api:"required"`
	// Whether the result type may be null. 'include' (default) allows it; 'forbid'
	// requires a rule type.
	//
	// Any of "forbid", "include".
	AllowNoMatch ClassifyConfigurationAllowNoMatch `json:"allow_no_match" api:"nullable"`
	// Disable reuse and storage of Classify results
	DisableCache bool `json:"disable_cache"`
	// Classify execution mode
	//
	// Any of "FAST".
	Mode ClassifyConfigurationMode `json:"mode"`
	// Parsing configuration for classify jobs.
	ParsingConfiguration ClassifyConfigurationParsingConfiguration `json:"parsing_configuration" api:"nullable"`
	// Classify version to run, such as '1.0.1'. Omit or use 'latest' for the newest
	// release.
	Version string `json:"version" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Rules                respjson.Field
		AllowNoMatch         respjson.Field
		DisableCache         respjson.Field
		Mode                 respjson.Field
		ParsingConfiguration respjson.Field
		Version              respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyConfiguration) RawJSON() string { return r.JSON.raw }
func (r *ClassifyConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ClassifyConfiguration to a ClassifyConfigurationParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// ClassifyConfigurationParam.Overrides()
func (r ClassifyConfiguration) ToParam() ClassifyConfigurationParam {
	return param.Override[ClassifyConfigurationParam](json.RawMessage(r.RawJSON()))
}

// A rule for classifying documents.
type ClassifyConfigurationRule struct {
	// Natural language criteria for matching this rule
	Description string `json:"description" api:"required"`
	// Document type to assign when rule matches
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyConfigurationRule) RawJSON() string { return r.JSON.raw }
func (r *ClassifyConfigurationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the result type may be null. 'include' (default) allows it; 'forbid'
// requires a rule type.
type ClassifyConfigurationAllowNoMatch string

const (
	ClassifyConfigurationAllowNoMatchForbid  ClassifyConfigurationAllowNoMatch = "forbid"
	ClassifyConfigurationAllowNoMatchInclude ClassifyConfigurationAllowNoMatch = "include"
)

// Classify execution mode
type ClassifyConfigurationMode string

const (
	ClassifyConfigurationModeFast ClassifyConfigurationMode = "FAST"
)

// Parsing configuration for classify jobs.
type ClassifyConfigurationParsingConfiguration struct {
	// ISO 639-1 language code for the document
	Lang string `json:"lang"`
	// Maximum number of pages to process. Omit for no limit.
	MaxPages int64 `json:"max_pages" api:"nullable"`
	// Comma-separated page numbers or ranges to process (1-based). Omit to process all
	// pages.
	TargetPages string `json:"target_pages" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lang        respjson.Field
		MaxPages    respjson.Field
		TargetPages respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyConfigurationParsingConfiguration) RawJSON() string { return r.JSON.raw }
func (r *ClassifyConfigurationParsingConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for a classify job.
//
// The property Rules is required.
type ClassifyConfigurationParam struct {
	// Classify rules to evaluate against the document (at least one required)
	Rules []ClassifyConfigurationRuleParam `json:"rules,omitzero" api:"required"`
	// Classify version to run, such as '1.0.1'. Omit or use 'latest' for the newest
	// release.
	Version param.Opt[string] `json:"version,omitzero"`
	// Disable reuse and storage of Classify results
	DisableCache param.Opt[bool] `json:"disable_cache,omitzero"`
	// Whether the result type may be null. 'include' (default) allows it; 'forbid'
	// requires a rule type.
	//
	// Any of "forbid", "include".
	AllowNoMatch ClassifyConfigurationAllowNoMatch `json:"allow_no_match,omitzero"`
	// Parsing configuration for classify jobs.
	ParsingConfiguration ClassifyConfigurationParsingConfigurationParam `json:"parsing_configuration,omitzero"`
	// Classify execution mode
	//
	// Any of "FAST".
	Mode ClassifyConfigurationMode `json:"mode,omitzero"`
	paramObj
}

func (r ClassifyConfigurationParam) MarshalJSON() (data []byte, err error) {
	type shadow ClassifyConfigurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ClassifyConfigurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A rule for classifying documents.
//
// The properties Description, Type are required.
type ClassifyConfigurationRuleParam struct {
	// Natural language criteria for matching this rule
	Description string `json:"description" api:"required"`
	// Document type to assign when rule matches
	Type string `json:"type" api:"required"`
	paramObj
}

func (r ClassifyConfigurationRuleParam) MarshalJSON() (data []byte, err error) {
	type shadow ClassifyConfigurationRuleParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ClassifyConfigurationRuleParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parsing configuration for classify jobs.
type ClassifyConfigurationParsingConfigurationParam struct {
	// Maximum number of pages to process. Omit for no limit.
	MaxPages param.Opt[int64] `json:"max_pages,omitzero"`
	// Comma-separated page numbers or ranges to process (1-based). Omit to process all
	// pages.
	TargetPages param.Opt[string] `json:"target_pages,omitzero"`
	// ISO 639-1 language code for the document
	Lang param.Opt[string] `json:"lang,omitzero"`
	paramObj
}

func (r ClassifyConfigurationParsingConfigurationParam) MarshalJSON() (data []byte, err error) {
	type shadow ClassifyConfigurationParsingConfigurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ClassifyConfigurationParsingConfigurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request to create a classify job.
type ClassifyCreateRequestParam struct {
	// Saved configuration ID
	ConfigurationID param.Opt[string] `json:"configuration_id,omitzero"`
	// Deprecated: use file_input instead
	//
	// Deprecated: deprecated
	FileID param.Opt[string] `json:"file_id,omitzero"`
	// File ID or parse job ID to classify
	FileInput param.Opt[string] `json:"file_input,omitzero"`
	// Deprecated: use file_input instead
	//
	// Deprecated: deprecated
	ParseJobID param.Opt[string] `json:"parse_job_id,omitzero"`
	// Idempotency key scoped to the project. Reusing a key returns the original job;
	// the new request body is ignored.
	TransactionID param.Opt[string] `json:"transaction_id,omitzero"`
	// IDs of saved webhook configurations to notify for this job.
	WebhookConfigurationIDs []string `json:"webhook_configuration_ids,omitzero"`
	// Outbound webhook endpoints to notify on job status changes
	WebhookConfigurations []ClassifyCreateRequestWebhookConfigurationParam `json:"webhook_configurations,omitzero"`
	// Configuration for a classify job.
	Configuration ClassifyConfigurationParam `json:"configuration,omitzero"`
	paramObj
}

func (r ClassifyCreateRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow ClassifyCreateRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ClassifyCreateRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for a single outbound webhook endpoint.
type ClassifyCreateRequestWebhookConfigurationParam struct {
	// Response format sent to the webhook: 'string' (default) or 'json'
	WebhookOutputFormat param.Opt[string] `json:"webhook_output_format,omitzero"`
	// Shared signing secret used to sign webhook deliveries. When set, each request
	// includes an HMAC-SHA256 signature of the request body in the 'LC-Signature'
	// header (value 'sha256=<hex>'). Recompute the HMAC over the raw request body with
	// this secret to verify the delivery is authentic.
	WebhookSigningSecret param.Opt[string] `json:"webhook_signing_secret,omitzero"`
	// URL to receive webhook POST notifications
	WebhookURL param.Opt[string] `json:"webhook_url,omitzero"`
	// Events to subscribe to (e.g. 'parse.success', 'extract.error'). If null, all
	// events are delivered.
	//
	// Any of "batch.cancelled", "batch.error", "batch.pending", "batch.running",
	// "batch.success", "classify.cancelled", "classify.error",
	// "classify.partial_success", "classify.pending", "classify.running",
	// "classify.success", "extract.cancelled", "extract.error",
	// "extract.partial_success", "extract.pending", "extract.running",
	// "extract.success", "parse.cancelled", "parse.error", "parse.partial_success",
	// "parse.pending", "parse.running", "parse.success", "sheets.cancelled",
	// "sheets.error", "sheets.partial_success", "sheets.pending", "sheets.success",
	// "split.cancelled", "split.error", "split.pending", "split.processing",
	// "split.success", "unmapped_event", "verify.cancelled", "verify.error",
	// "verify.pending", "verify.running", "verify.success".
	WebhookEvents []string `json:"webhook_events,omitzero"`
	// Custom HTTP headers sent with each webhook request (e.g. auth tokens)
	WebhookHeaders map[string]string `json:"webhook_headers,omitzero"`
	paramObj
}

func (r ClassifyCreateRequestWebhookConfigurationParam) MarshalJSON() (data []byte, err error) {
	type shadow ClassifyCreateRequestWebhookConfigurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ClassifyCreateRequestWebhookConfigurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Result of classifying a document.
type ClassifyResult struct {
	// Confidence score between 0.0 and 1.0
	Confidence float64 `json:"confidence" api:"required"`
	// Why the document matched (or didn't match) the returned rule
	Reasoning string `json:"reasoning" api:"required"`
	// Matched rule type, or null if no rule matched
	Type string `json:"type" api:"required"`
	// True if the document was too long to read in full. Null if not recorded.
	Truncated bool `json:"truncated" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Confidence  respjson.Field
		Reasoning   respjson.Field
		Type        respjson.Field
		Truncated   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyResult) RawJSON() string { return r.JSON.raw }
func (r *ClassifyResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a classify job.
type ClassifyNewResponse struct {
	// Unique identifier
	ID string `json:"id" api:"required"`
	// Classify configuration used for this job
	Configuration ClassifyConfiguration `json:"configuration" api:"required"`
	// Whether the input was a file or parse job (FILE or PARSE_JOB)
	//
	// Any of "file_id", "parse_job_id", "url".
	DocumentInputType ClassifyNewResponseDocumentInputType `json:"document_input_type" api:"required"`
	// ID of the input file or parse job
	FileInput string `json:"file_input" api:"required"`
	// Project this job belongs to
	ProjectID string `json:"project_id" api:"required"`
	// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
	//
	// Any of "CANCELLED", "COMPLETED", "FAILED", "PENDING", "RUNNING".
	Status ClassifyNewResponseStatus `json:"status" api:"required"`
	// User who created this job
	UserID string `json:"user_id" api:"required"`
	// Product configuration ID
	ConfigurationID string `json:"configuration_id" api:"nullable"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Error message if job failed
	ErrorMessage string `json:"error_message" api:"nullable"`
	// Associated parse job ID
	ParseJobID string `json:"parse_job_id" api:"nullable"`
	// Result of classifying a document.
	Result ClassifyResult `json:"result" api:"nullable"`
	// Idempotency key
	TransactionID string `json:"transaction_id" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Usage recorded against a classify job.
	//
	// A job on a file input totals the classification and the parse job Classify ran;
	// `credits` stays null until both are recorded. A job run on a parse job you
	// created bills only the classification: `parse_credits` is null.
	Usage ClassifyNewResponseUsage `json:"usage" api:"nullable"`
	// Advisory findings about the rules this job uses; empty when none.
	Warnings []ClassifyNewResponseWarning `json:"warnings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		Configuration     respjson.Field
		DocumentInputType respjson.Field
		FileInput         respjson.Field
		ProjectID         respjson.Field
		Status            respjson.Field
		UserID            respjson.Field
		ConfigurationID   respjson.Field
		CreatedAt         respjson.Field
		ErrorMessage      respjson.Field
		ParseJobID        respjson.Field
		Result            respjson.Field
		TransactionID     respjson.Field
		UpdatedAt         respjson.Field
		Usage             respjson.Field
		Warnings          respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyNewResponse) RawJSON() string { return r.JSON.raw }
func (r *ClassifyNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the input was a file or parse job (FILE or PARSE_JOB)
type ClassifyNewResponseDocumentInputType string

const (
	ClassifyNewResponseDocumentInputTypeFileID     ClassifyNewResponseDocumentInputType = "file_id"
	ClassifyNewResponseDocumentInputTypeParseJobID ClassifyNewResponseDocumentInputType = "parse_job_id"
	ClassifyNewResponseDocumentInputTypeURL        ClassifyNewResponseDocumentInputType = "url"
)

// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
type ClassifyNewResponseStatus string

const (
	ClassifyNewResponseStatusCancelled ClassifyNewResponseStatus = "CANCELLED"
	ClassifyNewResponseStatusCompleted ClassifyNewResponseStatus = "COMPLETED"
	ClassifyNewResponseStatusFailed    ClassifyNewResponseStatus = "FAILED"
	ClassifyNewResponseStatusPending   ClassifyNewResponseStatus = "PENDING"
	ClassifyNewResponseStatusRunning   ClassifyNewResponseStatus = "RUNNING"
)

// Usage recorded against a classify job.
//
// A job on a file input totals the classification and the parse job Classify ran;
// `credits` stays null until both are recorded. A job run on a parse job you
// created bills only the classification: `parse_credits` is null.
type ClassifyNewResponseUsage struct {
	// Credits billed for the classification itself. 0 when not charged; null until
	// recorded.
	ClassifyCredits float64 `json:"classify_credits" api:"nullable"`
	// Total credits billed against this job. Null until billing has recorded it.
	Credits float64 `json:"credits" api:"nullable"`
	// Credits billed against the parse job Classify ran on the input file
	ParseCredits float64 `json:"parse_credits" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClassifyCredits respjson.Field
		Credits         respjson.Field
		ParseCredits    respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyNewResponseUsage) RawJSON() string { return r.JSON.raw }
func (r *ClassifyNewResponseUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Advisory finding about classify rules; the job still runs.
type ClassifyNewResponseWarning struct {
	// Rule that produced the warning.
	//
	// Any of "catch_all_rule", "near_duplicate_description", "near_duplicate_type".
	Code string `json:"code" api:"required"`
	// What is ambiguous and how to fix it.
	Message string `json:"message" api:"required"`
	// Types of the classify rules the warning concerns.
	RuleTypes []string `json:"rule_types" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		RuleTypes   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyNewResponseWarning) RawJSON() string { return r.JSON.raw }
func (r *ClassifyNewResponseWarning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a classify job.
type ClassifyListResponse struct {
	// Unique identifier
	ID string `json:"id" api:"required"`
	// Classify configuration used for this job
	Configuration ClassifyConfiguration `json:"configuration" api:"required"`
	// Whether the input was a file or parse job (FILE or PARSE_JOB)
	//
	// Any of "file_id", "parse_job_id", "url".
	DocumentInputType ClassifyListResponseDocumentInputType `json:"document_input_type" api:"required"`
	// ID of the input file or parse job
	FileInput string `json:"file_input" api:"required"`
	// Project this job belongs to
	ProjectID string `json:"project_id" api:"required"`
	// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
	//
	// Any of "CANCELLED", "COMPLETED", "FAILED", "PENDING", "RUNNING".
	Status ClassifyListResponseStatus `json:"status" api:"required"`
	// User who created this job
	UserID string `json:"user_id" api:"required"`
	// Product configuration ID
	ConfigurationID string `json:"configuration_id" api:"nullable"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Error message if job failed
	ErrorMessage string `json:"error_message" api:"nullable"`
	// Associated parse job ID
	ParseJobID string `json:"parse_job_id" api:"nullable"`
	// Result of classifying a document.
	Result ClassifyResult `json:"result" api:"nullable"`
	// Idempotency key
	TransactionID string `json:"transaction_id" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Usage recorded against a classify job.
	//
	// A job on a file input totals the classification and the parse job Classify ran;
	// `credits` stays null until both are recorded. A job run on a parse job you
	// created bills only the classification: `parse_credits` is null.
	Usage ClassifyListResponseUsage `json:"usage" api:"nullable"`
	// Advisory findings about the rules this job uses; empty when none.
	Warnings []ClassifyListResponseWarning `json:"warnings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		Configuration     respjson.Field
		DocumentInputType respjson.Field
		FileInput         respjson.Field
		ProjectID         respjson.Field
		Status            respjson.Field
		UserID            respjson.Field
		ConfigurationID   respjson.Field
		CreatedAt         respjson.Field
		ErrorMessage      respjson.Field
		ParseJobID        respjson.Field
		Result            respjson.Field
		TransactionID     respjson.Field
		UpdatedAt         respjson.Field
		Usage             respjson.Field
		Warnings          respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyListResponse) RawJSON() string { return r.JSON.raw }
func (r *ClassifyListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the input was a file or parse job (FILE or PARSE_JOB)
type ClassifyListResponseDocumentInputType string

const (
	ClassifyListResponseDocumentInputTypeFileID     ClassifyListResponseDocumentInputType = "file_id"
	ClassifyListResponseDocumentInputTypeParseJobID ClassifyListResponseDocumentInputType = "parse_job_id"
	ClassifyListResponseDocumentInputTypeURL        ClassifyListResponseDocumentInputType = "url"
)

// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
type ClassifyListResponseStatus string

const (
	ClassifyListResponseStatusCancelled ClassifyListResponseStatus = "CANCELLED"
	ClassifyListResponseStatusCompleted ClassifyListResponseStatus = "COMPLETED"
	ClassifyListResponseStatusFailed    ClassifyListResponseStatus = "FAILED"
	ClassifyListResponseStatusPending   ClassifyListResponseStatus = "PENDING"
	ClassifyListResponseStatusRunning   ClassifyListResponseStatus = "RUNNING"
)

// Usage recorded against a classify job.
//
// A job on a file input totals the classification and the parse job Classify ran;
// `credits` stays null until both are recorded. A job run on a parse job you
// created bills only the classification: `parse_credits` is null.
type ClassifyListResponseUsage struct {
	// Credits billed for the classification itself. 0 when not charged; null until
	// recorded.
	ClassifyCredits float64 `json:"classify_credits" api:"nullable"`
	// Total credits billed against this job. Null until billing has recorded it.
	Credits float64 `json:"credits" api:"nullable"`
	// Credits billed against the parse job Classify ran on the input file
	ParseCredits float64 `json:"parse_credits" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClassifyCredits respjson.Field
		Credits         respjson.Field
		ParseCredits    respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyListResponseUsage) RawJSON() string { return r.JSON.raw }
func (r *ClassifyListResponseUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Advisory finding about classify rules; the job still runs.
type ClassifyListResponseWarning struct {
	// Rule that produced the warning.
	//
	// Any of "catch_all_rule", "near_duplicate_description", "near_duplicate_type".
	Code string `json:"code" api:"required"`
	// What is ambiguous and how to fix it.
	Message string `json:"message" api:"required"`
	// Types of the classify rules the warning concerns.
	RuleTypes []string `json:"rule_types" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		RuleTypes   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyListResponseWarning) RawJSON() string { return r.JSON.raw }
func (r *ClassifyListResponseWarning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifiers for a deleted classify job.
type ClassifyDeleteResponse struct {
	// Identifier of the deleted classify job
	ID string `json:"id" api:"required"`
	// Project the deleted job belonged to
	ProjectID string `json:"project_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ProjectID   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *ClassifyDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a classify job.
type ClassifyCancelResponse struct {
	// Unique identifier
	ID string `json:"id" api:"required"`
	// Classify configuration used for this job
	Configuration ClassifyConfiguration `json:"configuration" api:"required"`
	// Whether the input was a file or parse job (FILE or PARSE_JOB)
	//
	// Any of "file_id", "parse_job_id", "url".
	DocumentInputType ClassifyCancelResponseDocumentInputType `json:"document_input_type" api:"required"`
	// ID of the input file or parse job
	FileInput string `json:"file_input" api:"required"`
	// Project this job belongs to
	ProjectID string `json:"project_id" api:"required"`
	// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
	//
	// Any of "CANCELLED", "COMPLETED", "FAILED", "PENDING", "RUNNING".
	Status ClassifyCancelResponseStatus `json:"status" api:"required"`
	// User who created this job
	UserID string `json:"user_id" api:"required"`
	// Product configuration ID
	ConfigurationID string `json:"configuration_id" api:"nullable"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Error message if job failed
	ErrorMessage string `json:"error_message" api:"nullable"`
	// Associated parse job ID
	ParseJobID string `json:"parse_job_id" api:"nullable"`
	// Result of classifying a document.
	Result ClassifyResult `json:"result" api:"nullable"`
	// Idempotency key
	TransactionID string `json:"transaction_id" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Usage recorded against a classify job.
	//
	// A job on a file input totals the classification and the parse job Classify ran;
	// `credits` stays null until both are recorded. A job run on a parse job you
	// created bills only the classification: `parse_credits` is null.
	Usage ClassifyCancelResponseUsage `json:"usage" api:"nullable"`
	// Advisory findings about the rules this job uses; empty when none.
	Warnings []ClassifyCancelResponseWarning `json:"warnings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		Configuration     respjson.Field
		DocumentInputType respjson.Field
		FileInput         respjson.Field
		ProjectID         respjson.Field
		Status            respjson.Field
		UserID            respjson.Field
		ConfigurationID   respjson.Field
		CreatedAt         respjson.Field
		ErrorMessage      respjson.Field
		ParseJobID        respjson.Field
		Result            respjson.Field
		TransactionID     respjson.Field
		UpdatedAt         respjson.Field
		Usage             respjson.Field
		Warnings          respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyCancelResponse) RawJSON() string { return r.JSON.raw }
func (r *ClassifyCancelResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the input was a file or parse job (FILE or PARSE_JOB)
type ClassifyCancelResponseDocumentInputType string

const (
	ClassifyCancelResponseDocumentInputTypeFileID     ClassifyCancelResponseDocumentInputType = "file_id"
	ClassifyCancelResponseDocumentInputTypeParseJobID ClassifyCancelResponseDocumentInputType = "parse_job_id"
	ClassifyCancelResponseDocumentInputTypeURL        ClassifyCancelResponseDocumentInputType = "url"
)

// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
type ClassifyCancelResponseStatus string

const (
	ClassifyCancelResponseStatusCancelled ClassifyCancelResponseStatus = "CANCELLED"
	ClassifyCancelResponseStatusCompleted ClassifyCancelResponseStatus = "COMPLETED"
	ClassifyCancelResponseStatusFailed    ClassifyCancelResponseStatus = "FAILED"
	ClassifyCancelResponseStatusPending   ClassifyCancelResponseStatus = "PENDING"
	ClassifyCancelResponseStatusRunning   ClassifyCancelResponseStatus = "RUNNING"
)

// Usage recorded against a classify job.
//
// A job on a file input totals the classification and the parse job Classify ran;
// `credits` stays null until both are recorded. A job run on a parse job you
// created bills only the classification: `parse_credits` is null.
type ClassifyCancelResponseUsage struct {
	// Credits billed for the classification itself. 0 when not charged; null until
	// recorded.
	ClassifyCredits float64 `json:"classify_credits" api:"nullable"`
	// Total credits billed against this job. Null until billing has recorded it.
	Credits float64 `json:"credits" api:"nullable"`
	// Credits billed against the parse job Classify ran on the input file
	ParseCredits float64 `json:"parse_credits" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClassifyCredits respjson.Field
		Credits         respjson.Field
		ParseCredits    respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyCancelResponseUsage) RawJSON() string { return r.JSON.raw }
func (r *ClassifyCancelResponseUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Advisory finding about classify rules; the job still runs.
type ClassifyCancelResponseWarning struct {
	// Rule that produced the warning.
	//
	// Any of "catch_all_rule", "near_duplicate_description", "near_duplicate_type".
	Code string `json:"code" api:"required"`
	// What is ambiguous and how to fix it.
	Message string `json:"message" api:"required"`
	// Types of the classify rules the warning concerns.
	RuleTypes []string `json:"rule_types" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		RuleTypes   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyCancelResponseWarning) RawJSON() string { return r.JSON.raw }
func (r *ClassifyCancelResponseWarning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a classify job.
type ClassifyGetResponse struct {
	// Unique identifier
	ID string `json:"id" api:"required"`
	// Classify configuration used for this job
	Configuration ClassifyConfiguration `json:"configuration" api:"required"`
	// Whether the input was a file or parse job (FILE or PARSE_JOB)
	//
	// Any of "file_id", "parse_job_id", "url".
	DocumentInputType ClassifyGetResponseDocumentInputType `json:"document_input_type" api:"required"`
	// ID of the input file or parse job
	FileInput string `json:"file_input" api:"required"`
	// Project this job belongs to
	ProjectID string `json:"project_id" api:"required"`
	// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
	//
	// Any of "CANCELLED", "COMPLETED", "FAILED", "PENDING", "RUNNING".
	Status ClassifyGetResponseStatus `json:"status" api:"required"`
	// User who created this job
	UserID string `json:"user_id" api:"required"`
	// Product configuration ID
	ConfigurationID string `json:"configuration_id" api:"nullable"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Error message if job failed
	ErrorMessage string `json:"error_message" api:"nullable"`
	// Associated parse job ID
	ParseJobID string `json:"parse_job_id" api:"nullable"`
	// Result of classifying a document.
	Result ClassifyResult `json:"result" api:"nullable"`
	// Idempotency key
	TransactionID string `json:"transaction_id" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Usage recorded against a classify job.
	//
	// A job on a file input totals the classification and the parse job Classify ran;
	// `credits` stays null until both are recorded. A job run on a parse job you
	// created bills only the classification: `parse_credits` is null.
	Usage ClassifyGetResponseUsage `json:"usage" api:"nullable"`
	// Advisory findings about the rules this job uses; empty when none.
	Warnings []ClassifyGetResponseWarning `json:"warnings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		Configuration     respjson.Field
		DocumentInputType respjson.Field
		FileInput         respjson.Field
		ProjectID         respjson.Field
		Status            respjson.Field
		UserID            respjson.Field
		ConfigurationID   respjson.Field
		CreatedAt         respjson.Field
		ErrorMessage      respjson.Field
		ParseJobID        respjson.Field
		Result            respjson.Field
		TransactionID     respjson.Field
		UpdatedAt         respjson.Field
		Usage             respjson.Field
		Warnings          respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyGetResponse) RawJSON() string { return r.JSON.raw }
func (r *ClassifyGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the input was a file or parse job (FILE or PARSE_JOB)
type ClassifyGetResponseDocumentInputType string

const (
	ClassifyGetResponseDocumentInputTypeFileID     ClassifyGetResponseDocumentInputType = "file_id"
	ClassifyGetResponseDocumentInputTypeParseJobID ClassifyGetResponseDocumentInputType = "parse_job_id"
	ClassifyGetResponseDocumentInputTypeURL        ClassifyGetResponseDocumentInputType = "url"
)

// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
type ClassifyGetResponseStatus string

const (
	ClassifyGetResponseStatusCancelled ClassifyGetResponseStatus = "CANCELLED"
	ClassifyGetResponseStatusCompleted ClassifyGetResponseStatus = "COMPLETED"
	ClassifyGetResponseStatusFailed    ClassifyGetResponseStatus = "FAILED"
	ClassifyGetResponseStatusPending   ClassifyGetResponseStatus = "PENDING"
	ClassifyGetResponseStatusRunning   ClassifyGetResponseStatus = "RUNNING"
)

// Usage recorded against a classify job.
//
// A job on a file input totals the classification and the parse job Classify ran;
// `credits` stays null until both are recorded. A job run on a parse job you
// created bills only the classification: `parse_credits` is null.
type ClassifyGetResponseUsage struct {
	// Credits billed for the classification itself. 0 when not charged; null until
	// recorded.
	ClassifyCredits float64 `json:"classify_credits" api:"nullable"`
	// Total credits billed against this job. Null until billing has recorded it.
	Credits float64 `json:"credits" api:"nullable"`
	// Credits billed against the parse job Classify ran on the input file
	ParseCredits float64 `json:"parse_credits" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClassifyCredits respjson.Field
		Credits         respjson.Field
		ParseCredits    respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyGetResponseUsage) RawJSON() string { return r.JSON.raw }
func (r *ClassifyGetResponseUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Advisory finding about classify rules; the job still runs.
type ClassifyGetResponseWarning struct {
	// Rule that produced the warning.
	//
	// Any of "catch_all_rule", "near_duplicate_description", "near_duplicate_type".
	Code string `json:"code" api:"required"`
	// What is ambiguous and how to fix it.
	Message string `json:"message" api:"required"`
	// Types of the classify rules the warning concerns.
	RuleTypes []string `json:"rule_types" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		RuleTypes   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyGetResponseWarning) RawJSON() string { return r.JSON.raw }
func (r *ClassifyGetResponseWarning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for a classify job.
type ClassifyGetCompletionResponse struct {
	// Unique identifier
	ID string `json:"id" api:"required"`
	// Classify configuration used for this job
	Configuration ClassifyConfiguration `json:"configuration" api:"required"`
	// Whether the input was a file or parse job (FILE or PARSE_JOB)
	//
	// Any of "file_id", "parse_job_id", "url".
	DocumentInputType ClassifyGetCompletionResponseDocumentInputType `json:"document_input_type" api:"required"`
	// ID of the input file or parse job
	FileInput string `json:"file_input" api:"required"`
	// Project this job belongs to
	ProjectID string `json:"project_id" api:"required"`
	// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
	//
	// Any of "CANCELLED", "COMPLETED", "FAILED", "PENDING", "RUNNING".
	Status ClassifyGetCompletionResponseStatus `json:"status" api:"required"`
	// User who created this job
	UserID string `json:"user_id" api:"required"`
	// Product configuration ID
	ConfigurationID string `json:"configuration_id" api:"nullable"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Error message if job failed
	ErrorMessage string `json:"error_message" api:"nullable"`
	// Associated parse job ID
	ParseJobID string `json:"parse_job_id" api:"nullable"`
	// Result of classifying a document.
	Result ClassifyResult `json:"result" api:"nullable"`
	// Idempotency key
	TransactionID string `json:"transaction_id" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Usage recorded against a classify job.
	//
	// A job on a file input totals the classification and the parse job Classify ran;
	// `credits` stays null until both are recorded. A job run on a parse job you
	// created bills only the classification: `parse_credits` is null.
	Usage ClassifyGetCompletionResponseUsage `json:"usage" api:"nullable"`
	// Advisory findings about the rules this job uses; empty when none.
	Warnings []ClassifyGetCompletionResponseWarning `json:"warnings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		Configuration     respjson.Field
		DocumentInputType respjson.Field
		FileInput         respjson.Field
		ProjectID         respjson.Field
		Status            respjson.Field
		UserID            respjson.Field
		ConfigurationID   respjson.Field
		CreatedAt         respjson.Field
		ErrorMessage      respjson.Field
		ParseJobID        respjson.Field
		Result            respjson.Field
		TransactionID     respjson.Field
		UpdatedAt         respjson.Field
		Usage             respjson.Field
		Warnings          respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyGetCompletionResponse) RawJSON() string { return r.JSON.raw }
func (r *ClassifyGetCompletionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the input was a file or parse job (FILE or PARSE_JOB)
type ClassifyGetCompletionResponseDocumentInputType string

const (
	ClassifyGetCompletionResponseDocumentInputTypeFileID     ClassifyGetCompletionResponseDocumentInputType = "file_id"
	ClassifyGetCompletionResponseDocumentInputTypeParseJobID ClassifyGetCompletionResponseDocumentInputType = "parse_job_id"
	ClassifyGetCompletionResponseDocumentInputTypeURL        ClassifyGetCompletionResponseDocumentInputType = "url"
)

// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
type ClassifyGetCompletionResponseStatus string

const (
	ClassifyGetCompletionResponseStatusCancelled ClassifyGetCompletionResponseStatus = "CANCELLED"
	ClassifyGetCompletionResponseStatusCompleted ClassifyGetCompletionResponseStatus = "COMPLETED"
	ClassifyGetCompletionResponseStatusFailed    ClassifyGetCompletionResponseStatus = "FAILED"
	ClassifyGetCompletionResponseStatusPending   ClassifyGetCompletionResponseStatus = "PENDING"
	ClassifyGetCompletionResponseStatusRunning   ClassifyGetCompletionResponseStatus = "RUNNING"
)

// Usage recorded against a classify job.
//
// A job on a file input totals the classification and the parse job Classify ran;
// `credits` stays null until both are recorded. A job run on a parse job you
// created bills only the classification: `parse_credits` is null.
type ClassifyGetCompletionResponseUsage struct {
	// Credits billed for the classification itself. 0 when not charged; null until
	// recorded.
	ClassifyCredits float64 `json:"classify_credits" api:"nullable"`
	// Total credits billed against this job. Null until billing has recorded it.
	Credits float64 `json:"credits" api:"nullable"`
	// Credits billed against the parse job Classify ran on the input file
	ParseCredits float64 `json:"parse_credits" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClassifyCredits respjson.Field
		Credits         respjson.Field
		ParseCredits    respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyGetCompletionResponseUsage) RawJSON() string { return r.JSON.raw }
func (r *ClassifyGetCompletionResponseUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Advisory finding about classify rules; the job still runs.
type ClassifyGetCompletionResponseWarning struct {
	// Rule that produced the warning.
	//
	// Any of "catch_all_rule", "near_duplicate_description", "near_duplicate_type".
	Code string `json:"code" api:"required"`
	// What is ambiguous and how to fix it.
	Message string `json:"message" api:"required"`
	// Types of the classify rules the warning concerns.
	RuleTypes []string `json:"rule_types" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		RuleTypes   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ClassifyGetCompletionResponseWarning) RawJSON() string { return r.JSON.raw }
func (r *ClassifyGetCompletionResponseWarning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ClassifyNewParams struct {
	// Request to create a classify job.
	ClassifyCreateRequest ClassifyCreateRequestParam
	OrganizationID        param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID             param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	paramObj
}

func (r ClassifyNewParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.ClassifyCreateRequest)
}
func (r *ClassifyNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [ClassifyNewParams]'s query parameters as `url.Values`.
func (r ClassifyNewParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ClassifyListParams struct {
	// Filter by configuration ID
	ConfigurationID param.Opt[string] `query:"configuration_id,omitzero" json:"-"`
	// Include items created at or after this timestamp (inclusive)
	CreatedAtOnOrAfter param.Opt[time.Time] `query:"created_at_on_or_after,omitzero" format:"date-time" json:"-"`
	// Include items created at or before this timestamp (inclusive)
	CreatedAtOnOrBefore param.Opt[time.Time] `query:"created_at_on_or_before,omitzero" format:"date-time" json:"-"`
	OrganizationID      param.Opt[string]    `query:"organization_id,omitzero" format:"uuid" json:"-"`
	// Number of items per page
	PageSize param.Opt[int64] `query:"page_size,omitzero" json:"-"`
	// Token for pagination
	PageToken param.Opt[string] `query:"page_token,omitzero" json:"-"`
	ProjectID param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	// Filter by specific job IDs
	JobIDs []string `query:"job_ids,omitzero" json:"-"`
	// Filter by job status
	//
	// Any of "CANCELLED", "COMPLETED", "FAILED", "PENDING", "RUNNING".
	Status ClassifyListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ClassifyListParams]'s query parameters as `url.Values`.
func (r ClassifyListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by job status
type ClassifyListParamsStatus string

const (
	ClassifyListParamsStatusCancelled ClassifyListParamsStatus = "CANCELLED"
	ClassifyListParamsStatusCompleted ClassifyListParamsStatus = "COMPLETED"
	ClassifyListParamsStatusFailed    ClassifyListParamsStatus = "FAILED"
	ClassifyListParamsStatusPending   ClassifyListParamsStatus = "PENDING"
	ClassifyListParamsStatusRunning   ClassifyListParamsStatus = "RUNNING"
)

type ClassifyDeleteParams struct {
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [ClassifyDeleteParams]'s query parameters as `url.Values`.
func (r ClassifyDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ClassifyCancelParams struct {
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [ClassifyCancelParams]'s query parameters as `url.Values`.
func (r ClassifyCancelParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ClassifyGetParams struct {
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	// Additional fields to include: usage
	Expand []string `query:"expand,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ClassifyGetParams]'s query parameters as `url.Values`.
func (r ClassifyGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ClassifyGetCompletionParams struct {
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	// Longest time to hold the request, in seconds. The server may answer sooner.
	TimeoutSeconds param.Opt[float64] `query:"timeout_seconds,omitzero" json:"-"`
	// How far along the job must be for the request to answer.
	//
	// Any of "running", "terminal".
	Condition ClassifyGetCompletionParamsCondition `query:"condition,omitzero" json:"-"`
	// Additional fields to include: usage
	Expand []string `query:"expand,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ClassifyGetCompletionParams]'s query parameters as
// `url.Values`.
func (r ClassifyGetCompletionParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// How far along the job must be for the request to answer.
type ClassifyGetCompletionParamsCondition string

const (
	ClassifyGetCompletionParamsConditionRunning  ClassifyGetCompletionParamsCondition = "running"
	ClassifyGetCompletionParamsConditionTerminal ClassifyGetCompletionParamsCondition = "terminal"
)
