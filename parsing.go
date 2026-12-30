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
	"github.com/run-llama/llama-parse-go/internal/requestconfig"
	"github.com/run-llama/llama-parse-go/option"
	"github.com/run-llama/llama-parse-go/packages/pagination"
	"github.com/run-llama/llama-parse-go/packages/param"
	"github.com/run-llama/llama-parse-go/packages/respjson"
)

// ParsingService contains methods and other services that help with interacting
// with the llama-cloud API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewParsingService] method instead.
type ParsingService struct {
	options []option.RequestOption
}

// NewParsingService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewParsingService(opts ...option.RequestOption) (r ParsingService) {
	r = ParsingService{}
	r.options = opts
	return
}

// Parse a file by file ID or URL.
//
// Provide either `file_id` (a previously uploaded file) or `source_url` (a
// publicly accessible URL). Configure parsing with options like `tier`,
// `target_pages`, and `lang`.
//
// ## Tiers
//
// - `fast` — rule-based, cheapest, no AI
// - `cost_effective` — balanced speed and quality
// - `agentic` — full AI-powered parsing
// - `agentic_plus` — premium AI with specialized features
//
// The job runs asynchronously. Poll `GET /parse/{job_id}` with `expand=text` or
// `expand=markdown` to retrieve results.
func (r *ParsingService) New(ctx context.Context, params ParsingNewParams, opts ...option.RequestOption) (res *ParsingNewResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "api/v2/parse"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// List parse jobs for the current project.
//
// Filter by `status` or creation date range. Results are paginated — use
// `page_token` from the response to fetch subsequent pages.
func (r *ParsingService) List(ctx context.Context, query ParsingListParams, opts ...option.RequestOption) (res *pagination.PaginatedCursor[ParsingListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "api/v2/parse"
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

// List parse jobs for the current project.
//
// Filter by `status` or creation date range. Results are paginated — use
// `page_token` from the response to fetch subsequent pages.
func (r *ParsingService) ListAutoPaging(ctx context.Context, query ParsingListParams, opts ...option.RequestOption) *pagination.PaginatedCursorAutoPager[ParsingListResponse] {
	return pagination.NewPaginatedCursorAutoPager(r.List(ctx, query, opts...))
}

// Delete a parse job and its results.
//
// The job must be in a terminal state (COMPLETED, FAILED, CANCELLED). Cancel a job
// that is still running before deleting it.
//
// Returns the identifiers of the deleted job.
func (r *ParsingService) Delete(ctx context.Context, jobID string, body ParsingDeleteParams, opts ...option.RequestOption) (res *ParsingDeleteResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/parse/%s", url.PathEscape(jobID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Cancel a running parse job.
//
// Stops processing and marks the job as CANCELLED. Returns the updated job. Jobs
// already in a terminal state (COMPLETED, FAILED, CANCELLED) cannot be cancelled.
func (r *ParsingService) Cancel(ctx context.Context, jobID string, body ParsingCancelParams, opts ...option.RequestOption) (res *ParsingCancelResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/parse/%s/cancel", url.PathEscape(jobID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a parse job with optional expanded content.
//
// By default returns job metadata only. Use `expand` to include parsed content:
//
// - `text` — plain text output
// - `markdown` — markdown output
// - `items` — structured page-by-page output
// - `job_metadata` — processing details
// - `usage` — credits billed against the job
//
// Content metadata fields (e.g. `text_content_metadata`) return presigned URLs for
// downloading large results.
func (r *ParsingService) Get(ctx context.Context, jobID string, query ParsingGetParams, opts ...option.RequestOption) (res *ParsingGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/parse/%s", url.PathEscape(jobID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Retrieve a parse job once it reaches a status (long-polling).
//
// The request stays open until the job reaches `condition` or `timeout_seconds`
// passes, then returns the job as `GET /parse/{job_id}` does, `expand` included.
// `terminal` (the default) waits for COMPLETED, FAILED or CANCELLED; `running`
// returns once the job has started or finished.
//
// The `X-Wait-Outcome` header says why the request ended: `met` when the job
// reached the condition, `timeout` when the wait ended before the job got there
// (send the request again to keep waiting), and `skipped` when the server answered
// without waiting (pause a second or two before asking again).
func (r *ParsingService) GetCompletion(ctx context.Context, jobID string, query ParsingGetCompletionParams, opts ...option.RequestOption) (res *ParsingGetCompletionResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/parse/%s/completion", url.PathEscape(jobID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// List the parse versions accepted by each tier and what `latest` resolves to.
func (r *ParsingService) ListVersions(ctx context.Context, opts ...option.RequestOption) (res *ParsingListVersionsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "api/v2/parse/versions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Bounding box with coordinates and optional metadata.
type BBox struct {
	// Height of the bounding box
	H float64 `json:"h" api:"required"`
	// Width of the bounding box
	W float64 `json:"w" api:"required"`
	// X coordinate of the bounding box
	X float64 `json:"x" api:"required"`
	// Y coordinate of the bounding box
	Y float64 `json:"y" api:"required"`
	// Confidence score
	Confidence float64 `json:"confidence" api:"nullable"`
	// End index in the text
	EndIndex int64 `json:"end_index" api:"nullable"`
	// Filename of the saved layout image cut from this region; equals `filename` of an
	// `images_content_metadata` entry.
	ImageFilename string `json:"image_filename" api:"nullable"`
	// Label for the bounding box
	Label string `json:"label" api:"nullable"`
	// Optional visual text rotation angle in degrees. Omitted when unrotated.
	R float64 `json:"r" api:"nullable"`
	// Start index in the text
	StartIndex int64 `json:"start_index" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		H             respjson.Field
		W             respjson.Field
		X             respjson.Field
		Y             respjson.Field
		Confidence    respjson.Field
		EndIndex      respjson.Field
		ImageFilename respjson.Field
		Label         respjson.Field
		R             respjson.Field
		StartIndex    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BBox) RawJSON() string { return r.JSON.raw }
func (r *BBox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CodeItem struct {
	// Markdown representation preserving formatting
	Md string `json:"md" api:"required"`
	// Code content
	Value string `json:"value" api:"required"`
	// List of bounding boxes
	Bbox []BBox `json:"bbox" api:"nullable"`
	// Agentic Max: a short generated description of the Mermaid diagram this code
	// block holds, when no image item surrounds it. Model-written, not printed on the
	// page; absent when not generated
	Description string `json:"description" api:"nullable"`
	// Programming language identifier
	Language string `json:"language" api:"nullable"`
	// Code block item type
	//
	// Any of "code".
	Type CodeItemType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Md          respjson.Field
		Value       respjson.Field
		Bbox        respjson.Field
		Description respjson.Field
		Language    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CodeItem) RawJSON() string { return r.JSON.raw }
func (r *CodeItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Code block item type
type CodeItemType string

const (
	CodeItemTypeCode CodeItemType = "code"
)

// Enum for representing the different available page error handling modes.
type FailPageMode string

const (
	FailPageModeBlankPage    FailPageMode = "blank_page"
	FailPageModeErrorMessage FailPageMode = "error_message"
	FailPageModeRawText      FailPageMode = "raw_text"
)

type FooterItem struct {
	// List of items within the footer
	Items []FooterItemItemUnion `json:"items" api:"required"`
	// Markdown representation preserving formatting
	Md string `json:"md" api:"required"`
	// List of bounding boxes
	Bbox []BBox `json:"bbox" api:"nullable"`
	// Page footer container
	//
	// Any of "footer".
	Type FooterItemType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Md          respjson.Field
		Bbox        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FooterItem) RawJSON() string { return r.JSON.raw }
func (r *FooterItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FooterItemItemUnion contains all possible properties and values from [CodeItem],
// [HeadingItem], [ImageItem], [LinkItem], [ListItem], [TableItem], [TextItem].
//
// Use the [FooterItemItemUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FooterItemItemUnion struct {
	Md          string `json:"md"`
	Value       string `json:"value"`
	Bbox        []BBox `json:"bbox"`
	Description string `json:"description"`
	// This field is from variant [CodeItem].
	Language string `json:"language"`
	// Any of "code", "heading", "image", "link", "list", "table", "text".
	Type string `json:"type"`
	// This field is from variant [HeadingItem].
	Level int64 `json:"level"`
	// This field is from variant [ImageItem].
	Caption string `json:"caption"`
	URL     string `json:"url"`
	// This field is from variant [LinkItem].
	Text string `json:"text"`
	// This field is from variant [ListItem].
	Items []ListItemItemUnion `json:"items"`
	// This field is from variant [ListItem].
	Ordered bool `json:"ordered"`
	// This field is from variant [TableItem].
	Csv string `json:"csv"`
	// This field is from variant [TableItem].
	HTML string `json:"html"`
	// This field is from variant [TableItem].
	Rows [][]*TableItemRowUnion `json:"rows"`
	// This field is from variant [TableItem].
	CellStyles []TableItemCellStyle `json:"cell_styles"`
	// This field is from variant [TableItem].
	MergedFromPages []int64 `json:"merged_from_pages"`
	// This field is from variant [TableItem].
	MergedIntoPage int64 `json:"merged_into_page"`
	// This field is from variant [TableItem].
	ParseConcerns []TableItemParseConcern `json:"parse_concerns"`
	JSON          struct {
		Md              respjson.Field
		Value           respjson.Field
		Bbox            respjson.Field
		Description     respjson.Field
		Language        respjson.Field
		Type            respjson.Field
		Level           respjson.Field
		Caption         respjson.Field
		URL             respjson.Field
		Text            respjson.Field
		Items           respjson.Field
		Ordered         respjson.Field
		Csv             respjson.Field
		HTML            respjson.Field
		Rows            respjson.Field
		CellStyles      respjson.Field
		MergedFromPages respjson.Field
		MergedIntoPage  respjson.Field
		ParseConcerns   respjson.Field
		raw             string
	} `json:"-"`
}

// anyFooterItemItem is implemented by each variant of [FooterItemItemUnion] to add
// type safety for the return type of [FooterItemItemUnion.AsAny]
type anyFooterItemItem interface {
	implFooterItemItemUnion()
}

func (CodeItem) implFooterItemItemUnion()    {}
func (HeadingItem) implFooterItemItemUnion() {}
func (ImageItem) implFooterItemItemUnion()   {}
func (LinkItem) implFooterItemItemUnion()    {}
func (ListItem) implFooterItemItemUnion()    {}
func (TableItem) implFooterItemItemUnion()   {}
func (TextItem) implFooterItemItemUnion()    {}

// Use the following switch statement to find the correct variant
//
//	switch variant := FooterItemItemUnion.AsAny().(type) {
//	case llamacloud.CodeItem:
//	case llamacloud.HeadingItem:
//	case llamacloud.ImageItem:
//	case llamacloud.LinkItem:
//	case llamacloud.ListItem:
//	case llamacloud.TableItem:
//	case llamacloud.TextItem:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u FooterItemItemUnion) AsAny() anyFooterItemItem {
	switch u.Type {
	case "code":
		return u.AsCode()
	case "heading":
		return u.AsHeading()
	case "image":
		return u.AsImage()
	case "link":
		return u.AsLink()
	case "list":
		return u.AsList()
	case "table":
		return u.AsTable()
	case "text":
		return u.AsText()
	}
	return nil
}

func (u FooterItemItemUnion) AsCode() (v CodeItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FooterItemItemUnion) AsHeading() (v HeadingItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FooterItemItemUnion) AsImage() (v ImageItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FooterItemItemUnion) AsLink() (v LinkItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FooterItemItemUnion) AsList() (v ListItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FooterItemItemUnion) AsTable() (v TableItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FooterItemItemUnion) AsText() (v TextItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FooterItemItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FooterItemItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Page footer container
type FooterItemType string

const (
	FooterItemTypeFooter FooterItemType = "footer"
)

// One form detected on a page, in two representations of the same content.
type Form struct {
	// Structured representation: an ordered tree of sections, fields, tables, and text
	Json []FormJsonUnion `json:"json" api:"required"`
	// Flattened list representation of the same content
	List FormListItem `json:"list" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Json        respjson.Field
		List        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Form) RawJSON() string { return r.JSON.raw }
func (r *Form) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormJsonUnion contains all possible properties and values from [FormField],
// [FormSection], [FormTable], [FormText].
//
// Use the [FormJsonUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FormJsonUnion struct {
	// This field is from variant [FormField].
	Field FormFieldField `json:"field"`
	ID    string         `json:"id"`
	Bbox  []BBox         `json:"bbox"`
	// This field is a union of [FormFieldGrounding], [FormSectionGrounding],
	// [FormTableGrounding], [FormTextGrounding]
	Grounding FormJsonUnionGrounding `json:"grounding"`
	// This field is from variant [FormField].
	IsEmpty bool   `json:"isEmpty"`
	Label   string `json:"label"`
	// This field is from variant [FormField].
	LabelMarkdownSpan []any `json:"label_markdown_span"`
	MarkdownSpan      []any `json:"markdown_span"`
	// Any of "field", "section", "table", "text".
	Type string `json:"type"`
	// This field is a union of [FormFieldValueUnion], [string]
	Value FormJsonUnionValue `json:"value"`
	// This field is from variant [FormField].
	ValueItems []FormFieldValueItemUnion `json:"valueItems"`
	// This field is from variant [FormSection].
	Items []FormSectionItemUnion `json:"items"`
	// This field is from variant [FormTable].
	Rows [][]*FormTableRowUnion `json:"rows"`
	// This field is from variant [FormTable].
	Columns []string `json:"columns"`
	// This field is from variant [FormTable].
	HTML string `json:"html"`
	JSON struct {
		Field             respjson.Field
		ID                respjson.Field
		Bbox              respjson.Field
		Grounding         respjson.Field
		IsEmpty           respjson.Field
		Label             respjson.Field
		LabelMarkdownSpan respjson.Field
		MarkdownSpan      respjson.Field
		Type              respjson.Field
		Value             respjson.Field
		ValueItems        respjson.Field
		Items             respjson.Field
		Rows              respjson.Field
		Columns           respjson.Field
		HTML              respjson.Field
		raw               string
	} `json:"-"`
}

// anyFormJson is implemented by each variant of [FormJsonUnion] to add type safety
// for the return type of [FormJsonUnion.AsAny]
type anyFormJson interface {
	implFormJsonUnion()
}

func (FormField) implFormJsonUnion()   {}
func (FormSection) implFormJsonUnion() {}
func (FormTable) implFormJsonUnion()   {}
func (FormText) implFormJsonUnion()    {}

// Use the following switch statement to find the correct variant
//
//	switch variant := FormJsonUnion.AsAny().(type) {
//	case llamacloud.FormField:
//	case llamacloud.FormSection:
//	case llamacloud.FormTable:
//	case llamacloud.FormText:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u FormJsonUnion) AsAny() anyFormJson {
	switch u.Type {
	case "field":
		return u.AsField()
	case "section":
		return u.AsSection()
	case "table":
		return u.AsTable()
	case "text":
		return u.AsText()
	}
	return nil
}

func (u FormJsonUnion) AsField() (v FormField) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormJsonUnion) AsSection() (v FormSection) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormJsonUnion) AsTable() (v FormTable) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormJsonUnion) AsText() (v FormText) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FormJsonUnion) RawJSON() string { return u.JSON.raw }

func (r *FormJsonUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormJsonUnionGrounding is an implicit subunion of [FormJsonUnion].
// FormJsonUnionGrounding provides convenient access to the sub-properties of the
// union.
//
// For type safety it is recommended to directly use a variant of the
// [FormJsonUnion].
type FormJsonUnionGrounding struct {
	// This field is a union of [FormFieldGroundingID], [FormSectionGroundingID],
	// [FormTableGroundingID], [FormTextGroundingID]
	ID FormJsonUnionGroundingID `json:"id"`
	// This field is a union of [FormFieldGroundingLabel], [FormSectionGroundingLabel],
	// [FormTableGroundingLabel], [FormTextGroundingLabel]
	Label FormJsonUnionGroundingLabel `json:"label"`
	// This field is a union of [FormFieldGroundingValue], [FormTextGroundingValue]
	Value FormJsonUnionGroundingValue `json:"value"`
	// This field is from variant [FormTableGrounding].
	Columns []FormTableGroundingColumn `json:"columns"`
	// This field is from variant [FormTableGrounding].
	Rows [][]FormTableGroundingRow `json:"rows"`
	JSON struct {
		ID      respjson.Field
		Label   respjson.Field
		Value   respjson.Field
		Columns respjson.Field
		Rows    respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormJsonUnionGrounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormJsonUnionGroundingID is an implicit subunion of [FormJsonUnion].
// FormJsonUnionGroundingID provides convenient access to the sub-properties of the
// union.
//
// For type safety it is recommended to directly use a variant of the
// [FormJsonUnion].
type FormJsonUnionGroundingID struct {
	// This field is a union of [[]FormFieldGroundingIDLine],
	// [[]FormSectionGroundingIDLine], [[]FormTableGroundingIDLine],
	// [[]FormTextGroundingIDLine]
	Lines FormJsonUnionGroundingIDLines `json:"lines"`
	// This field is from variant [FormFieldGroundingID].
	Bbox BBox `json:"bbox"`
	JSON struct {
		Lines respjson.Field
		Bbox  respjson.Field
		raw   string
	} `json:"-"`
}

func (r *FormJsonUnionGroundingID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormJsonUnionGroundingIDLines is an implicit subunion of [FormJsonUnion].
// FormJsonUnionGroundingIDLines provides convenient access to the sub-properties
// of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormJsonUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLines]
type FormJsonUnionGroundingIDLines struct {
	// This field will be present if the value is a [[]FormFieldGroundingIDLine]
	// instead of an object.
	OfLines []FormFieldGroundingIDLine `json:",inline"`
	JSON    struct {
		OfLines respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormJsonUnionGroundingIDLines) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormJsonUnionGroundingLabel is an implicit subunion of [FormJsonUnion].
// FormJsonUnionGroundingLabel provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormJsonUnion].
type FormJsonUnionGroundingLabel struct {
	// This field is a union of [[]FormFieldGroundingLabelLine],
	// [[]FormSectionGroundingLabelLine], [[]FormTableGroundingLabelLine],
	// [[]FormTextGroundingLabelLine]
	Lines FormJsonUnionGroundingLabelLines `json:"lines"`
	// This field is from variant [FormFieldGroundingLabel].
	Bbox BBox `json:"bbox"`
	JSON struct {
		Lines respjson.Field
		Bbox  respjson.Field
		raw   string
	} `json:"-"`
}

func (r *FormJsonUnionGroundingLabel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormJsonUnionGroundingLabelLines is an implicit subunion of [FormJsonUnion].
// FormJsonUnionGroundingLabelLines provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormJsonUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLines]
type FormJsonUnionGroundingLabelLines struct {
	// This field will be present if the value is a [[]FormFieldGroundingLabelLine]
	// instead of an object.
	OfLines []FormFieldGroundingLabelLine `json:",inline"`
	JSON    struct {
		OfLines respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormJsonUnionGroundingLabelLines) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormJsonUnionGroundingValue is an implicit subunion of [FormJsonUnion].
// FormJsonUnionGroundingValue provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormJsonUnion].
type FormJsonUnionGroundingValue struct {
	// This field is a union of [[]FormFieldGroundingValueLine],
	// [[]FormTextGroundingValueLine]
	Lines FormJsonUnionGroundingValueLines `json:"lines"`
	// This field is from variant [FormFieldGroundingValue].
	Bbox BBox `json:"bbox"`
	JSON struct {
		Lines respjson.Field
		Bbox  respjson.Field
		raw   string
	} `json:"-"`
}

func (r *FormJsonUnionGroundingValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormJsonUnionGroundingValueLines is an implicit subunion of [FormJsonUnion].
// FormJsonUnionGroundingValueLines provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormJsonUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLines]
type FormJsonUnionGroundingValueLines struct {
	// This field will be present if the value is a [[]FormFieldGroundingValueLine]
	// instead of an object.
	OfLines []FormFieldGroundingValueLine `json:",inline"`
	JSON    struct {
		OfLines respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormJsonUnionGroundingValueLines) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormJsonUnionValue is an implicit subunion of [FormJsonUnion].
// FormJsonUnionValue provides convenient access to the sub-properties of the
// union.
//
// For type safety it is recommended to directly use a variant of the
// [FormJsonUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfBool]
type FormJsonUnionValue struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	JSON   struct {
		OfString respjson.Field
		OfBool   respjson.Field
		raw      string
	} `json:"-"`
}

func (r *FormJsonUnionValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One labeled form entry: a text input, checkbox, select group, or signature line.
type FormField struct {
	// Kind of entry: text (any free-text input), checkbox, single_select,
	// multi_select, or signature
	//
	// Any of "checkbox", "multi_select", "signature", "single_select", "text".
	Field FormFieldField `json:"field" api:"required"`
	// Field number/letter printed on the form (e.g. '1a'), if any
	ID string `json:"id" api:"nullable"`
	// Bounding boxes of the field's fillable area on the page.
	Bbox []BBox `json:"bbox" api:"nullable"`
	// Optional grounding for a field's printed text; boolean states have no text
	// spans.
	Grounding FormFieldGrounding `json:"grounding" api:"nullable"`
	// True for a printed-but-blank text field (mutually exclusive with value)
	IsEmpty bool `json:"isEmpty" api:"nullable"`
	// Printed field caption, if any
	Label string `json:"label" api:"nullable"`
	// `[start, end)` UTF-8 byte offsets of the field's printed caption (a table cell's
	// column header) in its page's `markdown` string, on some Agentic Plus jobs from
	// version 2026-11-19. Absent on other jobs and when it has no place in the
	// markdown
	LabelMarkdownSpan []any `json:"label_markdown_span" api:"nullable"`
	// `[start, end)` UTF-8 byte offsets of the field's value in its page's `markdown`
	// string, on some Agentic Plus jobs from version 2026-11-19. A checkbox covers its
	// `[x]` or `[ ]`, and a blank table cell covers the whole cell. Absent on other
	// jobs and when the value has no place in the markdown
	MarkdownSpan []any `json:"markdown_span" api:"nullable"`
	// Form field node
	//
	// Any of "field".
	Type FormFieldType `json:"type"`
	// Entered content: verbatim text for text fields, or a boolean for checkbox
	// (checked) and signature (signed). Absent on blank text fields and on select
	// groups
	Value FormFieldValueUnion `json:"value" api:"nullable"`
	// Options of a single_select/multi_select group (only on select fields)
	ValueItems []FormFieldValueItemUnion `json:"valueItems" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Field             respjson.Field
		ID                respjson.Field
		Bbox              respjson.Field
		Grounding         respjson.Field
		IsEmpty           respjson.Field
		Label             respjson.Field
		LabelMarkdownSpan respjson.Field
		MarkdownSpan      respjson.Field
		Type              respjson.Field
		Value             respjson.Field
		ValueItems        respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormField) RawJSON() string { return r.JSON.raw }
func (r *FormField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Kind of entry: text (any free-text input), checkbox, single_select,
// multi_select, or signature
type FormFieldField string

const (
	FormFieldFieldCheckbox     FormFieldField = "checkbox"
	FormFieldFieldMultiSelect  FormFieldField = "multi_select"
	FormFieldFieldSignature    FormFieldField = "signature"
	FormFieldFieldSingleSelect FormFieldField = "single_select"
	FormFieldFieldText         FormFieldField = "text"
)

// Optional grounding for a field's printed text; boolean states have no text
// spans.
type FormFieldGrounding struct {
	// Supported text with half-open UTF-8 byte spans into the complete property
	// string.
	ID FormFieldGroundingID `json:"id" api:"nullable"`
	// Supported text with half-open UTF-8 byte spans into the complete property
	// string.
	Label FormFieldGroundingLabel `json:"label" api:"nullable"`
	// Supported text with half-open UTF-8 byte spans into the complete property
	// string.
	Value FormFieldGroundingValue `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Label       respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGrounding) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGrounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Supported text with half-open UTF-8 byte spans into the complete property
// string.
type FormFieldGroundingID struct {
	// Supported lines. Word requests include supported words; gaps are valid. Boxes
	// use final page coordinates and optional local rotation r.
	Lines []FormFieldGroundingIDLine `json:"lines" api:"required"`
	// Bounding box with coordinates and optional metadata.
	Bbox BBox `json:"bbox" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		Bbox        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGroundingID) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGroundingID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded line of text with an optional per-word breakdown.
type FormFieldGroundingIDLine struct {
	// Line bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Per-word grounding within the line, when available
	Words []FormFieldGroundingIDLineWord `json:"words" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		Words       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGroundingIDLine) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGroundingIDLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded word: a `[start, end)` span in the source text and its bbox.
type FormFieldGroundingIDLineWord struct {
	// Word bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Set to 'glyph_advances' when supplied glyph advances positioned every character
	// box. An absent marker leaves the positioning method unknown. Older outputs can
	// omit it, and joined words can combine glyph-positioned and interpolated boxes.
	//
	// Any of "glyph_advances".
	CharGeometry string `json:"char_geometry" api:"nullable"`
	// Per-character grounding within the word, present when `granular_bboxes` includes
	// 'char' (Agentic Plus only). Boxes follow the glyph advances when available,
	// otherwise they divide the word box evenly.
	Chars []FormFieldGroundingIDLineWordChar `json:"chars" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox         respjson.Field
		Span         respjson.Field
		CharGeometry respjson.Field
		Chars        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGroundingIDLineWord) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGroundingIDLineWord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded character: a `[start, end)` span in the source text and its bbox.
type FormFieldGroundingIDLineWordChar struct {
	// Character bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGroundingIDLineWordChar) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGroundingIDLineWordChar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Supported text with half-open UTF-8 byte spans into the complete property
// string.
type FormFieldGroundingLabel struct {
	// Supported lines. Word requests include supported words; gaps are valid. Boxes
	// use final page coordinates and optional local rotation r.
	Lines []FormFieldGroundingLabelLine `json:"lines" api:"required"`
	// Bounding box with coordinates and optional metadata.
	Bbox BBox `json:"bbox" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		Bbox        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGroundingLabel) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGroundingLabel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded line of text with an optional per-word breakdown.
type FormFieldGroundingLabelLine struct {
	// Line bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Per-word grounding within the line, when available
	Words []FormFieldGroundingLabelLineWord `json:"words" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		Words       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGroundingLabelLine) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGroundingLabelLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded word: a `[start, end)` span in the source text and its bbox.
type FormFieldGroundingLabelLineWord struct {
	// Word bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Set to 'glyph_advances' when supplied glyph advances positioned every character
	// box. An absent marker leaves the positioning method unknown. Older outputs can
	// omit it, and joined words can combine glyph-positioned and interpolated boxes.
	//
	// Any of "glyph_advances".
	CharGeometry string `json:"char_geometry" api:"nullable"`
	// Per-character grounding within the word, present when `granular_bboxes` includes
	// 'char' (Agentic Plus only). Boxes follow the glyph advances when available,
	// otherwise they divide the word box evenly.
	Chars []FormFieldGroundingLabelLineWordChar `json:"chars" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox         respjson.Field
		Span         respjson.Field
		CharGeometry respjson.Field
		Chars        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGroundingLabelLineWord) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGroundingLabelLineWord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded character: a `[start, end)` span in the source text and its bbox.
type FormFieldGroundingLabelLineWordChar struct {
	// Character bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGroundingLabelLineWordChar) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGroundingLabelLineWordChar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Supported text with half-open UTF-8 byte spans into the complete property
// string.
type FormFieldGroundingValue struct {
	// Supported lines. Word requests include supported words; gaps are valid. Boxes
	// use final page coordinates and optional local rotation r.
	Lines []FormFieldGroundingValueLine `json:"lines" api:"required"`
	// Bounding box with coordinates and optional metadata.
	Bbox BBox `json:"bbox" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		Bbox        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGroundingValue) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGroundingValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded line of text with an optional per-word breakdown.
type FormFieldGroundingValueLine struct {
	// Line bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Per-word grounding within the line, when available
	Words []FormFieldGroundingValueLineWord `json:"words" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		Words       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGroundingValueLine) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGroundingValueLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded word: a `[start, end)` span in the source text and its bbox.
type FormFieldGroundingValueLineWord struct {
	// Word bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Set to 'glyph_advances' when supplied glyph advances positioned every character
	// box. An absent marker leaves the positioning method unknown. Older outputs can
	// omit it, and joined words can combine glyph-positioned and interpolated boxes.
	//
	// Any of "glyph_advances".
	CharGeometry string `json:"char_geometry" api:"nullable"`
	// Per-character grounding within the word, present when `granular_bboxes` includes
	// 'char' (Agentic Plus only). Boxes follow the glyph advances when available,
	// otherwise they divide the word box evenly.
	Chars []FormFieldGroundingValueLineWordChar `json:"chars" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox         respjson.Field
		Span         respjson.Field
		CharGeometry respjson.Field
		Chars        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGroundingValueLineWord) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGroundingValueLineWord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded character: a `[start, end)` span in the source text and its bbox.
type FormFieldGroundingValueLineWordChar struct {
	// Character bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormFieldGroundingValueLineWordChar) RawJSON() string { return r.JSON.raw }
func (r *FormFieldGroundingValueLineWordChar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Form field node
type FormFieldType string

const (
	FormFieldTypeField FormFieldType = "field"
)

// FormFieldValueUnion contains all possible properties and values from [string],
// [bool].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfBool]
type FormFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	JSON   struct {
		OfString respjson.Field
		OfBool   respjson.Field
		raw      string
	} `json:"-"`
}

func (u FormFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FormFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *FormFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormFieldValueItemUnion contains all possible properties and values from
// [FormField], [FormSection], [FormTable], [FormText].
//
// Use the [FormFieldValueItemUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FormFieldValueItemUnion struct {
	// This field is from variant [FormField].
	Field FormFieldField `json:"field"`
	ID    string         `json:"id"`
	Bbox  []BBox         `json:"bbox"`
	// This field is a union of [FormFieldGrounding], [FormSectionGrounding],
	// [FormTableGrounding], [FormTextGrounding]
	Grounding FormFieldValueItemUnionGrounding `json:"grounding"`
	// This field is from variant [FormField].
	IsEmpty bool   `json:"isEmpty"`
	Label   string `json:"label"`
	// This field is from variant [FormField].
	LabelMarkdownSpan []any `json:"label_markdown_span"`
	MarkdownSpan      []any `json:"markdown_span"`
	// Any of "field", "section", "table", "text".
	Type string `json:"type"`
	// This field is a union of [FormFieldValueUnion], [string]
	Value FormFieldValueItemUnionValue `json:"value"`
	// This field is from variant [FormField].
	ValueItems []FormFieldValueItemUnion `json:"valueItems"`
	// This field is from variant [FormSection].
	Items []FormSectionItemUnion `json:"items"`
	// This field is from variant [FormTable].
	Rows [][]*FormTableRowUnion `json:"rows"`
	// This field is from variant [FormTable].
	Columns []string `json:"columns"`
	// This field is from variant [FormTable].
	HTML string `json:"html"`
	JSON struct {
		Field             respjson.Field
		ID                respjson.Field
		Bbox              respjson.Field
		Grounding         respjson.Field
		IsEmpty           respjson.Field
		Label             respjson.Field
		LabelMarkdownSpan respjson.Field
		MarkdownSpan      respjson.Field
		Type              respjson.Field
		Value             respjson.Field
		ValueItems        respjson.Field
		Items             respjson.Field
		Rows              respjson.Field
		Columns           respjson.Field
		HTML              respjson.Field
		raw               string
	} `json:"-"`
}

// anyFormFieldValueItem is implemented by each variant of
// [FormFieldValueItemUnion] to add type safety for the return type of
// [FormFieldValueItemUnion.AsAny]
type anyFormFieldValueItem interface {
	implFormFieldValueItemUnion()
}

func (FormField) implFormFieldValueItemUnion()   {}
func (FormSection) implFormFieldValueItemUnion() {}
func (FormTable) implFormFieldValueItemUnion()   {}
func (FormText) implFormFieldValueItemUnion()    {}

// Use the following switch statement to find the correct variant
//
//	switch variant := FormFieldValueItemUnion.AsAny().(type) {
//	case llamacloud.FormField:
//	case llamacloud.FormSection:
//	case llamacloud.FormTable:
//	case llamacloud.FormText:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u FormFieldValueItemUnion) AsAny() anyFormFieldValueItem {
	switch u.Type {
	case "field":
		return u.AsField()
	case "section":
		return u.AsSection()
	case "table":
		return u.AsTable()
	case "text":
		return u.AsText()
	}
	return nil
}

func (u FormFieldValueItemUnion) AsField() (v FormField) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormFieldValueItemUnion) AsSection() (v FormSection) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormFieldValueItemUnion) AsTable() (v FormTable) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormFieldValueItemUnion) AsText() (v FormText) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FormFieldValueItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FormFieldValueItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormFieldValueItemUnionGrounding is an implicit subunion of
// [FormFieldValueItemUnion]. FormFieldValueItemUnionGrounding provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormFieldValueItemUnion].
type FormFieldValueItemUnionGrounding struct {
	// This field is a union of [FormFieldGroundingID], [FormSectionGroundingID],
	// [FormTableGroundingID], [FormTextGroundingID]
	ID FormFieldValueItemUnionGroundingID `json:"id"`
	// This field is a union of [FormFieldGroundingLabel], [FormSectionGroundingLabel],
	// [FormTableGroundingLabel], [FormTextGroundingLabel]
	Label FormFieldValueItemUnionGroundingLabel `json:"label"`
	// This field is a union of [FormFieldGroundingValue], [FormTextGroundingValue]
	Value FormFieldValueItemUnionGroundingValue `json:"value"`
	// This field is from variant [FormTableGrounding].
	Columns []FormTableGroundingColumn `json:"columns"`
	// This field is from variant [FormTableGrounding].
	Rows [][]FormTableGroundingRow `json:"rows"`
	JSON struct {
		ID      respjson.Field
		Label   respjson.Field
		Value   respjson.Field
		Columns respjson.Field
		Rows    respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormFieldValueItemUnionGrounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormFieldValueItemUnionGroundingID is an implicit subunion of
// [FormFieldValueItemUnion]. FormFieldValueItemUnionGroundingID provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormFieldValueItemUnion].
type FormFieldValueItemUnionGroundingID struct {
	// This field is a union of [[]FormFieldGroundingIDLine],
	// [[]FormSectionGroundingIDLine], [[]FormTableGroundingIDLine],
	// [[]FormTextGroundingIDLine]
	Lines FormFieldValueItemUnionGroundingIDLines `json:"lines"`
	// This field is from variant [FormFieldGroundingID].
	Bbox BBox `json:"bbox"`
	JSON struct {
		Lines respjson.Field
		Bbox  respjson.Field
		raw   string
	} `json:"-"`
}

func (r *FormFieldValueItemUnionGroundingID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormFieldValueItemUnionGroundingIDLines is an implicit subunion of
// [FormFieldValueItemUnion]. FormFieldValueItemUnionGroundingIDLines provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormFieldValueItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLines]
type FormFieldValueItemUnionGroundingIDLines struct {
	// This field will be present if the value is a [[]FormFieldGroundingIDLine]
	// instead of an object.
	OfLines []FormFieldGroundingIDLine `json:",inline"`
	JSON    struct {
		OfLines respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormFieldValueItemUnionGroundingIDLines) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormFieldValueItemUnionGroundingLabel is an implicit subunion of
// [FormFieldValueItemUnion]. FormFieldValueItemUnionGroundingLabel provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormFieldValueItemUnion].
type FormFieldValueItemUnionGroundingLabel struct {
	// This field is a union of [[]FormFieldGroundingLabelLine],
	// [[]FormSectionGroundingLabelLine], [[]FormTableGroundingLabelLine],
	// [[]FormTextGroundingLabelLine]
	Lines FormFieldValueItemUnionGroundingLabelLines `json:"lines"`
	// This field is from variant [FormFieldGroundingLabel].
	Bbox BBox `json:"bbox"`
	JSON struct {
		Lines respjson.Field
		Bbox  respjson.Field
		raw   string
	} `json:"-"`
}

func (r *FormFieldValueItemUnionGroundingLabel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormFieldValueItemUnionGroundingLabelLines is an implicit subunion of
// [FormFieldValueItemUnion]. FormFieldValueItemUnionGroundingLabelLines provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormFieldValueItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLines]
type FormFieldValueItemUnionGroundingLabelLines struct {
	// This field will be present if the value is a [[]FormFieldGroundingLabelLine]
	// instead of an object.
	OfLines []FormFieldGroundingLabelLine `json:",inline"`
	JSON    struct {
		OfLines respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormFieldValueItemUnionGroundingLabelLines) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormFieldValueItemUnionGroundingValue is an implicit subunion of
// [FormFieldValueItemUnion]. FormFieldValueItemUnionGroundingValue provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormFieldValueItemUnion].
type FormFieldValueItemUnionGroundingValue struct {
	// This field is a union of [[]FormFieldGroundingValueLine],
	// [[]FormTextGroundingValueLine]
	Lines FormFieldValueItemUnionGroundingValueLines `json:"lines"`
	// This field is from variant [FormFieldGroundingValue].
	Bbox BBox `json:"bbox"`
	JSON struct {
		Lines respjson.Field
		Bbox  respjson.Field
		raw   string
	} `json:"-"`
}

func (r *FormFieldValueItemUnionGroundingValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormFieldValueItemUnionGroundingValueLines is an implicit subunion of
// [FormFieldValueItemUnion]. FormFieldValueItemUnionGroundingValueLines provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormFieldValueItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLines]
type FormFieldValueItemUnionGroundingValueLines struct {
	// This field will be present if the value is a [[]FormFieldGroundingValueLine]
	// instead of an object.
	OfLines []FormFieldGroundingValueLine `json:",inline"`
	JSON    struct {
		OfLines respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormFieldValueItemUnionGroundingValueLines) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormFieldValueItemUnionValue is an implicit subunion of
// [FormFieldValueItemUnion]. FormFieldValueItemUnionValue provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormFieldValueItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfBool]
type FormFieldValueItemUnionValue struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	JSON   struct {
		OfString respjson.Field
		OfBool   respjson.Field
		raw      string
	} `json:"-"`
}

func (r *FormFieldValueItemUnionValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The list representation of form content: nested lists of rendered field lines.
type FormListItem struct {
	// Nested lines and sub-lists, in the form's reading order
	Items []FormListItemItemUnion `json:"items" api:"required"`
	// Markdown representation of this list
	Md string `json:"md" api:"required"`
	// Whether the list is ordered
	Ordered bool `json:"ordered" api:"required"`
	// List node
	//
	// Any of "list".
	Type FormListItemType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Md          respjson.Field
		Ordered     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormListItem) RawJSON() string { return r.JSON.raw }
func (r *FormListItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormListItemItemUnion contains all possible properties and values from
// [FormListTextItem], [FormListItem].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FormListItemItemUnion struct {
	Md string `json:"md"`
	// This field is from variant [FormListTextItem].
	Value string `json:"value"`
	Type  string `json:"type"`
	// This field is from variant [FormListItem].
	Items []FormListItemItemUnion `json:"items"`
	// This field is from variant [FormListItem].
	Ordered bool `json:"ordered"`
	JSON    struct {
		Md      respjson.Field
		Value   respjson.Field
		Type    respjson.Field
		Items   respjson.Field
		Ordered respjson.Field
		raw     string
	} `json:"-"`
}

func (u FormListItemItemUnion) AsFormListTextItem() (v FormListTextItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormListItemItemUnion) AsFormListItem() (v FormListItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FormListItemItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FormListItemItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// List node
type FormListItemType string

const (
	FormListItemTypeList FormListItemType = "list"
)

// One line of a form's list representation.
type FormListTextItem struct {
	// Markdown representation of the line
	Md string `json:"md" api:"required"`
	// Line content (e.g. '[1a] Wages: 29,513')
	Value string `json:"value" api:"required"`
	// Text line
	//
	// Any of "text".
	Type FormListTextItemType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Md          respjson.Field
		Value       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormListTextItem) RawJSON() string { return r.JSON.raw }
func (r *FormListTextItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Text line
type FormListTextItemType string

const (
	FormListTextItemTypeText FormListTextItemType = "text"
)

// A grouping of form content, in the form's reading order.
type FormSection struct {
	// Child form nodes in reading order
	Items []FormSectionItemUnion `json:"items" api:"required"`
	// Identifier printed on the form (e.g. 'Part III'), if any
	ID string `json:"id" api:"nullable"`
	// Optional grounding for printed identifiers and headings.
	Grounding FormSectionGrounding `json:"grounding" api:"nullable"`
	// Printed section heading, if any
	Label string `json:"label" api:"nullable"`
	// `[start, end)` UTF-8 byte offsets of the section heading in its page's
	// `markdown` string, on some Agentic Plus jobs from version 2026-11-19. Absent on
	// other jobs and when it has no place in the markdown
	MarkdownSpan []any `json:"markdown_span" api:"nullable"`
	// Form section node
	//
	// Any of "section".
	Type FormSectionType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items        respjson.Field
		ID           respjson.Field
		Grounding    respjson.Field
		Label        respjson.Field
		MarkdownSpan respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormSection) RawJSON() string { return r.JSON.raw }
func (r *FormSection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormSectionItemUnion contains all possible properties and values from
// [FormField], [FormSection], [FormTable], [FormText].
//
// Use the [FormSectionItemUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FormSectionItemUnion struct {
	// This field is from variant [FormField].
	Field FormFieldField `json:"field"`
	ID    string         `json:"id"`
	Bbox  []BBox         `json:"bbox"`
	// This field is a union of [FormFieldGrounding], [FormSectionGrounding],
	// [FormTableGrounding], [FormTextGrounding]
	Grounding FormSectionItemUnionGrounding `json:"grounding"`
	// This field is from variant [FormField].
	IsEmpty bool   `json:"isEmpty"`
	Label   string `json:"label"`
	// This field is from variant [FormField].
	LabelMarkdownSpan []any `json:"label_markdown_span"`
	MarkdownSpan      []any `json:"markdown_span"`
	// Any of "field", "section", "table", "text".
	Type string `json:"type"`
	// This field is a union of [FormFieldValueUnion], [string]
	Value FormSectionItemUnionValue `json:"value"`
	// This field is from variant [FormField].
	ValueItems []FormFieldValueItemUnion `json:"valueItems"`
	// This field is from variant [FormSection].
	Items []FormSectionItemUnion `json:"items"`
	// This field is from variant [FormTable].
	Rows [][]*FormTableRowUnion `json:"rows"`
	// This field is from variant [FormTable].
	Columns []string `json:"columns"`
	// This field is from variant [FormTable].
	HTML string `json:"html"`
	JSON struct {
		Field             respjson.Field
		ID                respjson.Field
		Bbox              respjson.Field
		Grounding         respjson.Field
		IsEmpty           respjson.Field
		Label             respjson.Field
		LabelMarkdownSpan respjson.Field
		MarkdownSpan      respjson.Field
		Type              respjson.Field
		Value             respjson.Field
		ValueItems        respjson.Field
		Items             respjson.Field
		Rows              respjson.Field
		Columns           respjson.Field
		HTML              respjson.Field
		raw               string
	} `json:"-"`
}

// anyFormSectionItem is implemented by each variant of [FormSectionItemUnion] to
// add type safety for the return type of [FormSectionItemUnion.AsAny]
type anyFormSectionItem interface {
	implFormSectionItemUnion()
}

func (FormField) implFormSectionItemUnion()   {}
func (FormSection) implFormSectionItemUnion() {}
func (FormTable) implFormSectionItemUnion()   {}
func (FormText) implFormSectionItemUnion()    {}

// Use the following switch statement to find the correct variant
//
//	switch variant := FormSectionItemUnion.AsAny().(type) {
//	case llamacloud.FormField:
//	case llamacloud.FormSection:
//	case llamacloud.FormTable:
//	case llamacloud.FormText:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u FormSectionItemUnion) AsAny() anyFormSectionItem {
	switch u.Type {
	case "field":
		return u.AsField()
	case "section":
		return u.AsSection()
	case "table":
		return u.AsTable()
	case "text":
		return u.AsText()
	}
	return nil
}

func (u FormSectionItemUnion) AsField() (v FormField) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormSectionItemUnion) AsSection() (v FormSection) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormSectionItemUnion) AsTable() (v FormTable) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormSectionItemUnion) AsText() (v FormText) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FormSectionItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FormSectionItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormSectionItemUnionGrounding is an implicit subunion of [FormSectionItemUnion].
// FormSectionItemUnionGrounding provides convenient access to the sub-properties
// of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormSectionItemUnion].
type FormSectionItemUnionGrounding struct {
	// This field is a union of [FormFieldGroundingID], [FormSectionGroundingID],
	// [FormTableGroundingID], [FormTextGroundingID]
	ID FormSectionItemUnionGroundingID `json:"id"`
	// This field is a union of [FormFieldGroundingLabel], [FormSectionGroundingLabel],
	// [FormTableGroundingLabel], [FormTextGroundingLabel]
	Label FormSectionItemUnionGroundingLabel `json:"label"`
	// This field is a union of [FormFieldGroundingValue], [FormTextGroundingValue]
	Value FormSectionItemUnionGroundingValue `json:"value"`
	// This field is from variant [FormTableGrounding].
	Columns []FormTableGroundingColumn `json:"columns"`
	// This field is from variant [FormTableGrounding].
	Rows [][]FormTableGroundingRow `json:"rows"`
	JSON struct {
		ID      respjson.Field
		Label   respjson.Field
		Value   respjson.Field
		Columns respjson.Field
		Rows    respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormSectionItemUnionGrounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormSectionItemUnionGroundingID is an implicit subunion of
// [FormSectionItemUnion]. FormSectionItemUnionGroundingID provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormSectionItemUnion].
type FormSectionItemUnionGroundingID struct {
	// This field is a union of [[]FormFieldGroundingIDLine],
	// [[]FormSectionGroundingIDLine], [[]FormTableGroundingIDLine],
	// [[]FormTextGroundingIDLine]
	Lines FormSectionItemUnionGroundingIDLines `json:"lines"`
	// This field is from variant [FormFieldGroundingID].
	Bbox BBox `json:"bbox"`
	JSON struct {
		Lines respjson.Field
		Bbox  respjson.Field
		raw   string
	} `json:"-"`
}

func (r *FormSectionItemUnionGroundingID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormSectionItemUnionGroundingIDLines is an implicit subunion of
// [FormSectionItemUnion]. FormSectionItemUnionGroundingIDLines provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormSectionItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLines]
type FormSectionItemUnionGroundingIDLines struct {
	// This field will be present if the value is a [[]FormFieldGroundingIDLine]
	// instead of an object.
	OfLines []FormFieldGroundingIDLine `json:",inline"`
	JSON    struct {
		OfLines respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormSectionItemUnionGroundingIDLines) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormSectionItemUnionGroundingLabel is an implicit subunion of
// [FormSectionItemUnion]. FormSectionItemUnionGroundingLabel provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormSectionItemUnion].
type FormSectionItemUnionGroundingLabel struct {
	// This field is a union of [[]FormFieldGroundingLabelLine],
	// [[]FormSectionGroundingLabelLine], [[]FormTableGroundingLabelLine],
	// [[]FormTextGroundingLabelLine]
	Lines FormSectionItemUnionGroundingLabelLines `json:"lines"`
	// This field is from variant [FormFieldGroundingLabel].
	Bbox BBox `json:"bbox"`
	JSON struct {
		Lines respjson.Field
		Bbox  respjson.Field
		raw   string
	} `json:"-"`
}

func (r *FormSectionItemUnionGroundingLabel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormSectionItemUnionGroundingLabelLines is an implicit subunion of
// [FormSectionItemUnion]. FormSectionItemUnionGroundingLabelLines provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormSectionItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLines]
type FormSectionItemUnionGroundingLabelLines struct {
	// This field will be present if the value is a [[]FormFieldGroundingLabelLine]
	// instead of an object.
	OfLines []FormFieldGroundingLabelLine `json:",inline"`
	JSON    struct {
		OfLines respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormSectionItemUnionGroundingLabelLines) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormSectionItemUnionGroundingValue is an implicit subunion of
// [FormSectionItemUnion]. FormSectionItemUnionGroundingValue provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormSectionItemUnion].
type FormSectionItemUnionGroundingValue struct {
	// This field is a union of [[]FormFieldGroundingValueLine],
	// [[]FormTextGroundingValueLine]
	Lines FormSectionItemUnionGroundingValueLines `json:"lines"`
	// This field is from variant [FormFieldGroundingValue].
	Bbox BBox `json:"bbox"`
	JSON struct {
		Lines respjson.Field
		Bbox  respjson.Field
		raw   string
	} `json:"-"`
}

func (r *FormSectionItemUnionGroundingValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormSectionItemUnionGroundingValueLines is an implicit subunion of
// [FormSectionItemUnion]. FormSectionItemUnionGroundingValueLines provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormSectionItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLines]
type FormSectionItemUnionGroundingValueLines struct {
	// This field will be present if the value is a [[]FormFieldGroundingValueLine]
	// instead of an object.
	OfLines []FormFieldGroundingValueLine `json:",inline"`
	JSON    struct {
		OfLines respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormSectionItemUnionGroundingValueLines) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormSectionItemUnionValue is an implicit subunion of [FormSectionItemUnion].
// FormSectionItemUnionValue provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormSectionItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfBool]
type FormSectionItemUnionValue struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	JSON   struct {
		OfString respjson.Field
		OfBool   respjson.Field
		raw      string
	} `json:"-"`
}

func (r *FormSectionItemUnionValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Optional grounding for printed identifiers and headings.
type FormSectionGrounding struct {
	// Supported text with half-open UTF-8 byte spans into the complete property
	// string.
	ID FormSectionGroundingID `json:"id" api:"nullable"`
	// Supported text with half-open UTF-8 byte spans into the complete property
	// string.
	Label FormSectionGroundingLabel `json:"label" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Label       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormSectionGrounding) RawJSON() string { return r.JSON.raw }
func (r *FormSectionGrounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Supported text with half-open UTF-8 byte spans into the complete property
// string.
type FormSectionGroundingID struct {
	// Supported lines. Word requests include supported words; gaps are valid. Boxes
	// use final page coordinates and optional local rotation r.
	Lines []FormSectionGroundingIDLine `json:"lines" api:"required"`
	// Bounding box with coordinates and optional metadata.
	Bbox BBox `json:"bbox" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		Bbox        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormSectionGroundingID) RawJSON() string { return r.JSON.raw }
func (r *FormSectionGroundingID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded line of text with an optional per-word breakdown.
type FormSectionGroundingIDLine struct {
	// Line bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Per-word grounding within the line, when available
	Words []FormSectionGroundingIDLineWord `json:"words" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		Words       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormSectionGroundingIDLine) RawJSON() string { return r.JSON.raw }
func (r *FormSectionGroundingIDLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded word: a `[start, end)` span in the source text and its bbox.
type FormSectionGroundingIDLineWord struct {
	// Word bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Set to 'glyph_advances' when supplied glyph advances positioned every character
	// box. An absent marker leaves the positioning method unknown. Older outputs can
	// omit it, and joined words can combine glyph-positioned and interpolated boxes.
	//
	// Any of "glyph_advances".
	CharGeometry string `json:"char_geometry" api:"nullable"`
	// Per-character grounding within the word, present when `granular_bboxes` includes
	// 'char' (Agentic Plus only). Boxes follow the glyph advances when available,
	// otherwise they divide the word box evenly.
	Chars []FormSectionGroundingIDLineWordChar `json:"chars" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox         respjson.Field
		Span         respjson.Field
		CharGeometry respjson.Field
		Chars        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormSectionGroundingIDLineWord) RawJSON() string { return r.JSON.raw }
func (r *FormSectionGroundingIDLineWord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded character: a `[start, end)` span in the source text and its bbox.
type FormSectionGroundingIDLineWordChar struct {
	// Character bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormSectionGroundingIDLineWordChar) RawJSON() string { return r.JSON.raw }
func (r *FormSectionGroundingIDLineWordChar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Supported text with half-open UTF-8 byte spans into the complete property
// string.
type FormSectionGroundingLabel struct {
	// Supported lines. Word requests include supported words; gaps are valid. Boxes
	// use final page coordinates and optional local rotation r.
	Lines []FormSectionGroundingLabelLine `json:"lines" api:"required"`
	// Bounding box with coordinates and optional metadata.
	Bbox BBox `json:"bbox" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		Bbox        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormSectionGroundingLabel) RawJSON() string { return r.JSON.raw }
func (r *FormSectionGroundingLabel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded line of text with an optional per-word breakdown.
type FormSectionGroundingLabelLine struct {
	// Line bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Per-word grounding within the line, when available
	Words []FormSectionGroundingLabelLineWord `json:"words" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		Words       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormSectionGroundingLabelLine) RawJSON() string { return r.JSON.raw }
func (r *FormSectionGroundingLabelLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded word: a `[start, end)` span in the source text and its bbox.
type FormSectionGroundingLabelLineWord struct {
	// Word bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Set to 'glyph_advances' when supplied glyph advances positioned every character
	// box. An absent marker leaves the positioning method unknown. Older outputs can
	// omit it, and joined words can combine glyph-positioned and interpolated boxes.
	//
	// Any of "glyph_advances".
	CharGeometry string `json:"char_geometry" api:"nullable"`
	// Per-character grounding within the word, present when `granular_bboxes` includes
	// 'char' (Agentic Plus only). Boxes follow the glyph advances when available,
	// otherwise they divide the word box evenly.
	Chars []FormSectionGroundingLabelLineWordChar `json:"chars" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox         respjson.Field
		Span         respjson.Field
		CharGeometry respjson.Field
		Chars        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormSectionGroundingLabelLineWord) RawJSON() string { return r.JSON.raw }
func (r *FormSectionGroundingLabelLineWord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded character: a `[start, end)` span in the source text and its bbox.
type FormSectionGroundingLabelLineWordChar struct {
	// Character bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormSectionGroundingLabelLineWordChar) RawJSON() string { return r.JSON.raw }
func (r *FormSectionGroundingLabelLineWordChar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Form section node
type FormSectionType string

const (
	FormSectionTypeSection FormSectionType = "section"
)

// A fillable grid printed on the form: repeating records or a row-by-column
// matrix.
type FormTable struct {
	// Table cells: a verbatim string, null for a printed-but-blank cell, or an object
	// holding the cell's own form nodes
	Rows [][]*FormTableRowUnion `json:"rows" api:"required"`
	// Identifier printed on the form, if any
	ID string `json:"id" api:"nullable"`
	// Bounding boxes of the table's fillable regions on the page.
	Bbox []BBox `json:"bbox" api:"nullable"`
	// Printed column headers in order, if any
	Columns []string `json:"columns" api:"nullable"`
	// Scalar text grounding aligned with the table's columns and ragged rows.
	Grounding FormTableGrounding `json:"grounding" api:"nullable"`
	// HTML representation of the table, as a regular table item has.
	HTML string `json:"html" api:"nullable"`
	// Printed table caption, if any
	Label string `json:"label" api:"nullable"`
	// `[start, end)` UTF-8 byte offsets of the table caption in its page's `markdown`
	// string, on some Agentic Plus jobs from version 2026-11-19. Absent on other jobs
	// and when it has no place in the markdown
	MarkdownSpan []any `json:"markdown_span" api:"nullable"`
	// Form table node
	//
	// Any of "table".
	Type FormTableType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Rows         respjson.Field
		ID           respjson.Field
		Bbox         respjson.Field
		Columns      respjson.Field
		Grounding    respjson.Field
		HTML         respjson.Field
		Label        respjson.Field
		MarkdownSpan respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTable) RawJSON() string { return r.JSON.raw }
func (r *FormTable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormTableRowUnion contains all possible properties and values from [string],
// [FormTableCellItems].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type FormTableRowUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [FormTableCellItems].
	Items []FormTableCellItemsItemUnion `json:"items"`
	JSON  struct {
		OfString respjson.Field
		Items    respjson.Field
		raw      string
	} `json:"-"`
}

func (u FormTableRowUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormTableRowUnion) AsFormTableCellItems() (v FormTableCellItems) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FormTableRowUnion) RawJSON() string { return u.JSON.raw }

func (r *FormTableRowUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Scalar text grounding aligned with the table's columns and ragged rows.
type FormTableGrounding struct {
	// Supported text with half-open UTF-8 byte spans into the complete property
	// string.
	ID FormTableGroundingID `json:"id" api:"nullable"`
	// Column text grounding in source order; blank slots have empty lines
	Columns []FormTableGroundingColumn `json:"columns" api:"nullable"`
	// Supported text with half-open UTF-8 byte spans into the complete property
	// string.
	Label FormTableGroundingLabel `json:"label" api:"nullable"`
	// Scalar cell text grounding aligned with rows; blank and structured slots have
	// empty lines. Structured children carry their own grounding.
	Rows [][]FormTableGroundingRow `json:"rows" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Columns     respjson.Field
		Label       respjson.Field
		Rows        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGrounding) RawJSON() string { return r.JSON.raw }
func (r *FormTableGrounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Supported text with half-open UTF-8 byte spans into the complete property
// string.
type FormTableGroundingID struct {
	// Supported lines. Word requests include supported words; gaps are valid. Boxes
	// use final page coordinates and optional local rotation r.
	Lines []FormTableGroundingIDLine `json:"lines" api:"required"`
	// Bounding box with coordinates and optional metadata.
	Bbox BBox `json:"bbox" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		Bbox        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingID) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded line of text with an optional per-word breakdown.
type FormTableGroundingIDLine struct {
	// Line bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Per-word grounding within the line, when available
	Words []FormTableGroundingIDLineWord `json:"words" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		Words       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingIDLine) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingIDLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded word: a `[start, end)` span in the source text and its bbox.
type FormTableGroundingIDLineWord struct {
	// Word bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Set to 'glyph_advances' when supplied glyph advances positioned every character
	// box. An absent marker leaves the positioning method unknown. Older outputs can
	// omit it, and joined words can combine glyph-positioned and interpolated boxes.
	//
	// Any of "glyph_advances".
	CharGeometry string `json:"char_geometry" api:"nullable"`
	// Per-character grounding within the word, present when `granular_bboxes` includes
	// 'char' (Agentic Plus only). Boxes follow the glyph advances when available,
	// otherwise they divide the word box evenly.
	Chars []FormTableGroundingIDLineWordChar `json:"chars" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox         respjson.Field
		Span         respjson.Field
		CharGeometry respjson.Field
		Chars        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingIDLineWord) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingIDLineWord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded character: a `[start, end)` span in the source text and its bbox.
type FormTableGroundingIDLineWordChar struct {
	// Character bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingIDLineWordChar) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingIDLineWordChar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Supported text with half-open UTF-8 byte spans into the complete property
// string.
type FormTableGroundingColumn struct {
	// Supported lines. Word requests include supported words; gaps are valid. Boxes
	// use final page coordinates and optional local rotation r.
	Lines []FormTableGroundingColumnLine `json:"lines" api:"required"`
	// Bounding box with coordinates and optional metadata.
	Bbox BBox `json:"bbox" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		Bbox        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingColumn) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingColumn) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded line of text with an optional per-word breakdown.
type FormTableGroundingColumnLine struct {
	// Line bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Per-word grounding within the line, when available
	Words []FormTableGroundingColumnLineWord `json:"words" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		Words       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingColumnLine) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingColumnLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded word: a `[start, end)` span in the source text and its bbox.
type FormTableGroundingColumnLineWord struct {
	// Word bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Set to 'glyph_advances' when supplied glyph advances positioned every character
	// box. An absent marker leaves the positioning method unknown. Older outputs can
	// omit it, and joined words can combine glyph-positioned and interpolated boxes.
	//
	// Any of "glyph_advances".
	CharGeometry string `json:"char_geometry" api:"nullable"`
	// Per-character grounding within the word, present when `granular_bboxes` includes
	// 'char' (Agentic Plus only). Boxes follow the glyph advances when available,
	// otherwise they divide the word box evenly.
	Chars []FormTableGroundingColumnLineWordChar `json:"chars" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox         respjson.Field
		Span         respjson.Field
		CharGeometry respjson.Field
		Chars        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingColumnLineWord) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingColumnLineWord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded character: a `[start, end)` span in the source text and its bbox.
type FormTableGroundingColumnLineWordChar struct {
	// Character bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingColumnLineWordChar) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingColumnLineWordChar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Supported text with half-open UTF-8 byte spans into the complete property
// string.
type FormTableGroundingLabel struct {
	// Supported lines. Word requests include supported words; gaps are valid. Boxes
	// use final page coordinates and optional local rotation r.
	Lines []FormTableGroundingLabelLine `json:"lines" api:"required"`
	// Bounding box with coordinates and optional metadata.
	Bbox BBox `json:"bbox" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		Bbox        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingLabel) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingLabel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded line of text with an optional per-word breakdown.
type FormTableGroundingLabelLine struct {
	// Line bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Per-word grounding within the line, when available
	Words []FormTableGroundingLabelLineWord `json:"words" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		Words       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingLabelLine) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingLabelLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded word: a `[start, end)` span in the source text and its bbox.
type FormTableGroundingLabelLineWord struct {
	// Word bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Set to 'glyph_advances' when supplied glyph advances positioned every character
	// box. An absent marker leaves the positioning method unknown. Older outputs can
	// omit it, and joined words can combine glyph-positioned and interpolated boxes.
	//
	// Any of "glyph_advances".
	CharGeometry string `json:"char_geometry" api:"nullable"`
	// Per-character grounding within the word, present when `granular_bboxes` includes
	// 'char' (Agentic Plus only). Boxes follow the glyph advances when available,
	// otherwise they divide the word box evenly.
	Chars []FormTableGroundingLabelLineWordChar `json:"chars" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox         respjson.Field
		Span         respjson.Field
		CharGeometry respjson.Field
		Chars        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingLabelLineWord) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingLabelLineWord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded character: a `[start, end)` span in the source text and its bbox.
type FormTableGroundingLabelLineWordChar struct {
	// Character bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingLabelLineWordChar) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingLabelLineWordChar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Supported text with half-open UTF-8 byte spans into the complete property
// string.
type FormTableGroundingRow struct {
	// Supported lines. Word requests include supported words; gaps are valid. Boxes
	// use final page coordinates and optional local rotation r.
	Lines []FormTableGroundingRowLine `json:"lines" api:"required"`
	// Bounding box with coordinates and optional metadata.
	Bbox BBox `json:"bbox" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		Bbox        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingRow) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingRow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded line of text with an optional per-word breakdown.
type FormTableGroundingRowLine struct {
	// Line bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Per-word grounding within the line, when available
	Words []FormTableGroundingRowLineWord `json:"words" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		Words       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingRowLine) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingRowLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded word: a `[start, end)` span in the source text and its bbox.
type FormTableGroundingRowLineWord struct {
	// Word bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Set to 'glyph_advances' when supplied glyph advances positioned every character
	// box. An absent marker leaves the positioning method unknown. Older outputs can
	// omit it, and joined words can combine glyph-positioned and interpolated boxes.
	//
	// Any of "glyph_advances".
	CharGeometry string `json:"char_geometry" api:"nullable"`
	// Per-character grounding within the word, present when `granular_bboxes` includes
	// 'char' (Agentic Plus only). Boxes follow the glyph advances when available,
	// otherwise they divide the word box evenly.
	Chars []FormTableGroundingRowLineWordChar `json:"chars" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox         respjson.Field
		Span         respjson.Field
		CharGeometry respjson.Field
		Chars        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingRowLineWord) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingRowLineWord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded character: a `[start, end)` span in the source text and its bbox.
type FormTableGroundingRowLineWordChar struct {
	// Character bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableGroundingRowLineWordChar) RawJSON() string { return r.JSON.raw }
func (r *FormTableGroundingRowLineWordChar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Form table node
type FormTableType string

const (
	FormTableTypeTable FormTableType = "table"
)

// A table cell holding its own form nodes (e.g. a checkbox column).
type FormTableCellItems struct {
	// Form nodes inside the cell
	Items []FormTableCellItemsItemUnion `json:"items" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTableCellItems) RawJSON() string { return r.JSON.raw }
func (r *FormTableCellItems) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormTableCellItemsItemUnion contains all possible properties and values from
// [FormField], [FormSection], [FormTable], [FormText].
//
// Use the [FormTableCellItemsItemUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FormTableCellItemsItemUnion struct {
	// This field is from variant [FormField].
	Field FormFieldField `json:"field"`
	ID    string         `json:"id"`
	Bbox  []BBox         `json:"bbox"`
	// This field is a union of [FormFieldGrounding], [FormSectionGrounding],
	// [FormTableGrounding], [FormTextGrounding]
	Grounding FormTableCellItemsItemUnionGrounding `json:"grounding"`
	// This field is from variant [FormField].
	IsEmpty bool   `json:"isEmpty"`
	Label   string `json:"label"`
	// This field is from variant [FormField].
	LabelMarkdownSpan []any `json:"label_markdown_span"`
	MarkdownSpan      []any `json:"markdown_span"`
	// Any of "field", "section", "table", "text".
	Type string `json:"type"`
	// This field is a union of [FormFieldValueUnion], [string]
	Value FormTableCellItemsItemUnionValue `json:"value"`
	// This field is from variant [FormField].
	ValueItems []FormFieldValueItemUnion `json:"valueItems"`
	// This field is from variant [FormSection].
	Items []FormSectionItemUnion `json:"items"`
	// This field is from variant [FormTable].
	Rows [][]*FormTableRowUnion `json:"rows"`
	// This field is from variant [FormTable].
	Columns []string `json:"columns"`
	// This field is from variant [FormTable].
	HTML string `json:"html"`
	JSON struct {
		Field             respjson.Field
		ID                respjson.Field
		Bbox              respjson.Field
		Grounding         respjson.Field
		IsEmpty           respjson.Field
		Label             respjson.Field
		LabelMarkdownSpan respjson.Field
		MarkdownSpan      respjson.Field
		Type              respjson.Field
		Value             respjson.Field
		ValueItems        respjson.Field
		Items             respjson.Field
		Rows              respjson.Field
		Columns           respjson.Field
		HTML              respjson.Field
		raw               string
	} `json:"-"`
}

// anyFormTableCellItemsItem is implemented by each variant of
// [FormTableCellItemsItemUnion] to add type safety for the return type of
// [FormTableCellItemsItemUnion.AsAny]
type anyFormTableCellItemsItem interface {
	implFormTableCellItemsItemUnion()
}

func (FormField) implFormTableCellItemsItemUnion()   {}
func (FormSection) implFormTableCellItemsItemUnion() {}
func (FormTable) implFormTableCellItemsItemUnion()   {}
func (FormText) implFormTableCellItemsItemUnion()    {}

// Use the following switch statement to find the correct variant
//
//	switch variant := FormTableCellItemsItemUnion.AsAny().(type) {
//	case llamacloud.FormField:
//	case llamacloud.FormSection:
//	case llamacloud.FormTable:
//	case llamacloud.FormText:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u FormTableCellItemsItemUnion) AsAny() anyFormTableCellItemsItem {
	switch u.Type {
	case "field":
		return u.AsField()
	case "section":
		return u.AsSection()
	case "table":
		return u.AsTable()
	case "text":
		return u.AsText()
	}
	return nil
}

func (u FormTableCellItemsItemUnion) AsField() (v FormField) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormTableCellItemsItemUnion) AsSection() (v FormSection) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormTableCellItemsItemUnion) AsTable() (v FormTable) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FormTableCellItemsItemUnion) AsText() (v FormText) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FormTableCellItemsItemUnion) RawJSON() string { return u.JSON.raw }

func (r *FormTableCellItemsItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormTableCellItemsItemUnionGrounding is an implicit subunion of
// [FormTableCellItemsItemUnion]. FormTableCellItemsItemUnionGrounding provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormTableCellItemsItemUnion].
type FormTableCellItemsItemUnionGrounding struct {
	// This field is a union of [FormFieldGroundingID], [FormSectionGroundingID],
	// [FormTableGroundingID], [FormTextGroundingID]
	ID FormTableCellItemsItemUnionGroundingID `json:"id"`
	// This field is a union of [FormFieldGroundingLabel], [FormSectionGroundingLabel],
	// [FormTableGroundingLabel], [FormTextGroundingLabel]
	Label FormTableCellItemsItemUnionGroundingLabel `json:"label"`
	// This field is a union of [FormFieldGroundingValue], [FormTextGroundingValue]
	Value FormTableCellItemsItemUnionGroundingValue `json:"value"`
	// This field is from variant [FormTableGrounding].
	Columns []FormTableGroundingColumn `json:"columns"`
	// This field is from variant [FormTableGrounding].
	Rows [][]FormTableGroundingRow `json:"rows"`
	JSON struct {
		ID      respjson.Field
		Label   respjson.Field
		Value   respjson.Field
		Columns respjson.Field
		Rows    respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormTableCellItemsItemUnionGrounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormTableCellItemsItemUnionGroundingID is an implicit subunion of
// [FormTableCellItemsItemUnion]. FormTableCellItemsItemUnionGroundingID provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormTableCellItemsItemUnion].
type FormTableCellItemsItemUnionGroundingID struct {
	// This field is a union of [[]FormFieldGroundingIDLine],
	// [[]FormSectionGroundingIDLine], [[]FormTableGroundingIDLine],
	// [[]FormTextGroundingIDLine]
	Lines FormTableCellItemsItemUnionGroundingIDLines `json:"lines"`
	// This field is from variant [FormFieldGroundingID].
	Bbox BBox `json:"bbox"`
	JSON struct {
		Lines respjson.Field
		Bbox  respjson.Field
		raw   string
	} `json:"-"`
}

func (r *FormTableCellItemsItemUnionGroundingID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormTableCellItemsItemUnionGroundingIDLines is an implicit subunion of
// [FormTableCellItemsItemUnion]. FormTableCellItemsItemUnionGroundingIDLines
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormTableCellItemsItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLines]
type FormTableCellItemsItemUnionGroundingIDLines struct {
	// This field will be present if the value is a [[]FormFieldGroundingIDLine]
	// instead of an object.
	OfLines []FormFieldGroundingIDLine `json:",inline"`
	JSON    struct {
		OfLines respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormTableCellItemsItemUnionGroundingIDLines) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormTableCellItemsItemUnionGroundingLabel is an implicit subunion of
// [FormTableCellItemsItemUnion]. FormTableCellItemsItemUnionGroundingLabel
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormTableCellItemsItemUnion].
type FormTableCellItemsItemUnionGroundingLabel struct {
	// This field is a union of [[]FormFieldGroundingLabelLine],
	// [[]FormSectionGroundingLabelLine], [[]FormTableGroundingLabelLine],
	// [[]FormTextGroundingLabelLine]
	Lines FormTableCellItemsItemUnionGroundingLabelLines `json:"lines"`
	// This field is from variant [FormFieldGroundingLabel].
	Bbox BBox `json:"bbox"`
	JSON struct {
		Lines respjson.Field
		Bbox  respjson.Field
		raw   string
	} `json:"-"`
}

func (r *FormTableCellItemsItemUnionGroundingLabel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormTableCellItemsItemUnionGroundingLabelLines is an implicit subunion of
// [FormTableCellItemsItemUnion]. FormTableCellItemsItemUnionGroundingLabelLines
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormTableCellItemsItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLines]
type FormTableCellItemsItemUnionGroundingLabelLines struct {
	// This field will be present if the value is a [[]FormFieldGroundingLabelLine]
	// instead of an object.
	OfLines []FormFieldGroundingLabelLine `json:",inline"`
	JSON    struct {
		OfLines respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormTableCellItemsItemUnionGroundingLabelLines) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormTableCellItemsItemUnionGroundingValue is an implicit subunion of
// [FormTableCellItemsItemUnion]. FormTableCellItemsItemUnionGroundingValue
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormTableCellItemsItemUnion].
type FormTableCellItemsItemUnionGroundingValue struct {
	// This field is a union of [[]FormFieldGroundingValueLine],
	// [[]FormTextGroundingValueLine]
	Lines FormTableCellItemsItemUnionGroundingValueLines `json:"lines"`
	// This field is from variant [FormFieldGroundingValue].
	Bbox BBox `json:"bbox"`
	JSON struct {
		Lines respjson.Field
		Bbox  respjson.Field
		raw   string
	} `json:"-"`
}

func (r *FormTableCellItemsItemUnionGroundingValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormTableCellItemsItemUnionGroundingValueLines is an implicit subunion of
// [FormTableCellItemsItemUnion]. FormTableCellItemsItemUnionGroundingValueLines
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormTableCellItemsItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLines]
type FormTableCellItemsItemUnionGroundingValueLines struct {
	// This field will be present if the value is a [[]FormFieldGroundingValueLine]
	// instead of an object.
	OfLines []FormFieldGroundingValueLine `json:",inline"`
	JSON    struct {
		OfLines respjson.Field
		raw     string
	} `json:"-"`
}

func (r *FormTableCellItemsItemUnionGroundingValueLines) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FormTableCellItemsItemUnionValue is an implicit subunion of
// [FormTableCellItemsItemUnion]. FormTableCellItemsItemUnionValue provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [FormTableCellItemsItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfBool]
type FormTableCellItemsItemUnionValue struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	JSON   struct {
		OfString respjson.Field
		OfBool   respjson.Field
		raw      string
	} `json:"-"`
}

func (r *FormTableCellItemsItemUnionValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Printed text that is not part of a field, section heading or table: a title, an
// instruction, a note. With it the form JSON holds every printed word of its
// region.
type FormText struct {
	// The printed text, verbatim
	Value string `json:"value" api:"required"`
	// Bounding boxes of the text on the page, if attributed.
	Bbox []BBox `json:"bbox" api:"nullable"`
	// Optional grounding for a field's printed text; boolean states have no text
	// spans.
	Grounding FormTextGrounding `json:"grounding" api:"nullable"`
	// Form text node
	//
	// Any of "text".
	Type FormTextType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Value       respjson.Field
		Bbox        respjson.Field
		Grounding   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormText) RawJSON() string { return r.JSON.raw }
func (r *FormText) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Optional grounding for a field's printed text; boolean states have no text
// spans.
type FormTextGrounding struct {
	// Supported text with half-open UTF-8 byte spans into the complete property
	// string.
	ID FormTextGroundingID `json:"id" api:"nullable"`
	// Supported text with half-open UTF-8 byte spans into the complete property
	// string.
	Label FormTextGroundingLabel `json:"label" api:"nullable"`
	// Supported text with half-open UTF-8 byte spans into the complete property
	// string.
	Value FormTextGroundingValue `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Label       respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGrounding) RawJSON() string { return r.JSON.raw }
func (r *FormTextGrounding) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Supported text with half-open UTF-8 byte spans into the complete property
// string.
type FormTextGroundingID struct {
	// Supported lines. Word requests include supported words; gaps are valid. Boxes
	// use final page coordinates and optional local rotation r.
	Lines []FormTextGroundingIDLine `json:"lines" api:"required"`
	// Bounding box with coordinates and optional metadata.
	Bbox BBox `json:"bbox" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		Bbox        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGroundingID) RawJSON() string { return r.JSON.raw }
func (r *FormTextGroundingID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded line of text with an optional per-word breakdown.
type FormTextGroundingIDLine struct {
	// Line bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Per-word grounding within the line, when available
	Words []FormTextGroundingIDLineWord `json:"words" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		Words       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGroundingIDLine) RawJSON() string { return r.JSON.raw }
func (r *FormTextGroundingIDLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded word: a `[start, end)` span in the source text and its bbox.
type FormTextGroundingIDLineWord struct {
	// Word bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Set to 'glyph_advances' when supplied glyph advances positioned every character
	// box. An absent marker leaves the positioning method unknown. Older outputs can
	// omit it, and joined words can combine glyph-positioned and interpolated boxes.
	//
	// Any of "glyph_advances".
	CharGeometry string `json:"char_geometry" api:"nullable"`
	// Per-character grounding within the word, present when `granular_bboxes` includes
	// 'char' (Agentic Plus only). Boxes follow the glyph advances when available,
	// otherwise they divide the word box evenly.
	Chars []FormTextGroundingIDLineWordChar `json:"chars" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox         respjson.Field
		Span         respjson.Field
		CharGeometry respjson.Field
		Chars        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGroundingIDLineWord) RawJSON() string { return r.JSON.raw }
func (r *FormTextGroundingIDLineWord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded character: a `[start, end)` span in the source text and its bbox.
type FormTextGroundingIDLineWordChar struct {
	// Character bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGroundingIDLineWordChar) RawJSON() string { return r.JSON.raw }
func (r *FormTextGroundingIDLineWordChar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Supported text with half-open UTF-8 byte spans into the complete property
// string.
type FormTextGroundingLabel struct {
	// Supported lines. Word requests include supported words; gaps are valid. Boxes
	// use final page coordinates and optional local rotation r.
	Lines []FormTextGroundingLabelLine `json:"lines" api:"required"`
	// Bounding box with coordinates and optional metadata.
	Bbox BBox `json:"bbox" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		Bbox        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGroundingLabel) RawJSON() string { return r.JSON.raw }
func (r *FormTextGroundingLabel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded line of text with an optional per-word breakdown.
type FormTextGroundingLabelLine struct {
	// Line bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Per-word grounding within the line, when available
	Words []FormTextGroundingLabelLineWord `json:"words" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		Words       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGroundingLabelLine) RawJSON() string { return r.JSON.raw }
func (r *FormTextGroundingLabelLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded word: a `[start, end)` span in the source text and its bbox.
type FormTextGroundingLabelLineWord struct {
	// Word bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Set to 'glyph_advances' when supplied glyph advances positioned every character
	// box. An absent marker leaves the positioning method unknown. Older outputs can
	// omit it, and joined words can combine glyph-positioned and interpolated boxes.
	//
	// Any of "glyph_advances".
	CharGeometry string `json:"char_geometry" api:"nullable"`
	// Per-character grounding within the word, present when `granular_bboxes` includes
	// 'char' (Agentic Plus only). Boxes follow the glyph advances when available,
	// otherwise they divide the word box evenly.
	Chars []FormTextGroundingLabelLineWordChar `json:"chars" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox         respjson.Field
		Span         respjson.Field
		CharGeometry respjson.Field
		Chars        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGroundingLabelLineWord) RawJSON() string { return r.JSON.raw }
func (r *FormTextGroundingLabelLineWord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded character: a `[start, end)` span in the source text and its bbox.
type FormTextGroundingLabelLineWordChar struct {
	// Character bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGroundingLabelLineWordChar) RawJSON() string { return r.JSON.raw }
func (r *FormTextGroundingLabelLineWordChar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Supported text with half-open UTF-8 byte spans into the complete property
// string.
type FormTextGroundingValue struct {
	// Supported lines. Word requests include supported words; gaps are valid. Boxes
	// use final page coordinates and optional local rotation r.
	Lines []FormTextGroundingValueLine `json:"lines" api:"required"`
	// Bounding box with coordinates and optional metadata.
	Bbox BBox `json:"bbox" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		Bbox        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGroundingValue) RawJSON() string { return r.JSON.raw }
func (r *FormTextGroundingValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded line of text with an optional per-word breakdown.
type FormTextGroundingValueLine struct {
	// Line bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Per-word grounding within the line, when available
	Words []FormTextGroundingValueLineWord `json:"words" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		Words       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGroundingValueLine) RawJSON() string { return r.JSON.raw }
func (r *FormTextGroundingValueLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded word: a `[start, end)` span in the source text and its bbox.
type FormTextGroundingValueLineWord struct {
	// Word bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// Set to 'glyph_advances' when supplied glyph advances positioned every character
	// box. An absent marker leaves the positioning method unknown. Older outputs can
	// omit it, and joined words can combine glyph-positioned and interpolated boxes.
	//
	// Any of "glyph_advances".
	CharGeometry string `json:"char_geometry" api:"nullable"`
	// Per-character grounding within the word, present when `granular_bboxes` includes
	// 'char' (Agentic Plus only). Boxes follow the glyph advances when available,
	// otherwise they divide the word box evenly.
	Chars []FormTextGroundingValueLineWordChar `json:"chars" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox         respjson.Field
		Span         respjson.Field
		CharGeometry respjson.Field
		Chars        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGroundingValueLineWord) RawJSON() string { return r.JSON.raw }
func (r *FormTextGroundingValueLineWord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One grounded character: a `[start, end)` span in the source text and its bbox.
type FormTextGroundingValueLineWordChar struct {
	// Character bounding box
	Bbox BBox `json:"bbox" api:"required"`
	// `[start, end)` UTF-8 byte span in the complete source property string
	Span []any `json:"span" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bbox        respjson.Field
		Span        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FormTextGroundingValueLineWordChar) RawJSON() string { return r.JSON.raw }
func (r *FormTextGroundingValueLineWordChar) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Form text node
type FormTextType string

const (
	FormTextTypeText FormTextType = "text"
)

type HeaderItem struct {
	// List of items within the header
	Items []HeaderItemItemUnion `json:"items" api:"required"`
	// Markdown representation preserving formatting
	Md string `json:"md" api:"required"`
	// List of bounding boxes
	Bbox []BBox `json:"bbox" api:"nullable"`
	// Page header container
	//
	// Any of "header".
	Type HeaderItemType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Md          respjson.Field
		Bbox        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HeaderItem) RawJSON() string { return r.JSON.raw }
func (r *HeaderItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// HeaderItemItemUnion contains all possible properties and values from [CodeItem],
// [HeadingItem], [ImageItem], [LinkItem], [ListItem], [TableItem], [TextItem].
//
// Use the [HeaderItemItemUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type HeaderItemItemUnion struct {
	Md          string `json:"md"`
	Value       string `json:"value"`
	Bbox        []BBox `json:"bbox"`
	Description string `json:"description"`
	// This field is from variant [CodeItem].
	Language string `json:"language"`
	// Any of "code", "heading", "image", "link", "list", "table", "text".
	Type string `json:"type"`
	// This field is from variant [HeadingItem].
	Level int64 `json:"level"`
	// This field is from variant [ImageItem].
	Caption string `json:"caption"`
	URL     string `json:"url"`
	// This field is from variant [LinkItem].
	Text string `json:"text"`
	// This field is from variant [ListItem].
	Items []ListItemItemUnion `json:"items"`
	// This field is from variant [ListItem].
	Ordered bool `json:"ordered"`
	// This field is from variant [TableItem].
	Csv string `json:"csv"`
	// This field is from variant [TableItem].
	HTML string `json:"html"`
	// This field is from variant [TableItem].
	Rows [][]*TableItemRowUnion `json:"rows"`
	// This field is from variant [TableItem].
	CellStyles []TableItemCellStyle `json:"cell_styles"`
	// This field is from variant [TableItem].
	MergedFromPages []int64 `json:"merged_from_pages"`
	// This field is from variant [TableItem].
	MergedIntoPage int64 `json:"merged_into_page"`
	// This field is from variant [TableItem].
	ParseConcerns []TableItemParseConcern `json:"parse_concerns"`
	JSON          struct {
		Md              respjson.Field
		Value           respjson.Field
		Bbox            respjson.Field
		Description     respjson.Field
		Language        respjson.Field
		Type            respjson.Field
		Level           respjson.Field
		Caption         respjson.Field
		URL             respjson.Field
		Text            respjson.Field
		Items           respjson.Field
		Ordered         respjson.Field
		Csv             respjson.Field
		HTML            respjson.Field
		Rows            respjson.Field
		CellStyles      respjson.Field
		MergedFromPages respjson.Field
		MergedIntoPage  respjson.Field
		ParseConcerns   respjson.Field
		raw             string
	} `json:"-"`
}

// anyHeaderItemItem is implemented by each variant of [HeaderItemItemUnion] to add
// type safety for the return type of [HeaderItemItemUnion.AsAny]
type anyHeaderItemItem interface {
	implHeaderItemItemUnion()
}

func (CodeItem) implHeaderItemItemUnion()    {}
func (HeadingItem) implHeaderItemItemUnion() {}
func (ImageItem) implHeaderItemItemUnion()   {}
func (LinkItem) implHeaderItemItemUnion()    {}
func (ListItem) implHeaderItemItemUnion()    {}
func (TableItem) implHeaderItemItemUnion()   {}
func (TextItem) implHeaderItemItemUnion()    {}

// Use the following switch statement to find the correct variant
//
//	switch variant := HeaderItemItemUnion.AsAny().(type) {
//	case llamacloud.CodeItem:
//	case llamacloud.HeadingItem:
//	case llamacloud.ImageItem:
//	case llamacloud.LinkItem:
//	case llamacloud.ListItem:
//	case llamacloud.TableItem:
//	case llamacloud.TextItem:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u HeaderItemItemUnion) AsAny() anyHeaderItemItem {
	switch u.Type {
	case "code":
		return u.AsCode()
	case "heading":
		return u.AsHeading()
	case "image":
		return u.AsImage()
	case "link":
		return u.AsLink()
	case "list":
		return u.AsList()
	case "table":
		return u.AsTable()
	case "text":
		return u.AsText()
	}
	return nil
}

func (u HeaderItemItemUnion) AsCode() (v CodeItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HeaderItemItemUnion) AsHeading() (v HeadingItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HeaderItemItemUnion) AsImage() (v ImageItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HeaderItemItemUnion) AsLink() (v LinkItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HeaderItemItemUnion) AsList() (v ListItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HeaderItemItemUnion) AsTable() (v TableItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HeaderItemItemUnion) AsText() (v TextItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u HeaderItemItemUnion) RawJSON() string { return u.JSON.raw }

func (r *HeaderItemItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Page header container
type HeaderItemType string

const (
	HeaderItemTypeHeader HeaderItemType = "header"
)

type HeadingItem struct {
	// Heading level (1-6)
	Level int64 `json:"level" api:"required"`
	// Markdown representation preserving formatting
	Md string `json:"md" api:"required"`
	// Heading text content
	Value string `json:"value" api:"required"`
	// List of bounding boxes
	Bbox []BBox `json:"bbox" api:"nullable"`
	// Heading item type
	//
	// Any of "heading".
	Type HeadingItemType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Level       respjson.Field
		Md          respjson.Field
		Value       respjson.Field
		Bbox        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HeadingItem) RawJSON() string { return r.JSON.raw }
func (r *HeadingItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Heading item type
type HeadingItemType string

const (
	HeadingItemTypeHeading HeadingItemType = "heading"
)

type ImageItem struct {
	// Image caption
	Caption string `json:"caption" api:"required"`
	// Markdown representation preserving formatting
	Md string `json:"md" api:"required"`
	// URL to the image
	URL string `json:"url" api:"required"`
	// List of bounding boxes
	Bbox []BBox `json:"bbox" api:"nullable"`
	// Agentic Max: a short generated description of the chart or diagram this image
	// holds. Model-written, not printed on the page; absent when not generated
	Description string `json:"description" api:"nullable"`
	// Image item type
	//
	// Any of "image".
	Type ImageItemType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caption     respjson.Field
		Md          respjson.Field
		URL         respjson.Field
		Bbox        respjson.Field
		Description respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ImageItem) RawJSON() string { return r.JSON.raw }
func (r *ImageItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Image item type
type ImageItemType string

const (
	ImageItemTypeImage ImageItemType = "image"
)

type LinkItem struct {
	// Markdown representation preserving formatting
	Md string `json:"md" api:"required"`
	// Display text of the link
	Text string `json:"text" api:"required"`
	// URL of the link
	URL string `json:"url" api:"required"`
	// List of bounding boxes
	Bbox []BBox `json:"bbox" api:"nullable"`
	// Link item type
	//
	// Any of "link".
	Type LinkItemType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Md          respjson.Field
		Text        respjson.Field
		URL         respjson.Field
		Bbox        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkItem) RawJSON() string { return r.JSON.raw }
func (r *LinkItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Link item type
type LinkItemType string

const (
	LinkItemTypeLink LinkItemType = "link"
)

type ListItem struct {
	// List of nested text or list items
	Items []ListItemItemUnion `json:"items" api:"required"`
	// Markdown representation preserving formatting
	Md string `json:"md" api:"required"`
	// Whether the list is ordered or unordered
	Ordered bool `json:"ordered" api:"required"`
	// List of bounding boxes
	Bbox []BBox `json:"bbox" api:"nullable"`
	// List item type
	//
	// Any of "list".
	Type ListItemType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Md          respjson.Field
		Ordered     respjson.Field
		Bbox        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ListItem) RawJSON() string { return r.JSON.raw }
func (r *ListItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ListItemItemUnion contains all possible properties and values from [TextItem],
// [ListItem].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ListItemItemUnion struct {
	Md string `json:"md"`
	// This field is from variant [TextItem].
	Value string `json:"value"`
	Bbox  []BBox `json:"bbox"`
	Type  string `json:"type"`
	// This field is from variant [ListItem].
	Items []ListItemItemUnion `json:"items"`
	// This field is from variant [ListItem].
	Ordered bool `json:"ordered"`
	JSON    struct {
		Md      respjson.Field
		Value   respjson.Field
		Bbox    respjson.Field
		Type    respjson.Field
		Items   respjson.Field
		Ordered respjson.Field
		raw     string
	} `json:"-"`
}

func (u ListItemItemUnion) AsTextItem() (v TextItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ListItemItemUnion) AsListItem() (v ListItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ListItemItemUnion) RawJSON() string { return u.JSON.raw }

func (r *ListItemItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// List item type
type ListItemType string

const (
	ListItemTypeList ListItemType = "list"
)

// Enum for representing the languages supported by the parser.
type ParsingLanguages string

const (
	ParsingLanguagesAbq        ParsingLanguages = "abq"
	ParsingLanguagesAdy        ParsingLanguages = "ady"
	ParsingLanguagesAf         ParsingLanguages = "af"
	ParsingLanguagesAng        ParsingLanguages = "ang"
	ParsingLanguagesAr         ParsingLanguages = "ar"
	ParsingLanguagesAs         ParsingLanguages = "as"
	ParsingLanguagesAva        ParsingLanguages = "ava"
	ParsingLanguagesAz         ParsingLanguages = "az"
	ParsingLanguagesBe         ParsingLanguages = "be"
	ParsingLanguagesBg         ParsingLanguages = "bg"
	ParsingLanguagesBgc        ParsingLanguages = "bgc"
	ParsingLanguagesBh         ParsingLanguages = "bh"
	ParsingLanguagesBho        ParsingLanguages = "bho"
	ParsingLanguagesBn         ParsingLanguages = "bn"
	ParsingLanguagesBs         ParsingLanguages = "bs"
	ParsingLanguagesChSim      ParsingLanguages = "ch_sim"
	ParsingLanguagesChTra      ParsingLanguages = "ch_tra"
	ParsingLanguagesChe        ParsingLanguages = "che"
	ParsingLanguagesCs         ParsingLanguages = "cs"
	ParsingLanguagesCy         ParsingLanguages = "cy"
	ParsingLanguagesDa         ParsingLanguages = "da"
	ParsingLanguagesDar        ParsingLanguages = "dar"
	ParsingLanguagesDe         ParsingLanguages = "de"
	ParsingLanguagesEn         ParsingLanguages = "en"
	ParsingLanguagesEs         ParsingLanguages = "es"
	ParsingLanguagesEt         ParsingLanguages = "et"
	ParsingLanguagesFa         ParsingLanguages = "fa"
	ParsingLanguagesFr         ParsingLanguages = "fr"
	ParsingLanguagesGa         ParsingLanguages = "ga"
	ParsingLanguagesGom        ParsingLanguages = "gom"
	ParsingLanguagesHi         ParsingLanguages = "hi"
	ParsingLanguagesHr         ParsingLanguages = "hr"
	ParsingLanguagesHu         ParsingLanguages = "hu"
	ParsingLanguagesID         ParsingLanguages = "id"
	ParsingLanguagesInh        ParsingLanguages = "inh"
	ParsingLanguagesIs         ParsingLanguages = "is"
	ParsingLanguagesIt         ParsingLanguages = "it"
	ParsingLanguagesJa         ParsingLanguages = "ja"
	ParsingLanguagesKbd        ParsingLanguages = "kbd"
	ParsingLanguagesKn         ParsingLanguages = "kn"
	ParsingLanguagesKo         ParsingLanguages = "ko"
	ParsingLanguagesKu         ParsingLanguages = "ku"
	ParsingLanguagesLa         ParsingLanguages = "la"
	ParsingLanguagesLbe        ParsingLanguages = "lbe"
	ParsingLanguagesLez        ParsingLanguages = "lez"
	ParsingLanguagesLt         ParsingLanguages = "lt"
	ParsingLanguagesLv         ParsingLanguages = "lv"
	ParsingLanguagesMah        ParsingLanguages = "mah"
	ParsingLanguagesMai        ParsingLanguages = "mai"
	ParsingLanguagesMi         ParsingLanguages = "mi"
	ParsingLanguagesMn         ParsingLanguages = "mn"
	ParsingLanguagesMni        ParsingLanguages = "mni"
	ParsingLanguagesMr         ParsingLanguages = "mr"
	ParsingLanguagesMs         ParsingLanguages = "ms"
	ParsingLanguagesMt         ParsingLanguages = "mt"
	ParsingLanguagesNe         ParsingLanguages = "ne"
	ParsingLanguagesNew        ParsingLanguages = "new"
	ParsingLanguagesNl         ParsingLanguages = "nl"
	ParsingLanguagesNo         ParsingLanguages = "no"
	ParsingLanguagesOc         ParsingLanguages = "oc"
	ParsingLanguagesPi         ParsingLanguages = "pi"
	ParsingLanguagesPl         ParsingLanguages = "pl"
	ParsingLanguagesPt         ParsingLanguages = "pt"
	ParsingLanguagesRo         ParsingLanguages = "ro"
	ParsingLanguagesRsCyrillic ParsingLanguages = "rs_cyrillic"
	ParsingLanguagesRsLatin    ParsingLanguages = "rs_latin"
	ParsingLanguagesRu         ParsingLanguages = "ru"
	ParsingLanguagesSa         ParsingLanguages = "sa"
	ParsingLanguagesSck        ParsingLanguages = "sck"
	ParsingLanguagesSk         ParsingLanguages = "sk"
	ParsingLanguagesSl         ParsingLanguages = "sl"
	ParsingLanguagesSq         ParsingLanguages = "sq"
	ParsingLanguagesSv         ParsingLanguages = "sv"
	ParsingLanguagesSw         ParsingLanguages = "sw"
	ParsingLanguagesTa         ParsingLanguages = "ta"
	ParsingLanguagesTab        ParsingLanguages = "tab"
	ParsingLanguagesTe         ParsingLanguages = "te"
	ParsingLanguagesTh         ParsingLanguages = "th"
	ParsingLanguagesTjk        ParsingLanguages = "tjk"
	ParsingLanguagesTl         ParsingLanguages = "tl"
	ParsingLanguagesTr         ParsingLanguages = "tr"
	ParsingLanguagesUg         ParsingLanguages = "ug"
	ParsingLanguagesUk         ParsingLanguages = "uk"
	ParsingLanguagesUr         ParsingLanguages = "ur"
	ParsingLanguagesUz         ParsingLanguages = "uz"
	ParsingLanguagesVi         ParsingLanguages = "vi"
)

// Enum for representing the mode of parsing to be used.
type ParsingMode string

const (
	ParsingModeParseDocumentWithAgent   ParsingMode = "parse_document_with_agent"
	ParsingModeParseDocumentWithLlm     ParsingMode = "parse_document_with_llm"
	ParsingModeParseDocumentWithLvm     ParsingMode = "parse_document_with_lvm"
	ParsingModeParsePageWithAgent       ParsingMode = "parse_page_with_agent"
	ParsingModeParsePageWithLayoutAgent ParsingMode = "parse_page_with_layout_agent"
	ParsingModeParsePageWithLlm         ParsingMode = "parse_page_with_llm"
	ParsingModeParsePageWithLvm         ParsingMode = "parse_page_with_lvm"
	ParsingModeParsePageWithoutLlm      ParsingMode = "parse_page_without_llm"
)

type TableItem struct {
	// CSV representation of the table
	Csv string `json:"csv" api:"required"`
	// HTML representation of the table
	HTML string `json:"html" api:"required"`
	// Markdown representation preserving formatting
	Md string `json:"md" api:"required"`
	// Table data as array of arrays (string, number, or null)
	Rows [][]*TableItemRowUnion `json:"rows" api:"required"`
	// List of bounding boxes
	Bbox []BBox `json:"bbox" api:"nullable"`
	// Spreadsheet tables with input_options.spreadsheet.extract_cell_styles: each
	// styled cell by address, with its text and background colors
	CellStyles []TableItemCellStyle `json:"cell_styles" api:"nullable"`
	// Agentic Max: a short generated description of the table or of the chart it was
	// transcribed from. Model-written, not printed on the page; absent when not
	// generated
	Description string `json:"description" api:"nullable"`
	// List of page numbers with tables that were merged into this table (e.g., [1, 2,
	// 3, 4])
	MergedFromPages []int64 `json:"merged_from_pages" api:"nullable"`
	// Populated when merged into another table. Page number where the full merged
	// table begins (used on empty tables).
	MergedIntoPage int64 `json:"merged_into_page" api:"nullable"`
	// Quality concerns detected during table extraction, indicating the table may have
	// issues
	ParseConcerns []TableItemParseConcern `json:"parse_concerns" api:"nullable"`
	// Table item type
	//
	// Any of "table".
	Type TableItemType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Csv             respjson.Field
		HTML            respjson.Field
		Md              respjson.Field
		Rows            respjson.Field
		Bbox            respjson.Field
		CellStyles      respjson.Field
		Description     respjson.Field
		MergedFromPages respjson.Field
		MergedIntoPage  respjson.Field
		ParseConcerns   respjson.Field
		Type            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TableItem) RawJSON() string { return r.JSON.raw }
func (r *TableItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TableItemRowUnion contains all possible properties and values from [string],
// [float64].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat]
type TableItemRowUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	JSON    struct {
		OfString respjson.Field
		OfFloat  respjson.Field
		raw      string
	} `json:"-"`
}

func (u TableItemRowUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TableItemRowUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TableItemRowUnion) RawJSON() string { return u.JSON.raw }

func (r *TableItemRowUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A styled spreadsheet cell: the facts that differ from Excel's default look.
type TableItemCellStyle struct {
	// Cell address in the sheet, e.g. 'B3'
	Cell string `json:"cell" api:"required"`
	// Cell fill color as lowercase #rrggbb, when the cell is filled
	BackgroundColor string `json:"background_color" api:"nullable"`
	// Bold text
	Bold bool `json:"bold" api:"nullable"`
	// Text color as lowercase #rrggbb, when not the default black
	Color string `json:"color" api:"nullable"`
	// Italic text
	Italic bool `json:"italic" api:"nullable"`
	// A rich-text cell's runs, in order, when parts of its text differ in look
	Runs []TableItemCellStyleRun `json:"runs" api:"nullable"`
	// Struck-through text
	Strikethrough bool `json:"strikethrough" api:"nullable"`
	// Underlined text
	Underline bool `json:"underline" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cell            respjson.Field
		BackgroundColor respjson.Field
		Bold            respjson.Field
		Color           respjson.Field
		Italic          respjson.Field
		Runs            respjson.Field
		Strikethrough   respjson.Field
		Underline       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TableItemCellStyle) RawJSON() string { return r.JSON.raw }
func (r *TableItemCellStyle) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One run of a rich-text spreadsheet cell: its text and the font it shows.
type TableItemCellStyleRun struct {
	// The run's text
	Text string `json:"text" api:"required"`
	// Bold text
	Bold bool `json:"bold" api:"nullable"`
	// Text color as lowercase #rrggbb, when not the default black
	Color string `json:"color" api:"nullable"`
	// Italic text
	Italic bool `json:"italic" api:"nullable"`
	// Struck-through text
	Strikethrough bool `json:"strikethrough" api:"nullable"`
	// Underlined text
	Underline bool `json:"underline" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text          respjson.Field
		Bold          respjson.Field
		Color         respjson.Field
		Italic        respjson.Field
		Strikethrough respjson.Field
		Underline     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TableItemCellStyleRun) RawJSON() string { return r.JSON.raw }
func (r *TableItemCellStyleRun) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TableItemParseConcern struct {
	// Human-readable details about the concern
	Details string `json:"details" api:"required"`
	// Type of parse concern (e.g. header_value_type_mismatch,
	// inconsistent_row_cell_count)
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Details     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TableItemParseConcern) RawJSON() string { return r.JSON.raw }
func (r *TableItemParseConcern) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Table item type
type TableItemType string

const (
	TableItemTypeTable TableItemType = "table"
)

type TextItem struct {
	// Markdown representation preserving formatting
	Md string `json:"md" api:"required"`
	// Text content
	Value string `json:"value" api:"required"`
	// List of bounding boxes
	Bbox []BBox `json:"bbox" api:"nullable"`
	// Text item type
	//
	// Any of "text".
	Type TextItemType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Md          respjson.Field
		Value       respjson.Field
		Bbox        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TextItem) RawJSON() string { return r.JSON.raw }
func (r *TextItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Text item type
type TextItemType string

const (
	TextItemTypeText TextItemType = "text"
)

// A parse job.
type ParsingNewResponse struct {
	// Unique parse job identifier
	ID string `json:"id" api:"required"`
	// Project this job belongs to
	ProjectID string `json:"project_id" api:"required"`
	// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
	//
	// Any of "CANCELLED", "COMPLETED", "FAILED", "PENDING", "RUNNING".
	Status ParsingNewResponseStatus `json:"status" api:"required"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Machine-readable failure reason when status is FAILED; null if it has no code
	ErrorCode ParsingNewResponseErrorCode `json:"error_code" api:"nullable"`
	// Error details when status is FAILED
	ErrorMessage string `json:"error_message" api:"nullable"`
	// Optional display name for this parse job
	Name string `json:"name" api:"nullable"`
	// Parsing tier used for this job
	Tier string `json:"tier" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Usage recorded against a job.
	Usage ParsingNewResponseUsage `json:"usage" api:"nullable"`
	// Key/value tags associated with this job.
	UserMetadata map[string]string `json:"user_metadata" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		ProjectID    respjson.Field
		Status       respjson.Field
		CreatedAt    respjson.Field
		ErrorCode    respjson.Field
		ErrorMessage respjson.Field
		Name         respjson.Field
		Tier         respjson.Field
		UpdatedAt    respjson.Field
		Usage        respjson.Field
		UserMetadata respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingNewResponse) RawJSON() string { return r.JSON.raw }
func (r *ParsingNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
type ParsingNewResponseStatus string

const (
	ParsingNewResponseStatusCancelled ParsingNewResponseStatus = "CANCELLED"
	ParsingNewResponseStatusCompleted ParsingNewResponseStatus = "COMPLETED"
	ParsingNewResponseStatusFailed    ParsingNewResponseStatus = "FAILED"
	ParsingNewResponseStatusPending   ParsingNewResponseStatus = "PENDING"
	ParsingNewResponseStatusRunning   ParsingNewResponseStatus = "RUNNING"
)

// Machine-readable failure reason when status is FAILED; null if it has no code
type ParsingNewResponseErrorCode string

const (
	ParsingNewResponseErrorCodeAutoModeAndCostOptimizerConflict ParsingNewResponseErrorCode = "AUTO_MODE_AND_COST_OPTIMIZER_CONFLICT"
	ParsingNewResponseErrorCodeContentPolicyRefusal             ParsingNewResponseErrorCode = "CONTENT_POLICY_REFUSAL"
	ParsingNewResponseErrorCodeDocumentConversionError          ParsingNewResponseErrorCode = "DOCUMENT_CONVERSION_ERROR"
	ParsingNewResponseErrorCodeDocumentConversionTimeout        ParsingNewResponseErrorCode = "DOCUMENT_CONVERSION_TIMEOUT"
	ParsingNewResponseErrorCodeDocumentTooLarge                 ParsingNewResponseErrorCode = "DOCUMENT_TOO_LARGE"
	ParsingNewResponseErrorCodeFileIsCorrupt                    ParsingNewResponseErrorCode = "FILE_IS_CORRUPT"
	ParsingNewResponseErrorCodeFileIsEmpty                      ParsingNewResponseErrorCode = "FILE_IS_EMPTY"
	ParsingNewResponseErrorCodeInputFileNotFound                ParsingNewResponseErrorCode = "INPUT_FILE_NOT_FOUND"
	ParsingNewResponseErrorCodeInternalError                    ParsingNewResponseErrorCode = "INTERNAL_ERROR"
	ParsingNewResponseErrorCodeInvalidPageRange                 ParsingNewResponseErrorCode = "INVALID_PAGE_RANGE"
	ParsingNewResponseErrorCodeInvalidTierVersionCombination    ParsingNewResponseErrorCode = "INVALID_TIER_VERSION_COMBINATION"
	ParsingNewResponseErrorCodeJobExpire                        ParsingNewResponseErrorCode = "JOB_EXPIRE"
	ParsingNewResponseErrorCodeNoDataFoundInFile                ParsingNewResponseErrorCode = "NO_DATA_FOUND_IN_FILE"
	ParsingNewResponseErrorCodeOfficeFileIsBroken               ParsingNewResponseErrorCode = "OFFICE_FILE_IS_BROKEN"
	ParsingNewResponseErrorCodePageFailureToleranceExceeded     ParsingNewResponseErrorCode = "PAGE_FAILURE_TOLERANCE_EXCEEDED"
	ParsingNewResponseErrorCodePdfIsBroken                      ParsingNewResponseErrorCode = "PDF_IS_BROKEN"
	ParsingNewResponseErrorCodePdfIsProtected                   ParsingNewResponseErrorCode = "PDF_IS_PROTECTED"
	ParsingNewResponseErrorCodeProcessingSizeLimitExceeded      ParsingNewResponseErrorCode = "PROCESSING_SIZE_LIMIT_EXCEEDED"
	ParsingNewResponseErrorCodeSpreadsheetProcessingError       ParsingNewResponseErrorCode = "SPREADSHEET_PROCESSING_ERROR"
	ParsingNewResponseErrorCodeTimeout                          ParsingNewResponseErrorCode = "TIMEOUT"
	ParsingNewResponseErrorCodeUnsupportedFileType              ParsingNewResponseErrorCode = "UNSUPPORTED_FILE_TYPE"
	ParsingNewResponseErrorCodeUnsupportedImageFormat           ParsingNewResponseErrorCode = "UNSUPPORTED_IMAGE_FORMAT"
	ParsingNewResponseErrorCodeURLAccessForbidden               ParsingNewResponseErrorCode = "URL_ACCESS_FORBIDDEN"
	ParsingNewResponseErrorCodeURLBadRequest                    ParsingNewResponseErrorCode = "URL_BAD_REQUEST"
	ParsingNewResponseErrorCodeURLClientError                   ParsingNewResponseErrorCode = "URL_CLIENT_ERROR"
	ParsingNewResponseErrorCodeURLConnectionError               ParsingNewResponseErrorCode = "URL_CONNECTION_ERROR"
	ParsingNewResponseErrorCodeURLDNSError                      ParsingNewResponseErrorCode = "URL_DNS_ERROR"
	ParsingNewResponseErrorCodeURLFetchTimeout                  ParsingNewResponseErrorCode = "URL_FETCH_TIMEOUT"
	ParsingNewResponseErrorCodeURLGone                          ParsingNewResponseErrorCode = "URL_GONE"
	ParsingNewResponseErrorCodeURLNotFound                      ParsingNewResponseErrorCode = "URL_NOT_FOUND"
	ParsingNewResponseErrorCodeURLRateLimited                   ParsingNewResponseErrorCode = "URL_RATE_LIMITED"
	ParsingNewResponseErrorCodeURLRequiresAuth                  ParsingNewResponseErrorCode = "URL_REQUIRES_AUTH"
	ParsingNewResponseErrorCodeURLServerError                   ParsingNewResponseErrorCode = "URL_SERVER_ERROR"
	ParsingNewResponseErrorCodeURLTlsError                      ParsingNewResponseErrorCode = "URL_TLS_ERROR"
	ParsingNewResponseErrorCodeWorkerCrash                      ParsingNewResponseErrorCode = "WORKER_CRASH"
)

// Usage recorded against a job.
type ParsingNewResponseUsage struct {
	// Total credits billed against this job. Null until billing has recorded it.
	Credits float64 `json:"credits" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Credits     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingNewResponseUsage) RawJSON() string { return r.JSON.raw }
func (r *ParsingNewResponseUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A parse job.
type ParsingListResponse struct {
	// Unique parse job identifier
	ID string `json:"id" api:"required"`
	// Project this job belongs to
	ProjectID string `json:"project_id" api:"required"`
	// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
	//
	// Any of "CANCELLED", "COMPLETED", "FAILED", "PENDING", "RUNNING".
	Status ParsingListResponseStatus `json:"status" api:"required"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Machine-readable failure reason when status is FAILED; null if it has no code
	ErrorCode ParsingListResponseErrorCode `json:"error_code" api:"nullable"`
	// Error details when status is FAILED
	ErrorMessage string `json:"error_message" api:"nullable"`
	// Optional display name for this parse job
	Name string `json:"name" api:"nullable"`
	// Parsing tier used for this job
	Tier string `json:"tier" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Usage recorded against a job.
	Usage ParsingListResponseUsage `json:"usage" api:"nullable"`
	// Key/value tags associated with this job.
	UserMetadata map[string]string `json:"user_metadata" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		ProjectID    respjson.Field
		Status       respjson.Field
		CreatedAt    respjson.Field
		ErrorCode    respjson.Field
		ErrorMessage respjson.Field
		Name         respjson.Field
		Tier         respjson.Field
		UpdatedAt    respjson.Field
		Usage        respjson.Field
		UserMetadata respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingListResponse) RawJSON() string { return r.JSON.raw }
func (r *ParsingListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
type ParsingListResponseStatus string

const (
	ParsingListResponseStatusCancelled ParsingListResponseStatus = "CANCELLED"
	ParsingListResponseStatusCompleted ParsingListResponseStatus = "COMPLETED"
	ParsingListResponseStatusFailed    ParsingListResponseStatus = "FAILED"
	ParsingListResponseStatusPending   ParsingListResponseStatus = "PENDING"
	ParsingListResponseStatusRunning   ParsingListResponseStatus = "RUNNING"
)

// Machine-readable failure reason when status is FAILED; null if it has no code
type ParsingListResponseErrorCode string

const (
	ParsingListResponseErrorCodeAutoModeAndCostOptimizerConflict ParsingListResponseErrorCode = "AUTO_MODE_AND_COST_OPTIMIZER_CONFLICT"
	ParsingListResponseErrorCodeContentPolicyRefusal             ParsingListResponseErrorCode = "CONTENT_POLICY_REFUSAL"
	ParsingListResponseErrorCodeDocumentConversionError          ParsingListResponseErrorCode = "DOCUMENT_CONVERSION_ERROR"
	ParsingListResponseErrorCodeDocumentConversionTimeout        ParsingListResponseErrorCode = "DOCUMENT_CONVERSION_TIMEOUT"
	ParsingListResponseErrorCodeDocumentTooLarge                 ParsingListResponseErrorCode = "DOCUMENT_TOO_LARGE"
	ParsingListResponseErrorCodeFileIsCorrupt                    ParsingListResponseErrorCode = "FILE_IS_CORRUPT"
	ParsingListResponseErrorCodeFileIsEmpty                      ParsingListResponseErrorCode = "FILE_IS_EMPTY"
	ParsingListResponseErrorCodeInputFileNotFound                ParsingListResponseErrorCode = "INPUT_FILE_NOT_FOUND"
	ParsingListResponseErrorCodeInternalError                    ParsingListResponseErrorCode = "INTERNAL_ERROR"
	ParsingListResponseErrorCodeInvalidPageRange                 ParsingListResponseErrorCode = "INVALID_PAGE_RANGE"
	ParsingListResponseErrorCodeInvalidTierVersionCombination    ParsingListResponseErrorCode = "INVALID_TIER_VERSION_COMBINATION"
	ParsingListResponseErrorCodeJobExpire                        ParsingListResponseErrorCode = "JOB_EXPIRE"
	ParsingListResponseErrorCodeNoDataFoundInFile                ParsingListResponseErrorCode = "NO_DATA_FOUND_IN_FILE"
	ParsingListResponseErrorCodeOfficeFileIsBroken               ParsingListResponseErrorCode = "OFFICE_FILE_IS_BROKEN"
	ParsingListResponseErrorCodePageFailureToleranceExceeded     ParsingListResponseErrorCode = "PAGE_FAILURE_TOLERANCE_EXCEEDED"
	ParsingListResponseErrorCodePdfIsBroken                      ParsingListResponseErrorCode = "PDF_IS_BROKEN"
	ParsingListResponseErrorCodePdfIsProtected                   ParsingListResponseErrorCode = "PDF_IS_PROTECTED"
	ParsingListResponseErrorCodeProcessingSizeLimitExceeded      ParsingListResponseErrorCode = "PROCESSING_SIZE_LIMIT_EXCEEDED"
	ParsingListResponseErrorCodeSpreadsheetProcessingError       ParsingListResponseErrorCode = "SPREADSHEET_PROCESSING_ERROR"
	ParsingListResponseErrorCodeTimeout                          ParsingListResponseErrorCode = "TIMEOUT"
	ParsingListResponseErrorCodeUnsupportedFileType              ParsingListResponseErrorCode = "UNSUPPORTED_FILE_TYPE"
	ParsingListResponseErrorCodeUnsupportedImageFormat           ParsingListResponseErrorCode = "UNSUPPORTED_IMAGE_FORMAT"
	ParsingListResponseErrorCodeURLAccessForbidden               ParsingListResponseErrorCode = "URL_ACCESS_FORBIDDEN"
	ParsingListResponseErrorCodeURLBadRequest                    ParsingListResponseErrorCode = "URL_BAD_REQUEST"
	ParsingListResponseErrorCodeURLClientError                   ParsingListResponseErrorCode = "URL_CLIENT_ERROR"
	ParsingListResponseErrorCodeURLConnectionError               ParsingListResponseErrorCode = "URL_CONNECTION_ERROR"
	ParsingListResponseErrorCodeURLDNSError                      ParsingListResponseErrorCode = "URL_DNS_ERROR"
	ParsingListResponseErrorCodeURLFetchTimeout                  ParsingListResponseErrorCode = "URL_FETCH_TIMEOUT"
	ParsingListResponseErrorCodeURLGone                          ParsingListResponseErrorCode = "URL_GONE"
	ParsingListResponseErrorCodeURLNotFound                      ParsingListResponseErrorCode = "URL_NOT_FOUND"
	ParsingListResponseErrorCodeURLRateLimited                   ParsingListResponseErrorCode = "URL_RATE_LIMITED"
	ParsingListResponseErrorCodeURLRequiresAuth                  ParsingListResponseErrorCode = "URL_REQUIRES_AUTH"
	ParsingListResponseErrorCodeURLServerError                   ParsingListResponseErrorCode = "URL_SERVER_ERROR"
	ParsingListResponseErrorCodeURLTlsError                      ParsingListResponseErrorCode = "URL_TLS_ERROR"
	ParsingListResponseErrorCodeWorkerCrash                      ParsingListResponseErrorCode = "WORKER_CRASH"
)

// Usage recorded against a job.
type ParsingListResponseUsage struct {
	// Total credits billed against this job. Null until billing has recorded it.
	Credits float64 `json:"credits" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Credits     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingListResponseUsage) RawJSON() string { return r.JSON.raw }
func (r *ParsingListResponseUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Confirmation that a parse job was deleted.
//
// A deleted job can no longer be fetched, so the response echoes back what it was
// rather than pointing at it. Returning the identifiers instead of an empty body
// lets a caller assert on the delete it just made without a follow-up request.
type ParsingDeleteResponse struct {
	// Identifier of the deleted parse job
	ID string `json:"id" api:"required"`
	// Project the deleted job belonged to
	ProjectID string `json:"project_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ProjectID   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *ParsingDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A parse job.
type ParsingCancelResponse struct {
	// Unique parse job identifier
	ID string `json:"id" api:"required"`
	// Project this job belongs to
	ProjectID string `json:"project_id" api:"required"`
	// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
	//
	// Any of "CANCELLED", "COMPLETED", "FAILED", "PENDING", "RUNNING".
	Status ParsingCancelResponseStatus `json:"status" api:"required"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Machine-readable failure reason when status is FAILED; null if it has no code
	ErrorCode ParsingCancelResponseErrorCode `json:"error_code" api:"nullable"`
	// Error details when status is FAILED
	ErrorMessage string `json:"error_message" api:"nullable"`
	// Optional display name for this parse job
	Name string `json:"name" api:"nullable"`
	// Parsing tier used for this job
	Tier string `json:"tier" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Usage recorded against a job.
	Usage ParsingCancelResponseUsage `json:"usage" api:"nullable"`
	// Key/value tags associated with this job.
	UserMetadata map[string]string `json:"user_metadata" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		ProjectID    respjson.Field
		Status       respjson.Field
		CreatedAt    respjson.Field
		ErrorCode    respjson.Field
		ErrorMessage respjson.Field
		Name         respjson.Field
		Tier         respjson.Field
		UpdatedAt    respjson.Field
		Usage        respjson.Field
		UserMetadata respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingCancelResponse) RawJSON() string { return r.JSON.raw }
func (r *ParsingCancelResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
type ParsingCancelResponseStatus string

const (
	ParsingCancelResponseStatusCancelled ParsingCancelResponseStatus = "CANCELLED"
	ParsingCancelResponseStatusCompleted ParsingCancelResponseStatus = "COMPLETED"
	ParsingCancelResponseStatusFailed    ParsingCancelResponseStatus = "FAILED"
	ParsingCancelResponseStatusPending   ParsingCancelResponseStatus = "PENDING"
	ParsingCancelResponseStatusRunning   ParsingCancelResponseStatus = "RUNNING"
)

// Machine-readable failure reason when status is FAILED; null if it has no code
type ParsingCancelResponseErrorCode string

const (
	ParsingCancelResponseErrorCodeAutoModeAndCostOptimizerConflict ParsingCancelResponseErrorCode = "AUTO_MODE_AND_COST_OPTIMIZER_CONFLICT"
	ParsingCancelResponseErrorCodeContentPolicyRefusal             ParsingCancelResponseErrorCode = "CONTENT_POLICY_REFUSAL"
	ParsingCancelResponseErrorCodeDocumentConversionError          ParsingCancelResponseErrorCode = "DOCUMENT_CONVERSION_ERROR"
	ParsingCancelResponseErrorCodeDocumentConversionTimeout        ParsingCancelResponseErrorCode = "DOCUMENT_CONVERSION_TIMEOUT"
	ParsingCancelResponseErrorCodeDocumentTooLarge                 ParsingCancelResponseErrorCode = "DOCUMENT_TOO_LARGE"
	ParsingCancelResponseErrorCodeFileIsCorrupt                    ParsingCancelResponseErrorCode = "FILE_IS_CORRUPT"
	ParsingCancelResponseErrorCodeFileIsEmpty                      ParsingCancelResponseErrorCode = "FILE_IS_EMPTY"
	ParsingCancelResponseErrorCodeInputFileNotFound                ParsingCancelResponseErrorCode = "INPUT_FILE_NOT_FOUND"
	ParsingCancelResponseErrorCodeInternalError                    ParsingCancelResponseErrorCode = "INTERNAL_ERROR"
	ParsingCancelResponseErrorCodeInvalidPageRange                 ParsingCancelResponseErrorCode = "INVALID_PAGE_RANGE"
	ParsingCancelResponseErrorCodeInvalidTierVersionCombination    ParsingCancelResponseErrorCode = "INVALID_TIER_VERSION_COMBINATION"
	ParsingCancelResponseErrorCodeJobExpire                        ParsingCancelResponseErrorCode = "JOB_EXPIRE"
	ParsingCancelResponseErrorCodeNoDataFoundInFile                ParsingCancelResponseErrorCode = "NO_DATA_FOUND_IN_FILE"
	ParsingCancelResponseErrorCodeOfficeFileIsBroken               ParsingCancelResponseErrorCode = "OFFICE_FILE_IS_BROKEN"
	ParsingCancelResponseErrorCodePageFailureToleranceExceeded     ParsingCancelResponseErrorCode = "PAGE_FAILURE_TOLERANCE_EXCEEDED"
	ParsingCancelResponseErrorCodePdfIsBroken                      ParsingCancelResponseErrorCode = "PDF_IS_BROKEN"
	ParsingCancelResponseErrorCodePdfIsProtected                   ParsingCancelResponseErrorCode = "PDF_IS_PROTECTED"
	ParsingCancelResponseErrorCodeProcessingSizeLimitExceeded      ParsingCancelResponseErrorCode = "PROCESSING_SIZE_LIMIT_EXCEEDED"
	ParsingCancelResponseErrorCodeSpreadsheetProcessingError       ParsingCancelResponseErrorCode = "SPREADSHEET_PROCESSING_ERROR"
	ParsingCancelResponseErrorCodeTimeout                          ParsingCancelResponseErrorCode = "TIMEOUT"
	ParsingCancelResponseErrorCodeUnsupportedFileType              ParsingCancelResponseErrorCode = "UNSUPPORTED_FILE_TYPE"
	ParsingCancelResponseErrorCodeUnsupportedImageFormat           ParsingCancelResponseErrorCode = "UNSUPPORTED_IMAGE_FORMAT"
	ParsingCancelResponseErrorCodeURLAccessForbidden               ParsingCancelResponseErrorCode = "URL_ACCESS_FORBIDDEN"
	ParsingCancelResponseErrorCodeURLBadRequest                    ParsingCancelResponseErrorCode = "URL_BAD_REQUEST"
	ParsingCancelResponseErrorCodeURLClientError                   ParsingCancelResponseErrorCode = "URL_CLIENT_ERROR"
	ParsingCancelResponseErrorCodeURLConnectionError               ParsingCancelResponseErrorCode = "URL_CONNECTION_ERROR"
	ParsingCancelResponseErrorCodeURLDNSError                      ParsingCancelResponseErrorCode = "URL_DNS_ERROR"
	ParsingCancelResponseErrorCodeURLFetchTimeout                  ParsingCancelResponseErrorCode = "URL_FETCH_TIMEOUT"
	ParsingCancelResponseErrorCodeURLGone                          ParsingCancelResponseErrorCode = "URL_GONE"
	ParsingCancelResponseErrorCodeURLNotFound                      ParsingCancelResponseErrorCode = "URL_NOT_FOUND"
	ParsingCancelResponseErrorCodeURLRateLimited                   ParsingCancelResponseErrorCode = "URL_RATE_LIMITED"
	ParsingCancelResponseErrorCodeURLRequiresAuth                  ParsingCancelResponseErrorCode = "URL_REQUIRES_AUTH"
	ParsingCancelResponseErrorCodeURLServerError                   ParsingCancelResponseErrorCode = "URL_SERVER_ERROR"
	ParsingCancelResponseErrorCodeURLTlsError                      ParsingCancelResponseErrorCode = "URL_TLS_ERROR"
	ParsingCancelResponseErrorCodeWorkerCrash                      ParsingCancelResponseErrorCode = "WORKER_CRASH"
)

// Usage recorded against a job.
type ParsingCancelResponseUsage struct {
	// Total credits billed against this job. Null until billing has recorded it.
	Credits float64 `json:"credits" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Credits     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingCancelResponseUsage) RawJSON() string { return r.JSON.raw }
func (r *ParsingCancelResponseUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parse result response with job status and optional content or metadata.
//
// The job field is always included. Other fields are included based on expand
// parameters.
type ParsingGetResponse struct {
	// Parse job status and metadata
	Job ParsingGetResponseJob `json:"job" api:"required"`
	// Beta: per-page form analysis results; node types the calling SDK predates are
	// left out.
	Forms ParsingGetResponseForms `json:"forms" api:"nullable"`
	// Metadata for all extracted images.
	ImagesContentMetadata ParsingGetResponseImagesContentMetadata `json:"images_content_metadata" api:"nullable"`
	// Structured JSON result (if requested)
	Items ParsingGetResponseItems `json:"items" api:"nullable"`
	// Job execution metadata (if requested)
	JobMetadata map[string]any `json:"job_metadata" api:"nullable"`
	// Markdown result (if requested)
	Markdown ParsingGetResponseMarkdown `json:"markdown" api:"nullable"`
	// Full raw markdown content (if requested)
	MarkdownFull string `json:"markdown_full" api:"nullable"`
	// Result containing metadata (page level and general) for the parsed document.
	Metadata      ParsingGetResponseMetadata `json:"metadata" api:"nullable"`
	RawParameters map[string]any             `json:"raw_parameters" api:"nullable"`
	// Metadata including size, existence, and presigned URLs for result files
	ResultContentMetadata map[string]ParsingGetResponseResultContentMetadata `json:"result_content_metadata" api:"nullable"`
	// Plain text result (if requested)
	Text ParsingGetResponseText `json:"text" api:"nullable"`
	// Full raw text content (if requested)
	TextFull string `json:"text_full" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Job                   respjson.Field
		Forms                 respjson.Field
		ImagesContentMetadata respjson.Field
		Items                 respjson.Field
		JobMetadata           respjson.Field
		Markdown              respjson.Field
		MarkdownFull          respjson.Field
		Metadata              respjson.Field
		RawParameters         respjson.Field
		ResultContentMetadata respjson.Field
		Text                  respjson.Field
		TextFull              respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponse) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parse job status and metadata
type ParsingGetResponseJob struct {
	// Unique parse job identifier
	ID string `json:"id" api:"required"`
	// Project this job belongs to
	ProjectID string `json:"project_id" api:"required"`
	// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
	//
	// Any of "CANCELLED", "COMPLETED", "FAILED", "PENDING", "RUNNING".
	Status string `json:"status" api:"required"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Machine-readable failure reason when status is FAILED; null if it has no code
	ErrorCode string `json:"error_code" api:"nullable"`
	// Error details when status is FAILED
	ErrorMessage string `json:"error_message" api:"nullable"`
	// Optional display name for this parse job
	Name string `json:"name" api:"nullable"`
	// Parsing tier used for this job
	Tier string `json:"tier" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Usage recorded against a job.
	Usage ParsingGetResponseJobUsage `json:"usage" api:"nullable"`
	// Key/value tags associated with this job.
	UserMetadata map[string]string `json:"user_metadata" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		ProjectID    respjson.Field
		Status       respjson.Field
		CreatedAt    respjson.Field
		ErrorCode    respjson.Field
		ErrorMessage respjson.Field
		Name         respjson.Field
		Tier         respjson.Field
		UpdatedAt    respjson.Field
		Usage        respjson.Field
		UserMetadata respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseJob) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseJob) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Usage recorded against a job.
type ParsingGetResponseJobUsage struct {
	// Total credits billed against this job. Null until billing has recorded it.
	Credits float64 `json:"credits" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Credits     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseJobUsage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseJobUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Beta: per-page form analysis results; node types the calling SDK predates are
// left out.
type ParsingGetResponseForms struct {
	// List of form pages or failed page entries
	Pages []ParsingGetResponseFormsPageUnion `json:"pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pages       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseForms) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseForms) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ParsingGetResponseFormsPageUnion contains all possible properties and values
// from [ParsingGetResponseFormsPageFormsResultPage],
// [ParsingGetResponseFormsPageFailedFormsPage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ParsingGetResponseFormsPageUnion struct {
	// This field is from variant [ParsingGetResponseFormsPageFormsResultPage].
	Forms      []Form `json:"forms"`
	PageNumber int64  `json:"page_number"`
	Success    bool   `json:"success"`
	// This field is from variant [ParsingGetResponseFormsPageFormsResultPage].
	DetectedFormTypes []string `json:"detected_form_types"`
	// This field is from variant [ParsingGetResponseFormsPageFormsResultPage].
	PageHeight float64 `json:"page_height"`
	// This field is from variant [ParsingGetResponseFormsPageFormsResultPage].
	PageWidth float64 `json:"page_width"`
	// This field is from variant [ParsingGetResponseFormsPageFailedFormsPage].
	Error string `json:"error"`
	JSON  struct {
		Forms             respjson.Field
		PageNumber        respjson.Field
		Success           respjson.Field
		DetectedFormTypes respjson.Field
		PageHeight        respjson.Field
		PageWidth         respjson.Field
		Error             respjson.Field
		raw               string
	} `json:"-"`
}

func (u ParsingGetResponseFormsPageUnion) AsFormsResultPage() (v ParsingGetResponseFormsPageFormsResultPage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetResponseFormsPageUnion) AsFailedFormsPage() (v ParsingGetResponseFormsPageFailedFormsPage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ParsingGetResponseFormsPageUnion) RawJSON() string { return u.JSON.raw }

func (r *ParsingGetResponseFormsPageUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Forms found on one page. Pages without form content have an empty forms list.
type ParsingGetResponseFormsPageFormsResultPage struct {
	// Forms detected on the page
	Forms []Form `json:"forms" api:"required"`
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Success indicator
	Success bool `json:"success" api:"required"`
	// Form types detected on the page (e.g. 'w2', 'other'), or null if not a form
	DetectedFormTypes []string `json:"detected_form_types" api:"nullable"`
	// Height of the page in points
	PageHeight float64 `json:"page_height" api:"nullable"`
	// Width of the page in points
	PageWidth float64 `json:"page_width" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Forms             respjson.Field
		PageNumber        respjson.Field
		Success           respjson.Field
		DetectedFormTypes respjson.Field
		PageHeight        respjson.Field
		PageWidth         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseFormsPageFormsResultPage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseFormsPageFormsResultPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A page whose processing failed.
type ParsingGetResponseFormsPageFailedFormsPage struct {
	// Error message describing the failure
	Error string `json:"error" api:"required"`
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Failure indicator
	Success bool `json:"success" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		PageNumber  respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseFormsPageFailedFormsPage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseFormsPageFailedFormsPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata for all extracted images.
type ParsingGetResponseImagesContentMetadata struct {
	// List of image metadata with presigned URLs
	Images []ParsingGetResponseImagesContentMetadataImage `json:"images" api:"required"`
	// Total number of extracted images
	TotalCount int64 `json:"total_count" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Images      respjson.Field
		TotalCount  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseImagesContentMetadata) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseImagesContentMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata for a single extracted image.
type ParsingGetResponseImagesContentMetadataImage struct {
	// Image filename (e.g., 'image_0.png')
	Filename string `json:"filename" api:"required"`
	// Index of the image in the extraction order
	Index int64 `json:"index" api:"required"`
	// Bounding box for an image on its page.
	Bbox ParsingGetResponseImagesContentMetadataImageBbox `json:"bbox" api:"nullable"`
	// Image category: 'screenshot' (full page), 'embedded' (images in document), or
	// 'layout' (cropped from layout detection)
	//
	// Any of "embedded", "layout", "screenshot".
	Category string `json:"category" api:"nullable"`
	// MIME type of the image
	ContentType string `json:"content_type" api:"nullable"`
	// Layout class of the region a layout image was cut from: 'chart', 'table',
	// 'image' or 'seal'. Null for other images.
	Label string `json:"label" api:"nullable"`
	// Presigned URL to download the image
	PresignedURL string `json:"presigned_url" api:"nullable"`
	// Deprecated: always returns None. Will be removed in a future release.
	//
	// Deprecated: deprecated
	SizeBytes int64 `json:"size_bytes" api:"nullable"`
	// Figure classes of the region a layout image was cut from, e.g. ['line_chart'] or
	// ['logo']; empty when the region has no figure classification. Null for other
	// images.
	Sublabels []string `json:"sublabels" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Filename     respjson.Field
		Index        respjson.Field
		Bbox         respjson.Field
		Category     respjson.Field
		ContentType  respjson.Field
		Label        respjson.Field
		PresignedURL respjson.Field
		SizeBytes    respjson.Field
		Sublabels    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseImagesContentMetadataImage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseImagesContentMetadataImage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Bounding box for an image on its page.
type ParsingGetResponseImagesContentMetadataImageBbox struct {
	// Height of the bounding box
	H int64 `json:"h" api:"required"`
	// Width of the bounding box
	W int64 `json:"w" api:"required"`
	// X coordinate of the bounding box
	X int64 `json:"x" api:"required"`
	// Y coordinate of the bounding box
	Y int64 `json:"y" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		H           respjson.Field
		W           respjson.Field
		X           respjson.Field
		Y           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseImagesContentMetadataImageBbox) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseImagesContentMetadataImageBbox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Structured JSON result (if requested)
type ParsingGetResponseItems struct {
	// List of structured pages or failed page entries
	Pages []ParsingGetResponseItemsPageUnion `json:"pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pages       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseItems) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseItems) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ParsingGetResponseItemsPageUnion contains all possible properties and values
// from [ParsingGetResponseItemsPageStructuredResultPage],
// [ParsingGetResponseItemsPageFailedStructuredPage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ParsingGetResponseItemsPageUnion struct {
	// This field is from variant [ParsingGetResponseItemsPageStructuredResultPage].
	Items []ParsingGetResponseItemsPageStructuredResultPageItemUnion `json:"items"`
	// This field is from variant [ParsingGetResponseItemsPageStructuredResultPage].
	PageHeight float64 `json:"page_height"`
	PageNumber int64   `json:"page_number"`
	// This field is from variant [ParsingGetResponseItemsPageStructuredResultPage].
	PageWidth float64 `json:"page_width"`
	Success   bool    `json:"success"`
	// This field is from variant [ParsingGetResponseItemsPageStructuredResultPage].
	ParseConcerns []ParsingGetResponseItemsPageStructuredResultPageParseConcern `json:"parse_concerns"`
	// This field is from variant [ParsingGetResponseItemsPageStructuredResultPage].
	Revisions []ParsingGetResponseItemsPageStructuredResultPageRevision `json:"revisions"`
	// This field is from variant [ParsingGetResponseItemsPageFailedStructuredPage].
	Error string `json:"error"`
	JSON  struct {
		Items         respjson.Field
		PageHeight    respjson.Field
		PageNumber    respjson.Field
		PageWidth     respjson.Field
		Success       respjson.Field
		ParseConcerns respjson.Field
		Revisions     respjson.Field
		Error         respjson.Field
		raw           string
	} `json:"-"`
}

func (u ParsingGetResponseItemsPageUnion) AsStructuredResultPage() (v ParsingGetResponseItemsPageStructuredResultPage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetResponseItemsPageUnion) AsFailedStructuredPage() (v ParsingGetResponseItemsPageFailedStructuredPage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ParsingGetResponseItemsPageUnion) RawJSON() string { return u.JSON.raw }

func (r *ParsingGetResponseItemsPageUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Successfully parsed page in structured items output.
type ParsingGetResponseItemsPageStructuredResultPage struct {
	// List of structured items on the page
	Items []ParsingGetResponseItemsPageStructuredResultPageItemUnion `json:"items" api:"required"`
	// Height of the page in points
	PageHeight float64 `json:"page_height" api:"required"`
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Width of the page in points
	PageWidth float64 `json:"page_width" api:"required"`
	// Success indicator
	Success bool `json:"success" api:"required"`
	// Quality concerns about page content outside any table (e.g.
	// struck_text_not_marked, page_rows_not_in_output); absent when none were found
	ParseConcerns []ParsingGetResponseItemsPageStructuredResultPageParseConcern `json:"parse_concerns" api:"nullable"`
	// Extracted revisions and comments on the page
	Revisions []ParsingGetResponseItemsPageStructuredResultPageRevision `json:"revisions" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items         respjson.Field
		PageHeight    respjson.Field
		PageNumber    respjson.Field
		PageWidth     respjson.Field
		Success       respjson.Field
		ParseConcerns respjson.Field
		Revisions     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseItemsPageStructuredResultPage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseItemsPageStructuredResultPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ParsingGetResponseItemsPageStructuredResultPageItemUnion contains all possible
// properties and values from [CodeItem], [FooterItem], [HeaderItem],
// [HeadingItem], [ImageItem], [LinkItem], [ListItem], [TableItem], [TextItem].
//
// Use the [ParsingGetResponseItemsPageStructuredResultPageItemUnion.AsAny] method
// to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ParsingGetResponseItemsPageStructuredResultPageItemUnion struct {
	Md          string `json:"md"`
	Value       string `json:"value"`
	Bbox        []BBox `json:"bbox"`
	Description string `json:"description"`
	// This field is from variant [CodeItem].
	Language string `json:"language"`
	// Any of "code", "footer", "header", "heading", "image", "link", "list", "table",
	// "text".
	Type string `json:"type"`
	// This field is a union of [[]FooterItemItemUnion], [[]HeaderItemItemUnion],
	// [[]ListItemItemUnion]
	Items ParsingGetResponseItemsPageStructuredResultPageItemUnionItems `json:"items"`
	// This field is from variant [HeadingItem].
	Level int64 `json:"level"`
	// This field is from variant [ImageItem].
	Caption string `json:"caption"`
	URL     string `json:"url"`
	// This field is from variant [LinkItem].
	Text string `json:"text"`
	// This field is from variant [ListItem].
	Ordered bool `json:"ordered"`
	// This field is from variant [TableItem].
	Csv string `json:"csv"`
	// This field is from variant [TableItem].
	HTML string `json:"html"`
	// This field is from variant [TableItem].
	Rows [][]*TableItemRowUnion `json:"rows"`
	// This field is from variant [TableItem].
	CellStyles []TableItemCellStyle `json:"cell_styles"`
	// This field is from variant [TableItem].
	MergedFromPages []int64 `json:"merged_from_pages"`
	// This field is from variant [TableItem].
	MergedIntoPage int64 `json:"merged_into_page"`
	// This field is from variant [TableItem].
	ParseConcerns []TableItemParseConcern `json:"parse_concerns"`
	JSON          struct {
		Md              respjson.Field
		Value           respjson.Field
		Bbox            respjson.Field
		Description     respjson.Field
		Language        respjson.Field
		Type            respjson.Field
		Items           respjson.Field
		Level           respjson.Field
		Caption         respjson.Field
		URL             respjson.Field
		Text            respjson.Field
		Ordered         respjson.Field
		Csv             respjson.Field
		HTML            respjson.Field
		Rows            respjson.Field
		CellStyles      respjson.Field
		MergedFromPages respjson.Field
		MergedIntoPage  respjson.Field
		ParseConcerns   respjson.Field
		raw             string
	} `json:"-"`
}

// anyParsingGetResponseItemsPageStructuredResultPageItem is implemented by each
// variant of [ParsingGetResponseItemsPageStructuredResultPageItemUnion] to add
// type safety for the return type of
// [ParsingGetResponseItemsPageStructuredResultPageItemUnion.AsAny]
type anyParsingGetResponseItemsPageStructuredResultPageItem interface {
	implParsingGetResponseItemsPageStructuredResultPageItemUnion()
}

func (CodeItem) implParsingGetResponseItemsPageStructuredResultPageItemUnion()    {}
func (FooterItem) implParsingGetResponseItemsPageStructuredResultPageItemUnion()  {}
func (HeaderItem) implParsingGetResponseItemsPageStructuredResultPageItemUnion()  {}
func (HeadingItem) implParsingGetResponseItemsPageStructuredResultPageItemUnion() {}
func (ImageItem) implParsingGetResponseItemsPageStructuredResultPageItemUnion()   {}
func (LinkItem) implParsingGetResponseItemsPageStructuredResultPageItemUnion()    {}
func (ListItem) implParsingGetResponseItemsPageStructuredResultPageItemUnion()    {}
func (TableItem) implParsingGetResponseItemsPageStructuredResultPageItemUnion()   {}
func (TextItem) implParsingGetResponseItemsPageStructuredResultPageItemUnion()    {}

// Use the following switch statement to find the correct variant
//
//	switch variant := ParsingGetResponseItemsPageStructuredResultPageItemUnion.AsAny().(type) {
//	case llamacloud.CodeItem:
//	case llamacloud.FooterItem:
//	case llamacloud.HeaderItem:
//	case llamacloud.HeadingItem:
//	case llamacloud.ImageItem:
//	case llamacloud.LinkItem:
//	case llamacloud.ListItem:
//	case llamacloud.TableItem:
//	case llamacloud.TextItem:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u ParsingGetResponseItemsPageStructuredResultPageItemUnion) AsAny() anyParsingGetResponseItemsPageStructuredResultPageItem {
	switch u.Type {
	case "code":
		return u.AsCode()
	case "footer":
		return u.AsFooter()
	case "header":
		return u.AsHeader()
	case "heading":
		return u.AsHeading()
	case "image":
		return u.AsImage()
	case "link":
		return u.AsLink()
	case "list":
		return u.AsList()
	case "table":
		return u.AsTable()
	case "text":
		return u.AsText()
	}
	return nil
}

func (u ParsingGetResponseItemsPageStructuredResultPageItemUnion) AsCode() (v CodeItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetResponseItemsPageStructuredResultPageItemUnion) AsFooter() (v FooterItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetResponseItemsPageStructuredResultPageItemUnion) AsHeader() (v HeaderItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetResponseItemsPageStructuredResultPageItemUnion) AsHeading() (v HeadingItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetResponseItemsPageStructuredResultPageItemUnion) AsImage() (v ImageItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetResponseItemsPageStructuredResultPageItemUnion) AsLink() (v LinkItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetResponseItemsPageStructuredResultPageItemUnion) AsList() (v ListItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetResponseItemsPageStructuredResultPageItemUnion) AsTable() (v TableItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetResponseItemsPageStructuredResultPageItemUnion) AsText() (v TextItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ParsingGetResponseItemsPageStructuredResultPageItemUnion) RawJSON() string { return u.JSON.raw }

func (r *ParsingGetResponseItemsPageStructuredResultPageItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ParsingGetResponseItemsPageStructuredResultPageItemUnionItems is an implicit
// subunion of [ParsingGetResponseItemsPageStructuredResultPageItemUnion].
// ParsingGetResponseItemsPageStructuredResultPageItemUnionItems provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [ParsingGetResponseItemsPageStructuredResultPageItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfItems]
type ParsingGetResponseItemsPageStructuredResultPageItemUnionItems struct {
	// This field will be present if the value is a [[]FooterItemItemUnion] instead of
	// an object.
	OfItems []FooterItemItemUnion `json:",inline"`
	JSON    struct {
		OfItems respjson.Field
		raw     string
	} `json:"-"`
}

func (r *ParsingGetResponseItemsPageStructuredResultPageItemUnionItems) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ParsingGetResponseItemsPageStructuredResultPageParseConcern struct {
	// Human-readable details about the concern
	Details string `json:"details" api:"required"`
	// Type of parse concern (e.g. header_value_type_mismatch,
	// inconsistent_row_cell_count)
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Details     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseItemsPageStructuredResultPageParseConcern) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetResponseItemsPageStructuredResultPageParseConcern) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One extracted document revision linked to page content.
type ParsingGetResponseItemsPageStructuredResultPageRevision struct {
	// Revision or comment content
	Content string `json:"content" api:"required"`
	// Bounding box of the printed revision balloon
	RevisionBbox ParsingGetResponseItemsPageStructuredResultPageRevisionRevisionBbox `json:"revision_bbox" api:"required"`
	// Best available target text in the page content
	Target string `json:"target" api:"required"`
	// Union bounding box of the target spans
	TargetBbox ParsingGetResponseItemsPageStructuredResultPageRevisionTargetBbox `json:"target_bbox" api:"required"`
	// Type of revision
	//
	// Any of "comment", "deleted", "formatted", "inserted", "moved_from", "moved_to".
	Type string `json:"type" api:"required"`
	// Revision author, when available
	Author string `json:"author" api:"nullable"`
	// Exclusive end offset in final page markdown
	EndIndex int64 `json:"end_index" api:"nullable"`
	// Inclusive start offset in final page markdown
	StartIndex int64 `json:"start_index" api:"nullable"`
	// Disconnected target spans, when present
	TargetSpans []ParsingGetResponseItemsPageStructuredResultPageRevisionTargetSpan `json:"target_spans" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content      respjson.Field
		RevisionBbox respjson.Field
		Target       respjson.Field
		TargetBbox   respjson.Field
		Type         respjson.Field
		Author       respjson.Field
		EndIndex     respjson.Field
		StartIndex   respjson.Field
		TargetSpans  respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseItemsPageStructuredResultPageRevision) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseItemsPageStructuredResultPageRevision) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Bounding box of the printed revision balloon
type ParsingGetResponseItemsPageStructuredResultPageRevisionRevisionBbox struct {
	// Height of the bounding box
	H float64 `json:"h" api:"required"`
	// Width of the bounding box
	W float64 `json:"w" api:"required"`
	// X coordinate of the bounding box
	X float64 `json:"x" api:"required"`
	// Y coordinate of the bounding box
	Y float64 `json:"y" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		H           respjson.Field
		W           respjson.Field
		X           respjson.Field
		Y           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseItemsPageStructuredResultPageRevisionRevisionBbox) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetResponseItemsPageStructuredResultPageRevisionRevisionBbox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Union bounding box of the target spans
type ParsingGetResponseItemsPageStructuredResultPageRevisionTargetBbox struct {
	// Height of the bounding box
	H float64 `json:"h" api:"required"`
	// Width of the bounding box
	W float64 `json:"w" api:"required"`
	// X coordinate of the bounding box
	X float64 `json:"x" api:"required"`
	// Y coordinate of the bounding box
	Y float64 `json:"y" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		H           respjson.Field
		W           respjson.Field
		X           respjson.Field
		Y           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseItemsPageStructuredResultPageRevisionTargetBbox) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetResponseItemsPageStructuredResultPageRevisionTargetBbox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One contiguous target span linked to a document revision.
type ParsingGetResponseItemsPageStructuredResultPageRevisionTargetSpan struct {
	// Text covered by this target span
	Target string `json:"target" api:"required"`
	// Bounding box of this target span
	TargetBbox ParsingGetResponseItemsPageStructuredResultPageRevisionTargetSpanTargetBbox `json:"target_bbox" api:"required"`
	// Exclusive end offset in final page markdown
	EndIndex int64 `json:"end_index" api:"nullable"`
	// Inclusive start offset in final page markdown
	StartIndex int64 `json:"start_index" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		TargetBbox  respjson.Field
		EndIndex    respjson.Field
		StartIndex  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseItemsPageStructuredResultPageRevisionTargetSpan) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetResponseItemsPageStructuredResultPageRevisionTargetSpan) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Bounding box of this target span
type ParsingGetResponseItemsPageStructuredResultPageRevisionTargetSpanTargetBbox struct {
	// Height of the bounding box
	H float64 `json:"h" api:"required"`
	// Width of the bounding box
	W float64 `json:"w" api:"required"`
	// X coordinate of the bounding box
	X float64 `json:"x" api:"required"`
	// Y coordinate of the bounding box
	Y float64 `json:"y" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		H           respjson.Field
		W           respjson.Field
		X           respjson.Field
		Y           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseItemsPageStructuredResultPageRevisionTargetSpanTargetBbox) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetResponseItemsPageStructuredResultPageRevisionTargetSpanTargetBbox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ParsingGetResponseItemsPageFailedStructuredPage struct {
	// Error message describing the failure
	Error string `json:"error" api:"required"`
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Failure indicator
	Success bool `json:"success" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		PageNumber  respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseItemsPageFailedStructuredPage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseItemsPageFailedStructuredPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Markdown result (if requested)
type ParsingGetResponseMarkdown struct {
	// List of markdown pages or failed page entries
	Pages []ParsingGetResponseMarkdownPageUnion `json:"pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pages       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseMarkdown) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseMarkdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ParsingGetResponseMarkdownPageUnion contains all possible properties and values
// from [ParsingGetResponseMarkdownPageMarkdownResultPage],
// [ParsingGetResponseMarkdownPageFailedMarkdownPage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ParsingGetResponseMarkdownPageUnion struct {
	// This field is from variant [ParsingGetResponseMarkdownPageMarkdownResultPage].
	Markdown   string `json:"markdown"`
	PageNumber int64  `json:"page_number"`
	Success    bool   `json:"success"`
	// This field is from variant [ParsingGetResponseMarkdownPageMarkdownResultPage].
	Footer string `json:"footer"`
	// This field is from variant [ParsingGetResponseMarkdownPageMarkdownResultPage].
	Header string `json:"header"`
	// This field is from variant [ParsingGetResponseMarkdownPageMarkdownResultPage].
	LineNumbers []ParsingGetResponseMarkdownPageMarkdownResultPageLineNumber `json:"line_numbers"`
	// This field is from variant [ParsingGetResponseMarkdownPageFailedMarkdownPage].
	Error string `json:"error"`
	JSON  struct {
		Markdown    respjson.Field
		PageNumber  respjson.Field
		Success     respjson.Field
		Footer      respjson.Field
		Header      respjson.Field
		LineNumbers respjson.Field
		Error       respjson.Field
		raw         string
	} `json:"-"`
}

func (u ParsingGetResponseMarkdownPageUnion) AsMarkdownResultPage() (v ParsingGetResponseMarkdownPageMarkdownResultPage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetResponseMarkdownPageUnion) AsFailedMarkdownPage() (v ParsingGetResponseMarkdownPageFailedMarkdownPage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ParsingGetResponseMarkdownPageUnion) RawJSON() string { return u.JSON.raw }

func (r *ParsingGetResponseMarkdownPageUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ParsingGetResponseMarkdownPageMarkdownResultPage struct {
	// Markdown content of the page
	Markdown string `json:"markdown" api:"required"`
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Success indicator
	Success bool `json:"success" api:"required"`
	// Footer of the page in markdown
	Footer string `json:"footer" api:"nullable"`
	// Header of the page in markdown
	Header string `json:"header" api:"nullable"`
	// Printed line numbers linked to final page markdown
	LineNumbers []ParsingGetResponseMarkdownPageMarkdownResultPageLineNumber `json:"line_numbers" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Markdown    respjson.Field
		PageNumber  respjson.Field
		Success     respjson.Field
		Footer      respjson.Field
		Header      respjson.Field
		LineNumbers respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseMarkdownPageMarkdownResultPage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseMarkdownPageMarkdownResultPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Source line number linked to final page markdown.
type ParsingGetResponseMarkdownPageMarkdownResultPageLineNumber struct {
	// Zero-based exclusive UTF-16 code-unit offset in final page markdown
	EndIndex int64 `json:"end_index" api:"required"`
	// Printed source line number
	LineNumber string `json:"line_number" api:"required"`
	// Zero-based inclusive UTF-16 code-unit offset in final page markdown
	StartIndex int64 `json:"start_index" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndIndex    respjson.Field
		LineNumber  respjson.Field
		StartIndex  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseMarkdownPageMarkdownResultPageLineNumber) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetResponseMarkdownPageMarkdownResultPageLineNumber) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ParsingGetResponseMarkdownPageFailedMarkdownPage struct {
	// Error message describing the failure
	Error string `json:"error" api:"required"`
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Failure indicator
	Success bool `json:"success" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		PageNumber  respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseMarkdownPageFailedMarkdownPage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseMarkdownPageFailedMarkdownPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Result containing metadata (page level and general) for the parsed document.
type ParsingGetResponseMetadata struct {
	// List of page metadata entries
	Pages []ParsingGetResponseMetadataPage `json:"pages" api:"required"`
	// Document-level metadata information.
	Document ParsingGetResponseMetadataDocument `json:"document" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pages       respjson.Field
		Document    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseMetadata) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Page-level metadata including confidence scores and presentation-specific data.
type ParsingGetResponseMetadataPage struct {
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Confidence score for the page parsing (0-1)
	Confidence float64 `json:"confidence" api:"nullable"`
	// Whether cost-optimized parsing was used for the page
	CostOptimized bool `json:"cost_optimized" api:"nullable"`
	// Original orientation angle of the page in degrees
	OriginalOrientationAngle int64 `json:"original_orientation_angle" api:"nullable"`
	// Printed page number as it appears in the document
	PrintedPageNumber string `json:"printed_page_number" api:"nullable"`
	// Section name from presentation slides
	SlideSectionName string `json:"slide_section_name" api:"nullable"`
	// Speaker notes from presentation slides
	SpeakerNotes string `json:"speaker_notes" api:"nullable"`
	// Whether auto mode was triggered for the page
	TriggeredAutoMode bool `json:"triggered_auto_mode" api:"nullable"`
	// Watermark text detected on the page (e.g., 'CONFIDENTIAL'). Only reported on
	// version 2026-09-28 or later of the cost_effective, agentic, and agentic_plus
	// tiers
	Watermark string `json:"watermark" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageNumber               respjson.Field
		Confidence               respjson.Field
		CostOptimized            respjson.Field
		OriginalOrientationAngle respjson.Field
		PrintedPageNumber        respjson.Field
		SlideSectionName         respjson.Field
		SpeakerNotes             respjson.Field
		TriggeredAutoMode        respjson.Field
		Watermark                respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseMetadataPage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseMetadataPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Document-level metadata information.
type ParsingGetResponseMetadataDocument struct {
	// Mean confidence score across pages scored by the high-effort confidence judge
	// (0-1)
	Confidence float64 `json:"confidence" api:"nullable"`
	// Coverage and worst-page details for document confidence.
	ConfidenceBreakdown ParsingGetResponseMetadataDocumentConfidenceBreakdown `json:"confidence_breakdown" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Confidence          respjson.Field
		ConfidenceBreakdown respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseMetadataDocument) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseMetadataDocument) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Coverage and worst-page details for document confidence.
type ParsingGetResponseMetadataDocumentConfidenceBreakdown struct {
	// Lowest confidence score among pages scored by the high-effort confidence judge
	MinPageScore float64 `json:"min_page_score" api:"required"`
	// Number of pages successfully scored by the high-effort confidence judge
	ScoredPages int64 `json:"scored_pages" api:"required"`
	// Total number of pages in the parsed document
	TotalPages int64 `json:"total_pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MinPageScore respjson.Field
		ScoredPages  respjson.Field
		TotalPages   respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseMetadataDocumentConfidenceBreakdown) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseMetadataDocumentConfidenceBreakdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata about a specific result type stored in S3.
type ParsingGetResponseResultContentMetadata struct {
	// Size of the result file in bytes
	SizeBytes int64 `json:"size_bytes" api:"required"`
	// Whether the result file exists in S3
	Exists bool `json:"exists"`
	// Presigned URL to download the result file
	PresignedURL string `json:"presigned_url" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SizeBytes    respjson.Field
		Exists       respjson.Field
		PresignedURL respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseResultContentMetadata) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseResultContentMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Plain text result (if requested)
type ParsingGetResponseText struct {
	// List of text pages
	Pages []ParsingGetResponseTextPage `json:"pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pages       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseText) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseText) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ParsingGetResponseTextPage struct {
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Plain text content of the page
	Text string `json:"text" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageNumber  respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetResponseTextPage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetResponseTextPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parse result response with job status and optional content or metadata.
//
// The job field is always included. Other fields are included based on expand
// parameters.
type ParsingGetCompletionResponse struct {
	// Parse job status and metadata
	Job ParsingGetCompletionResponseJob `json:"job" api:"required"`
	// Beta: per-page form analysis results; node types the calling SDK predates are
	// left out.
	Forms ParsingGetCompletionResponseForms `json:"forms" api:"nullable"`
	// Metadata for all extracted images.
	ImagesContentMetadata ParsingGetCompletionResponseImagesContentMetadata `json:"images_content_metadata" api:"nullable"`
	// Structured JSON result (if requested)
	Items ParsingGetCompletionResponseItems `json:"items" api:"nullable"`
	// Job execution metadata (if requested)
	JobMetadata map[string]any `json:"job_metadata" api:"nullable"`
	// Markdown result (if requested)
	Markdown ParsingGetCompletionResponseMarkdown `json:"markdown" api:"nullable"`
	// Full raw markdown content (if requested)
	MarkdownFull string `json:"markdown_full" api:"nullable"`
	// Result containing metadata (page level and general) for the parsed document.
	Metadata      ParsingGetCompletionResponseMetadata `json:"metadata" api:"nullable"`
	RawParameters map[string]any                       `json:"raw_parameters" api:"nullable"`
	// Metadata including size, existence, and presigned URLs for result files
	ResultContentMetadata map[string]ParsingGetCompletionResponseResultContentMetadata `json:"result_content_metadata" api:"nullable"`
	// Plain text result (if requested)
	Text ParsingGetCompletionResponseText `json:"text" api:"nullable"`
	// Full raw text content (if requested)
	TextFull string `json:"text_full" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Job                   respjson.Field
		Forms                 respjson.Field
		ImagesContentMetadata respjson.Field
		Items                 respjson.Field
		JobMetadata           respjson.Field
		Markdown              respjson.Field
		MarkdownFull          respjson.Field
		Metadata              respjson.Field
		RawParameters         respjson.Field
		ResultContentMetadata respjson.Field
		Text                  respjson.Field
		TextFull              respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponse) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parse job status and metadata
type ParsingGetCompletionResponseJob struct {
	// Unique parse job identifier
	ID string `json:"id" api:"required"`
	// Project this job belongs to
	ProjectID string `json:"project_id" api:"required"`
	// Current job status: PENDING, RUNNING, COMPLETED, FAILED, or CANCELLED
	//
	// Any of "CANCELLED", "COMPLETED", "FAILED", "PENDING", "RUNNING".
	Status string `json:"status" api:"required"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Machine-readable failure reason when status is FAILED; null if it has no code
	ErrorCode string `json:"error_code" api:"nullable"`
	// Error details when status is FAILED
	ErrorMessage string `json:"error_message" api:"nullable"`
	// Optional display name for this parse job
	Name string `json:"name" api:"nullable"`
	// Parsing tier used for this job
	Tier string `json:"tier" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// Usage recorded against a job.
	Usage ParsingGetCompletionResponseJobUsage `json:"usage" api:"nullable"`
	// Key/value tags associated with this job.
	UserMetadata map[string]string `json:"user_metadata" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		ProjectID    respjson.Field
		Status       respjson.Field
		CreatedAt    respjson.Field
		ErrorCode    respjson.Field
		ErrorMessage respjson.Field
		Name         respjson.Field
		Tier         respjson.Field
		UpdatedAt    respjson.Field
		Usage        respjson.Field
		UserMetadata respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseJob) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseJob) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Usage recorded against a job.
type ParsingGetCompletionResponseJobUsage struct {
	// Total credits billed against this job. Null until billing has recorded it.
	Credits float64 `json:"credits" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Credits     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseJobUsage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseJobUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Beta: per-page form analysis results; node types the calling SDK predates are
// left out.
type ParsingGetCompletionResponseForms struct {
	// List of form pages or failed page entries
	Pages []ParsingGetCompletionResponseFormsPageUnion `json:"pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pages       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseForms) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseForms) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ParsingGetCompletionResponseFormsPageUnion contains all possible properties and
// values from [ParsingGetCompletionResponseFormsPageFormsResultPage],
// [ParsingGetCompletionResponseFormsPageFailedFormsPage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ParsingGetCompletionResponseFormsPageUnion struct {
	// This field is from variant
	// [ParsingGetCompletionResponseFormsPageFormsResultPage].
	Forms      []Form `json:"forms"`
	PageNumber int64  `json:"page_number"`
	Success    bool   `json:"success"`
	// This field is from variant
	// [ParsingGetCompletionResponseFormsPageFormsResultPage].
	DetectedFormTypes []string `json:"detected_form_types"`
	// This field is from variant
	// [ParsingGetCompletionResponseFormsPageFormsResultPage].
	PageHeight float64 `json:"page_height"`
	// This field is from variant
	// [ParsingGetCompletionResponseFormsPageFormsResultPage].
	PageWidth float64 `json:"page_width"`
	// This field is from variant
	// [ParsingGetCompletionResponseFormsPageFailedFormsPage].
	Error string `json:"error"`
	JSON  struct {
		Forms             respjson.Field
		PageNumber        respjson.Field
		Success           respjson.Field
		DetectedFormTypes respjson.Field
		PageHeight        respjson.Field
		PageWidth         respjson.Field
		Error             respjson.Field
		raw               string
	} `json:"-"`
}

func (u ParsingGetCompletionResponseFormsPageUnion) AsFormsResultPage() (v ParsingGetCompletionResponseFormsPageFormsResultPage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetCompletionResponseFormsPageUnion) AsFailedFormsPage() (v ParsingGetCompletionResponseFormsPageFailedFormsPage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ParsingGetCompletionResponseFormsPageUnion) RawJSON() string { return u.JSON.raw }

func (r *ParsingGetCompletionResponseFormsPageUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Forms found on one page. Pages without form content have an empty forms list.
type ParsingGetCompletionResponseFormsPageFormsResultPage struct {
	// Forms detected on the page
	Forms []Form `json:"forms" api:"required"`
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Success indicator
	Success bool `json:"success" api:"required"`
	// Form types detected on the page (e.g. 'w2', 'other'), or null if not a form
	DetectedFormTypes []string `json:"detected_form_types" api:"nullable"`
	// Height of the page in points
	PageHeight float64 `json:"page_height" api:"nullable"`
	// Width of the page in points
	PageWidth float64 `json:"page_width" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Forms             respjson.Field
		PageNumber        respjson.Field
		Success           respjson.Field
		DetectedFormTypes respjson.Field
		PageHeight        respjson.Field
		PageWidth         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseFormsPageFormsResultPage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseFormsPageFormsResultPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A page whose processing failed.
type ParsingGetCompletionResponseFormsPageFailedFormsPage struct {
	// Error message describing the failure
	Error string `json:"error" api:"required"`
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Failure indicator
	Success bool `json:"success" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		PageNumber  respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseFormsPageFailedFormsPage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseFormsPageFailedFormsPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata for all extracted images.
type ParsingGetCompletionResponseImagesContentMetadata struct {
	// List of image metadata with presigned URLs
	Images []ParsingGetCompletionResponseImagesContentMetadataImage `json:"images" api:"required"`
	// Total number of extracted images
	TotalCount int64 `json:"total_count" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Images      respjson.Field
		TotalCount  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseImagesContentMetadata) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseImagesContentMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata for a single extracted image.
type ParsingGetCompletionResponseImagesContentMetadataImage struct {
	// Image filename (e.g., 'image_0.png')
	Filename string `json:"filename" api:"required"`
	// Index of the image in the extraction order
	Index int64 `json:"index" api:"required"`
	// Bounding box for an image on its page.
	Bbox ParsingGetCompletionResponseImagesContentMetadataImageBbox `json:"bbox" api:"nullable"`
	// Image category: 'screenshot' (full page), 'embedded' (images in document), or
	// 'layout' (cropped from layout detection)
	//
	// Any of "embedded", "layout", "screenshot".
	Category string `json:"category" api:"nullable"`
	// MIME type of the image
	ContentType string `json:"content_type" api:"nullable"`
	// Layout class of the region a layout image was cut from: 'chart', 'table',
	// 'image' or 'seal'. Null for other images.
	Label string `json:"label" api:"nullable"`
	// Presigned URL to download the image
	PresignedURL string `json:"presigned_url" api:"nullable"`
	// Deprecated: always returns None. Will be removed in a future release.
	//
	// Deprecated: deprecated
	SizeBytes int64 `json:"size_bytes" api:"nullable"`
	// Figure classes of the region a layout image was cut from, e.g. ['line_chart'] or
	// ['logo']; empty when the region has no figure classification. Null for other
	// images.
	Sublabels []string `json:"sublabels" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Filename     respjson.Field
		Index        respjson.Field
		Bbox         respjson.Field
		Category     respjson.Field
		ContentType  respjson.Field
		Label        respjson.Field
		PresignedURL respjson.Field
		SizeBytes    respjson.Field
		Sublabels    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseImagesContentMetadataImage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseImagesContentMetadataImage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Bounding box for an image on its page.
type ParsingGetCompletionResponseImagesContentMetadataImageBbox struct {
	// Height of the bounding box
	H int64 `json:"h" api:"required"`
	// Width of the bounding box
	W int64 `json:"w" api:"required"`
	// X coordinate of the bounding box
	X int64 `json:"x" api:"required"`
	// Y coordinate of the bounding box
	Y int64 `json:"y" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		H           respjson.Field
		W           respjson.Field
		X           respjson.Field
		Y           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseImagesContentMetadataImageBbox) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseImagesContentMetadataImageBbox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Structured JSON result (if requested)
type ParsingGetCompletionResponseItems struct {
	// List of structured pages or failed page entries
	Pages []ParsingGetCompletionResponseItemsPageUnion `json:"pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pages       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseItems) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseItems) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ParsingGetCompletionResponseItemsPageUnion contains all possible properties and
// values from [ParsingGetCompletionResponseItemsPageStructuredResultPage],
// [ParsingGetCompletionResponseItemsPageFailedStructuredPage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ParsingGetCompletionResponseItemsPageUnion struct {
	// This field is from variant
	// [ParsingGetCompletionResponseItemsPageStructuredResultPage].
	Items []ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion `json:"items"`
	// This field is from variant
	// [ParsingGetCompletionResponseItemsPageStructuredResultPage].
	PageHeight float64 `json:"page_height"`
	PageNumber int64   `json:"page_number"`
	// This field is from variant
	// [ParsingGetCompletionResponseItemsPageStructuredResultPage].
	PageWidth float64 `json:"page_width"`
	Success   bool    `json:"success"`
	// This field is from variant
	// [ParsingGetCompletionResponseItemsPageStructuredResultPage].
	ParseConcerns []ParsingGetCompletionResponseItemsPageStructuredResultPageParseConcern `json:"parse_concerns"`
	// This field is from variant
	// [ParsingGetCompletionResponseItemsPageStructuredResultPage].
	Revisions []ParsingGetCompletionResponseItemsPageStructuredResultPageRevision `json:"revisions"`
	// This field is from variant
	// [ParsingGetCompletionResponseItemsPageFailedStructuredPage].
	Error string `json:"error"`
	JSON  struct {
		Items         respjson.Field
		PageHeight    respjson.Field
		PageNumber    respjson.Field
		PageWidth     respjson.Field
		Success       respjson.Field
		ParseConcerns respjson.Field
		Revisions     respjson.Field
		Error         respjson.Field
		raw           string
	} `json:"-"`
}

func (u ParsingGetCompletionResponseItemsPageUnion) AsStructuredResultPage() (v ParsingGetCompletionResponseItemsPageStructuredResultPage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetCompletionResponseItemsPageUnion) AsFailedStructuredPage() (v ParsingGetCompletionResponseItemsPageFailedStructuredPage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ParsingGetCompletionResponseItemsPageUnion) RawJSON() string { return u.JSON.raw }

func (r *ParsingGetCompletionResponseItemsPageUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Successfully parsed page in structured items output.
type ParsingGetCompletionResponseItemsPageStructuredResultPage struct {
	// List of structured items on the page
	Items []ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion `json:"items" api:"required"`
	// Height of the page in points
	PageHeight float64 `json:"page_height" api:"required"`
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Width of the page in points
	PageWidth float64 `json:"page_width" api:"required"`
	// Success indicator
	Success bool `json:"success" api:"required"`
	// Quality concerns about page content outside any table (e.g.
	// struck_text_not_marked, page_rows_not_in_output); absent when none were found
	ParseConcerns []ParsingGetCompletionResponseItemsPageStructuredResultPageParseConcern `json:"parse_concerns" api:"nullable"`
	// Extracted revisions and comments on the page
	Revisions []ParsingGetCompletionResponseItemsPageStructuredResultPageRevision `json:"revisions" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items         respjson.Field
		PageHeight    respjson.Field
		PageNumber    respjson.Field
		PageWidth     respjson.Field
		Success       respjson.Field
		ParseConcerns respjson.Field
		Revisions     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseItemsPageStructuredResultPage) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseItemsPageStructuredResultPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion contains all
// possible properties and values from [CodeItem], [FooterItem], [HeaderItem],
// [HeadingItem], [ImageItem], [LinkItem], [ListItem], [TableItem], [TextItem].
//
// Use the
// [ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion.AsAny]
// method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion struct {
	Md          string `json:"md"`
	Value       string `json:"value"`
	Bbox        []BBox `json:"bbox"`
	Description string `json:"description"`
	// This field is from variant [CodeItem].
	Language string `json:"language"`
	// Any of "code", "footer", "header", "heading", "image", "link", "list", "table",
	// "text".
	Type string `json:"type"`
	// This field is a union of [[]FooterItemItemUnion], [[]HeaderItemItemUnion],
	// [[]ListItemItemUnion]
	Items ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnionItems `json:"items"`
	// This field is from variant [HeadingItem].
	Level int64 `json:"level"`
	// This field is from variant [ImageItem].
	Caption string `json:"caption"`
	URL     string `json:"url"`
	// This field is from variant [LinkItem].
	Text string `json:"text"`
	// This field is from variant [ListItem].
	Ordered bool `json:"ordered"`
	// This field is from variant [TableItem].
	Csv string `json:"csv"`
	// This field is from variant [TableItem].
	HTML string `json:"html"`
	// This field is from variant [TableItem].
	Rows [][]*TableItemRowUnion `json:"rows"`
	// This field is from variant [TableItem].
	CellStyles []TableItemCellStyle `json:"cell_styles"`
	// This field is from variant [TableItem].
	MergedFromPages []int64 `json:"merged_from_pages"`
	// This field is from variant [TableItem].
	MergedIntoPage int64 `json:"merged_into_page"`
	// This field is from variant [TableItem].
	ParseConcerns []TableItemParseConcern `json:"parse_concerns"`
	JSON          struct {
		Md              respjson.Field
		Value           respjson.Field
		Bbox            respjson.Field
		Description     respjson.Field
		Language        respjson.Field
		Type            respjson.Field
		Items           respjson.Field
		Level           respjson.Field
		Caption         respjson.Field
		URL             respjson.Field
		Text            respjson.Field
		Ordered         respjson.Field
		Csv             respjson.Field
		HTML            respjson.Field
		Rows            respjson.Field
		CellStyles      respjson.Field
		MergedFromPages respjson.Field
		MergedIntoPage  respjson.Field
		ParseConcerns   respjson.Field
		raw             string
	} `json:"-"`
}

// anyParsingGetCompletionResponseItemsPageStructuredResultPageItem is implemented
// by each variant of
// [ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion] to add type
// safety for the return type of
// [ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion.AsAny]
type anyParsingGetCompletionResponseItemsPageStructuredResultPageItem interface {
	implParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion()
}

func (CodeItem) implParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion()    {}
func (FooterItem) implParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion()  {}
func (HeaderItem) implParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion()  {}
func (HeadingItem) implParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion() {}
func (ImageItem) implParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion()   {}
func (LinkItem) implParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion()    {}
func (ListItem) implParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion()    {}
func (TableItem) implParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion()   {}
func (TextItem) implParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion()    {}

// Use the following switch statement to find the correct variant
//
//	switch variant := ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion.AsAny().(type) {
//	case llamacloud.CodeItem:
//	case llamacloud.FooterItem:
//	case llamacloud.HeaderItem:
//	case llamacloud.HeadingItem:
//	case llamacloud.ImageItem:
//	case llamacloud.LinkItem:
//	case llamacloud.ListItem:
//	case llamacloud.TableItem:
//	case llamacloud.TextItem:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion) AsAny() anyParsingGetCompletionResponseItemsPageStructuredResultPageItem {
	switch u.Type {
	case "code":
		return u.AsCode()
	case "footer":
		return u.AsFooter()
	case "header":
		return u.AsHeader()
	case "heading":
		return u.AsHeading()
	case "image":
		return u.AsImage()
	case "link":
		return u.AsLink()
	case "list":
		return u.AsList()
	case "table":
		return u.AsTable()
	case "text":
		return u.AsText()
	}
	return nil
}

func (u ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion) AsCode() (v CodeItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion) AsFooter() (v FooterItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion) AsHeader() (v HeaderItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion) AsHeading() (v HeadingItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion) AsImage() (v ImageItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion) AsLink() (v LinkItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion) AsList() (v ListItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion) AsTable() (v TableItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion) AsText() (v TextItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnionItems is an
// implicit subunion of
// [ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion].
// ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnionItems provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfItems]
type ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnionItems struct {
	// This field will be present if the value is a [[]FooterItemItemUnion] instead of
	// an object.
	OfItems []FooterItemItemUnion `json:",inline"`
	JSON    struct {
		OfItems respjson.Field
		raw     string
	} `json:"-"`
}

func (r *ParsingGetCompletionResponseItemsPageStructuredResultPageItemUnionItems) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ParsingGetCompletionResponseItemsPageStructuredResultPageParseConcern struct {
	// Human-readable details about the concern
	Details string `json:"details" api:"required"`
	// Type of parse concern (e.g. header_value_type_mismatch,
	// inconsistent_row_cell_count)
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Details     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseItemsPageStructuredResultPageParseConcern) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseItemsPageStructuredResultPageParseConcern) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One extracted document revision linked to page content.
type ParsingGetCompletionResponseItemsPageStructuredResultPageRevision struct {
	// Revision or comment content
	Content string `json:"content" api:"required"`
	// Bounding box of the printed revision balloon
	RevisionBbox ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionRevisionBbox `json:"revision_bbox" api:"required"`
	// Best available target text in the page content
	Target string `json:"target" api:"required"`
	// Union bounding box of the target spans
	TargetBbox ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionTargetBbox `json:"target_bbox" api:"required"`
	// Type of revision
	//
	// Any of "comment", "deleted", "formatted", "inserted", "moved_from", "moved_to".
	Type string `json:"type" api:"required"`
	// Revision author, when available
	Author string `json:"author" api:"nullable"`
	// Exclusive end offset in final page markdown
	EndIndex int64 `json:"end_index" api:"nullable"`
	// Inclusive start offset in final page markdown
	StartIndex int64 `json:"start_index" api:"nullable"`
	// Disconnected target spans, when present
	TargetSpans []ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionTargetSpan `json:"target_spans" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content      respjson.Field
		RevisionBbox respjson.Field
		Target       respjson.Field
		TargetBbox   respjson.Field
		Type         respjson.Field
		Author       respjson.Field
		EndIndex     respjson.Field
		StartIndex   respjson.Field
		TargetSpans  respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseItemsPageStructuredResultPageRevision) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseItemsPageStructuredResultPageRevision) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Bounding box of the printed revision balloon
type ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionRevisionBbox struct {
	// Height of the bounding box
	H float64 `json:"h" api:"required"`
	// Width of the bounding box
	W float64 `json:"w" api:"required"`
	// X coordinate of the bounding box
	X float64 `json:"x" api:"required"`
	// Y coordinate of the bounding box
	Y float64 `json:"y" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		H           respjson.Field
		W           respjson.Field
		X           respjson.Field
		Y           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionRevisionBbox) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionRevisionBbox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Union bounding box of the target spans
type ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionTargetBbox struct {
	// Height of the bounding box
	H float64 `json:"h" api:"required"`
	// Width of the bounding box
	W float64 `json:"w" api:"required"`
	// X coordinate of the bounding box
	X float64 `json:"x" api:"required"`
	// Y coordinate of the bounding box
	Y float64 `json:"y" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		H           respjson.Field
		W           respjson.Field
		X           respjson.Field
		Y           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionTargetBbox) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionTargetBbox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One contiguous target span linked to a document revision.
type ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionTargetSpan struct {
	// Text covered by this target span
	Target string `json:"target" api:"required"`
	// Bounding box of this target span
	TargetBbox ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionTargetSpanTargetBbox `json:"target_bbox" api:"required"`
	// Exclusive end offset in final page markdown
	EndIndex int64 `json:"end_index" api:"nullable"`
	// Inclusive start offset in final page markdown
	StartIndex int64 `json:"start_index" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		TargetBbox  respjson.Field
		EndIndex    respjson.Field
		StartIndex  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionTargetSpan) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionTargetSpan) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Bounding box of this target span
type ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionTargetSpanTargetBbox struct {
	// Height of the bounding box
	H float64 `json:"h" api:"required"`
	// Width of the bounding box
	W float64 `json:"w" api:"required"`
	// X coordinate of the bounding box
	X float64 `json:"x" api:"required"`
	// Y coordinate of the bounding box
	Y float64 `json:"y" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		H           respjson.Field
		W           respjson.Field
		X           respjson.Field
		Y           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionTargetSpanTargetBbox) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseItemsPageStructuredResultPageRevisionTargetSpanTargetBbox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ParsingGetCompletionResponseItemsPageFailedStructuredPage struct {
	// Error message describing the failure
	Error string `json:"error" api:"required"`
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Failure indicator
	Success bool `json:"success" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		PageNumber  respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseItemsPageFailedStructuredPage) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseItemsPageFailedStructuredPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Markdown result (if requested)
type ParsingGetCompletionResponseMarkdown struct {
	// List of markdown pages or failed page entries
	Pages []ParsingGetCompletionResponseMarkdownPageUnion `json:"pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pages       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseMarkdown) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseMarkdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ParsingGetCompletionResponseMarkdownPageUnion contains all possible properties
// and values from [ParsingGetCompletionResponseMarkdownPageMarkdownResultPage],
// [ParsingGetCompletionResponseMarkdownPageFailedMarkdownPage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ParsingGetCompletionResponseMarkdownPageUnion struct {
	// This field is from variant
	// [ParsingGetCompletionResponseMarkdownPageMarkdownResultPage].
	Markdown   string `json:"markdown"`
	PageNumber int64  `json:"page_number"`
	Success    bool   `json:"success"`
	// This field is from variant
	// [ParsingGetCompletionResponseMarkdownPageMarkdownResultPage].
	Footer string `json:"footer"`
	// This field is from variant
	// [ParsingGetCompletionResponseMarkdownPageMarkdownResultPage].
	Header string `json:"header"`
	// This field is from variant
	// [ParsingGetCompletionResponseMarkdownPageMarkdownResultPage].
	LineNumbers []ParsingGetCompletionResponseMarkdownPageMarkdownResultPageLineNumber `json:"line_numbers"`
	// This field is from variant
	// [ParsingGetCompletionResponseMarkdownPageFailedMarkdownPage].
	Error string `json:"error"`
	JSON  struct {
		Markdown    respjson.Field
		PageNumber  respjson.Field
		Success     respjson.Field
		Footer      respjson.Field
		Header      respjson.Field
		LineNumbers respjson.Field
		Error       respjson.Field
		raw         string
	} `json:"-"`
}

func (u ParsingGetCompletionResponseMarkdownPageUnion) AsMarkdownResultPage() (v ParsingGetCompletionResponseMarkdownPageMarkdownResultPage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ParsingGetCompletionResponseMarkdownPageUnion) AsFailedMarkdownPage() (v ParsingGetCompletionResponseMarkdownPageFailedMarkdownPage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ParsingGetCompletionResponseMarkdownPageUnion) RawJSON() string { return u.JSON.raw }

func (r *ParsingGetCompletionResponseMarkdownPageUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ParsingGetCompletionResponseMarkdownPageMarkdownResultPage struct {
	// Markdown content of the page
	Markdown string `json:"markdown" api:"required"`
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Success indicator
	Success bool `json:"success" api:"required"`
	// Footer of the page in markdown
	Footer string `json:"footer" api:"nullable"`
	// Header of the page in markdown
	Header string `json:"header" api:"nullable"`
	// Printed line numbers linked to final page markdown
	LineNumbers []ParsingGetCompletionResponseMarkdownPageMarkdownResultPageLineNumber `json:"line_numbers" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Markdown    respjson.Field
		PageNumber  respjson.Field
		Success     respjson.Field
		Footer      respjson.Field
		Header      respjson.Field
		LineNumbers respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseMarkdownPageMarkdownResultPage) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseMarkdownPageMarkdownResultPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Source line number linked to final page markdown.
type ParsingGetCompletionResponseMarkdownPageMarkdownResultPageLineNumber struct {
	// Zero-based exclusive UTF-16 code-unit offset in final page markdown
	EndIndex int64 `json:"end_index" api:"required"`
	// Printed source line number
	LineNumber string `json:"line_number" api:"required"`
	// Zero-based inclusive UTF-16 code-unit offset in final page markdown
	StartIndex int64 `json:"start_index" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndIndex    respjson.Field
		LineNumber  respjson.Field
		StartIndex  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseMarkdownPageMarkdownResultPageLineNumber) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseMarkdownPageMarkdownResultPageLineNumber) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ParsingGetCompletionResponseMarkdownPageFailedMarkdownPage struct {
	// Error message describing the failure
	Error string `json:"error" api:"required"`
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Failure indicator
	Success bool `json:"success" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		PageNumber  respjson.Field
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseMarkdownPageFailedMarkdownPage) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseMarkdownPageFailedMarkdownPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Result containing metadata (page level and general) for the parsed document.
type ParsingGetCompletionResponseMetadata struct {
	// List of page metadata entries
	Pages []ParsingGetCompletionResponseMetadataPage `json:"pages" api:"required"`
	// Document-level metadata information.
	Document ParsingGetCompletionResponseMetadataDocument `json:"document" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pages       respjson.Field
		Document    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseMetadata) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Page-level metadata including confidence scores and presentation-specific data.
type ParsingGetCompletionResponseMetadataPage struct {
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Confidence score for the page parsing (0-1)
	Confidence float64 `json:"confidence" api:"nullable"`
	// Whether cost-optimized parsing was used for the page
	CostOptimized bool `json:"cost_optimized" api:"nullable"`
	// Original orientation angle of the page in degrees
	OriginalOrientationAngle int64 `json:"original_orientation_angle" api:"nullable"`
	// Printed page number as it appears in the document
	PrintedPageNumber string `json:"printed_page_number" api:"nullable"`
	// Section name from presentation slides
	SlideSectionName string `json:"slide_section_name" api:"nullable"`
	// Speaker notes from presentation slides
	SpeakerNotes string `json:"speaker_notes" api:"nullable"`
	// Whether auto mode was triggered for the page
	TriggeredAutoMode bool `json:"triggered_auto_mode" api:"nullable"`
	// Watermark text detected on the page (e.g., 'CONFIDENTIAL'). Only reported on
	// version 2026-09-28 or later of the cost_effective, agentic, and agentic_plus
	// tiers
	Watermark string `json:"watermark" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageNumber               respjson.Field
		Confidence               respjson.Field
		CostOptimized            respjson.Field
		OriginalOrientationAngle respjson.Field
		PrintedPageNumber        respjson.Field
		SlideSectionName         respjson.Field
		SpeakerNotes             respjson.Field
		TriggeredAutoMode        respjson.Field
		Watermark                respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseMetadataPage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseMetadataPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Document-level metadata information.
type ParsingGetCompletionResponseMetadataDocument struct {
	// Mean confidence score across pages scored by the high-effort confidence judge
	// (0-1)
	Confidence float64 `json:"confidence" api:"nullable"`
	// Coverage and worst-page details for document confidence.
	ConfidenceBreakdown ParsingGetCompletionResponseMetadataDocumentConfidenceBreakdown `json:"confidence_breakdown" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Confidence          respjson.Field
		ConfidenceBreakdown respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseMetadataDocument) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseMetadataDocument) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Coverage and worst-page details for document confidence.
type ParsingGetCompletionResponseMetadataDocumentConfidenceBreakdown struct {
	// Lowest confidence score among pages scored by the high-effort confidence judge
	MinPageScore float64 `json:"min_page_score" api:"required"`
	// Number of pages successfully scored by the high-effort confidence judge
	ScoredPages int64 `json:"scored_pages" api:"required"`
	// Total number of pages in the parsed document
	TotalPages int64 `json:"total_pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MinPageScore respjson.Field
		ScoredPages  respjson.Field
		TotalPages   respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseMetadataDocumentConfidenceBreakdown) RawJSON() string {
	return r.JSON.raw
}
func (r *ParsingGetCompletionResponseMetadataDocumentConfidenceBreakdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata about a specific result type stored in S3.
type ParsingGetCompletionResponseResultContentMetadata struct {
	// Size of the result file in bytes
	SizeBytes int64 `json:"size_bytes" api:"required"`
	// Whether the result file exists in S3
	Exists bool `json:"exists"`
	// Presigned URL to download the result file
	PresignedURL string `json:"presigned_url" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SizeBytes    respjson.Field
		Exists       respjson.Field
		PresignedURL respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseResultContentMetadata) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseResultContentMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Plain text result (if requested)
type ParsingGetCompletionResponseText struct {
	// List of text pages
	Pages []ParsingGetCompletionResponseTextPage `json:"pages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Pages       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseText) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseText) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ParsingGetCompletionResponseTextPage struct {
	// Page number of the document
	PageNumber int64 `json:"page_number" api:"required"`
	// Plain text content of the page
	Text string `json:"text" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageNumber  respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingGetCompletionResponseTextPage) RawJSON() string { return r.JSON.raw }
func (r *ParsingGetCompletionResponseTextPage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Versions accepted by the parse API, grouped by tier.
type ParsingListVersionsResponse struct {
	// Versions for the agentic tier
	//
	// Any of "2026-12-15", "2026-12-10", "2026-12-07", "2026-12-01", "2026-11-30",
	// "2026-11-22", "2026-11-09", "2026-11-05", "2026-10-30", "2026-10-16",
	// "2026-10-15", "2026-09-29", "2026-09-28", "2026-09-24", "2026-09-13",
	// "2026-09-09", "2026-09-07", "2026-08-19", "2026-07-24", "2026-07-23",
	// "2026-07-15", "2026-06-18", "2026-06-11", "2026-06-04", "2026-06-01",
	// "2026-05-26", "2026-05-21", "2026-05-20", "2026-05-19", "2026-05-13",
	// "2026-05-11", "2026-05-06", "2026-05-04", "2026-04-27", "2026-04-22",
	// "2026-04-09", "2026-04-06", "2026-04-02", "2026-03-31", "2026-03-30",
	// "2026-03-27", "2026-03-25", "2026-03-23", "2026-03-22", "2026-03-20",
	// "2026-03-11", "2026-03-10", "2026-03-09", "2026-03-03", "2026-03-02",
	// "2026-02-26", "2026-02-24", "2026-01-30", "2026-01-22", "2026-01-21",
	// "2026-01-16", "2026-01-08", "2025-12-31", "2025-12-18", "2025-12-11".
	Agentic []string `json:"agentic" api:"required"`
	// Versions for the agentic_plus tier
	//
	// Any of "2026-12-14", "2026-12-12", "2026-12-11", "2026-11-30", "2026-11-27",
	// "2026-11-26", "2026-11-19", "2026-11-18", "2026-11-17", "2026-11-16",
	// "2026-11-11", "2026-11-10", "2026-11-07", "2026-11-02", "2026-10-28",
	// "2026-10-26", "2026-10-20", "2026-09-28", "2026-09-24", "2026-09-11",
	// "2026-08-19", "2026-07-08", "2026-06-18", "2026-06-11", "2026-06-04",
	// "2026-06-01", "2026-05-26", "2026-05-21", "2026-05-20", "2026-05-19",
	// "2026-05-11", "2026-05-06", "2026-05-04", "2026-05-01", "2026-04-27",
	// "2026-04-19", "2026-04-14", "2026-04-09", "2026-04-02", "2026-03-31",
	// "2026-03-26", "2026-03-25", "2026-03-22", "2026-03-20", "2026-03-17",
	// "2026-03-12", "2026-03-10", "2026-03-09", "2026-03-02", "2026-02-26",
	// "2026-02-24", "2026-01-30", "2026-01-29", "2026-01-24", "2026-01-22",
	// "2026-01-21", "2026-01-16", "2025-12-31", "2025-12-18", "2025-12-11".
	AgenticPlus []string `json:"agentic_plus" api:"required"`
	// Versions for the cost_effective tier
	//
	// Any of "2026-12-15", "2026-12-10", "2026-12-07", "2026-12-01", "2026-11-30",
	// "2026-11-24", "2026-11-22", "2026-11-09", "2026-11-05", "2026-10-30",
	// "2026-09-28", "2026-08-19", "2026-08-11", "2026-08-08", "2026-07-23",
	// "2026-06-26", "2026-06-18", "2026-06-17", "2026-06-11", "2026-06-08",
	// "2026-06-05", "2026-05-28", "2026-04-09", "2026-03-31", "2026-03-27",
	// "2026-03-25".
	CostEffective []string `json:"cost_effective" api:"required"`
	// Versions for the fast tier
	//
	// Any of "2026-11-30", "2026-11-12", "2026-06-15", "2025-12-11".
	Fast []string `json:"fast" api:"required"`
	// Version `latest` currently resolves to, per tier
	Latest ParsingListVersionsResponseLatest `json:"latest" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agentic       respjson.Field
		AgenticPlus   respjson.Field
		CostEffective respjson.Field
		Fast          respjson.Field
		Latest        respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingListVersionsResponse) RawJSON() string { return r.JSON.raw }
func (r *ParsingListVersionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Version `latest` currently resolves to, per tier
type ParsingListVersionsResponseLatest struct {
	// Version `latest` resolves to for the agentic tier
	Agentic string `json:"agentic" api:"required"`
	// Version `latest` resolves to for the agentic_plus tier
	AgenticPlus string `json:"agentic_plus" api:"required"`
	// Version `latest` resolves to for the cost_effective tier
	CostEffective string `json:"cost_effective" api:"required"`
	// Version `latest` resolves to for the fast tier
	Fast string `json:"fast" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agentic       respjson.Field
		AgenticPlus   respjson.Field
		CostEffective respjson.Field
		Fast          respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ParsingListVersionsResponseLatest) RawJSON() string { return r.JSON.raw }
func (r *ParsingListVersionsResponseLatest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ParsingNewParams struct {
	// Parsing tier: 'fast' (rule-based, cheapest), 'cost_effective' (balanced),
	// 'agentic' (AI-powered with custom prompts), or 'agentic_plus' (premium AI with
	// highest accuracy)
	Tier ParsingNewParamsTier `json:"tier,omitzero" api:"required"`
	// Version for the selected tier. Use `latest`, or pin one of that tier's dated
	// versions.
	//
	// Current `latest` by tier:
	//
	// - `fast`: `2026-11-30`
	// - `cost_effective`: `2026-12-15`
	// - `agentic`: `2026-12-15`
	// - `agentic_plus`: `2026-12-14`
	//
	// Full list: `GET /api/v2/parse/versions`.
	Version        ParsingNewParamsVersion `json:"version,omitzero" api:"required"`
	OrganizationID param.Opt[string]       `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string]       `query:"project_id,omitzero" format:"uuid" json:"-"`
	// Identifier for the client/application making the request. Used for analytics and
	// debugging. Example: 'my-app-v2'
	ClientName param.Opt[string] `json:"client_name,omitzero"`
	// ID of a saved parse configuration. When set, `tier` and `version` default to the
	// saved configuration's values — omit them or pass `'configured'`.
	ConfigurationID param.Opt[string] `json:"configuration_id,omitzero"`
	// Bypass result caching and force re-parsing. Use when document content may have
	// changed or you need fresh results
	DisableCache param.Opt[bool] `json:"disable_cache,omitzero"`
	// ID of an existing file in the project to parse. Mutually exclusive with
	// source_url
	FileID param.Opt[string] `json:"file_id,omitzero"`
	// HTTP/HTTPS proxy for fetching source_url. Ignored if using file_id
	HTTPProxy param.Opt[string] `json:"http_proxy,omitzero"`
	// Public URL of the document to parse. Mutually exclusive with file_id
	SourceURL param.Opt[string] `json:"source_url,omitzero"`
	// Options for AI-powered parsing tiers (cost_effective, agentic, agentic_plus).
	//
	// These options customize how the AI processes and interprets document content.
	// Only applicable when using non-fast tiers.
	AgenticOptions ParsingNewParamsAgenticOptions `json:"agentic_options,omitzero"`
	// Options for fast tier parsing (rule-based, no AI).
	//
	// Fast tier uses deterministic algorithms for text extraction without AI
	// enhancement. It's the fastest and most cost-effective option, best suited for
	// simple documents with standard layouts.
	FastOptions ParsingNewParamsFastOptions `json:"fast_options,omitzero"`
	// Arbitrary key/value tags to attach to this job. Returned when retrieving the
	// job. Not searchable. Limits apply to the number of entries and the length of
	// keys and values; oversized metadata is rejected.
	UserMetadata map[string]string `json:"user_metadata,omitzero"`
	// IDs of saved webhook configurations to notify for this job.
	WebhookConfigurationIDs []string `json:"webhook_configuration_ids,omitzero"`
	// Crop boundaries to process only a portion of each page. Values are ratios 0-1
	// from page edges
	CropBox ParsingNewParamsCropBox `json:"crop_box,omitzero"`
	// Format-specific options (HTML, PDF, spreadsheet, presentation). Applied based on
	// detected input file type
	InputOptions ParsingNewParamsInputOptions `json:"input_options,omitzero"`
	// Output formatting options for markdown, text, and extracted images
	OutputOptions ParsingNewParamsOutputOptions `json:"output_options,omitzero"`
	// Page selection: limit total pages or specify exact pages to process
	PageRanges ParsingNewParamsPageRanges `json:"page_ranges,omitzero"`
	// Job execution controls including timeouts and failure thresholds
	ProcessingControl ParsingNewParamsProcessingControl `json:"processing_control,omitzero"`
	// Document processing options including OCR, table extraction, and chart parsing
	ProcessingOptions ParsingNewParamsProcessingOptions `json:"processing_options,omitzero"`
	// Webhook endpoints for job notifications. Maximum 10 total, including
	// webhook_configuration_ids.
	WebhookConfigurations []ParsingNewParamsWebhookConfiguration `json:"webhook_configurations,omitzero"`
	paramObj
}

func (r ParsingNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [ParsingNewParams]'s query parameters as `url.Values`.
func (r ParsingNewParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Parsing tier: 'fast' (rule-based, cheapest), 'cost_effective' (balanced),
// 'agentic' (AI-powered with custom prompts), or 'agentic_plus' (premium AI with
// highest accuracy)
type ParsingNewParamsTier string

const (
	ParsingNewParamsTierFast          ParsingNewParamsTier = "fast"
	ParsingNewParamsTierCostEffective ParsingNewParamsTier = "cost_effective"
	ParsingNewParamsTierAgentic       ParsingNewParamsTier = "agentic"
	ParsingNewParamsTierAgenticPlus   ParsingNewParamsTier = "agentic_plus"
)

// Version for the selected tier. Use `latest`, or pin one of that tier's dated
// versions.
//
// Current `latest` by tier:
//
// - `fast`: `2026-11-30`
// - `cost_effective`: `2026-12-15`
// - `agentic`: `2026-12-15`
// - `agentic_plus`: `2026-12-14`
//
// Full list: `GET /api/v2/parse/versions`.
type ParsingNewParamsVersion string

const (
	ParsingNewParamsVersionLatest     ParsingNewParamsVersion = "latest"
	ParsingNewParamsVersion2026_12_15 ParsingNewParamsVersion = "2026-12-15"
	ParsingNewParamsVersion2026_12_14 ParsingNewParamsVersion = "2026-12-14"
	ParsingNewParamsVersion2026_11_30 ParsingNewParamsVersion = "2026-11-30"
)

// Options for AI-powered parsing tiers (cost_effective, agentic, agentic_plus).
//
// These options customize how the AI processes and interprets document content.
// Only applicable when using non-fast tiers.
type ParsingNewParamsAgenticOptions struct {
	// Custom instructions for the AI parser. Use to guide extraction behavior, specify
	// output formatting, or provide domain-specific context. Example: 'Extract
	// financial tables with currency symbols. Format dates as YYYY-MM-DD.'
	CustomPrompt param.Opt[string] `json:"custom_prompt,omitzero"`
	paramObj
}

func (r ParsingNewParamsAgenticOptions) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsAgenticOptions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsAgenticOptions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Crop boundaries to process only a portion of each page. Values are ratios 0-1
// from page edges
type ParsingNewParamsCropBox struct {
	// Bottom boundary as ratio (0-1). 0=top edge, 1=bottom edge. Content below this
	// line is excluded
	Bottom param.Opt[float64] `json:"bottom,omitzero"`
	// Left boundary as ratio (0-1). 0=left edge, 1=right edge. Content left of this
	// line is excluded
	Left param.Opt[float64] `json:"left,omitzero"`
	// Right boundary as ratio (0-1). 0=left edge, 1=right edge. Content right of this
	// line is excluded
	Right param.Opt[float64] `json:"right,omitzero"`
	// Top boundary as ratio (0-1). 0=top edge, 1=bottom edge. Content above this line
	// is excluded
	Top param.Opt[float64] `json:"top,omitzero"`
	paramObj
}

func (r ParsingNewParamsCropBox) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsCropBox
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsCropBox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Options for fast tier parsing (rule-based, no AI).
//
// Fast tier uses deterministic algorithms for text extraction without AI
// enhancement. It's the fastest and most cost-effective option, best suited for
// simple documents with standard layouts.
type ParsingNewParamsFastOptions struct {
	// Keep curly quotes, dashes and minus signs from the PDF text layer instead of
	// ASCII forms.
	PreserveTypographicPunctuation param.Opt[bool] `json:"preserve_typographic_punctuation,omitzero"`
	paramObj
}

func (r ParsingNewParamsFastOptions) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsFastOptions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsFastOptions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Format-specific options (HTML, PDF, spreadsheet, presentation). Applied based on
// detected input file type
type ParsingNewParamsInputOptions struct {
	// HTML/web page parsing options (applies to .html, .htm files)
	HTML ParsingNewParamsInputOptionsHTML `json:"html,omitzero"`
	// Image parsing options (applies to .jpg, .jpeg, .png, .webp files)
	Image ParsingNewParamsInputOptionsImage `json:"image,omitzero"`
	// PDF-specific parsing options (applies to .pdf files)
	Pdf any `json:"pdf,omitzero"`
	// Presentation parsing options (applies to .pptx, .ppt, .odp, .key files)
	Presentation ParsingNewParamsInputOptionsPresentation `json:"presentation,omitzero"`
	// Spreadsheet parsing options (applies to .xlsx, .xls, .csv, .ods files)
	Spreadsheet ParsingNewParamsInputOptionsSpreadsheet `json:"spreadsheet,omitzero"`
	paramObj
}

func (r ParsingNewParamsInputOptions) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsInputOptions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsInputOptions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// HTML/web page parsing options (applies to .html, .htm files)
type ParsingNewParamsInputOptionsHTML struct {
	// Force all HTML elements to be visible by overriding CSS display/visibility
	// properties. Useful for parsing pages with hidden content or collapsed sections
	MakeAllElementsVisible param.Opt[bool] `json:"make_all_elements_visible,omitzero"`
	// Remove fixed-position elements (headers, footers, floating buttons) that appear
	// on every page render
	RemoveFixedElements param.Opt[bool] `json:"remove_fixed_elements,omitzero"`
	// Remove navigation elements (nav bars, sidebars, menus) to focus on main content
	RemoveNavigationElements param.Opt[bool] `json:"remove_navigation_elements,omitzero"`
	paramObj
}

func (r ParsingNewParamsInputOptionsHTML) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsInputOptionsHTML
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsInputOptionsHTML) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Image parsing options (applies to .jpg, .jpeg, .png, .webp files)
type ParsingNewParamsInputOptionsImage struct {
	// Detect documents photographed with a camera (e.g. phone scans of receipts or
	// forms), then crop, perspective-correct, and flatten uneven lighting and shadows
	// before parsing. Supports JPEG, PNG, WebP, and HEIC/HEIF inputs. Improves results
	// when the document is tilted or surrounded by background. Images that already
	// look like clean scans are left untouched
	CameraPhotoCorrection param.Opt[bool] `json:"camera_photo_correction,omitzero"`
	// Flatten curled, tilted or small photo and scan pages before parsing
	// (`cost_effective` and `agentic` only)
	PageDewarp param.Opt[bool] `json:"page_dewarp,omitzero"`
	paramObj
}

func (r ParsingNewParamsInputOptionsImage) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsInputOptionsImage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsInputOptionsImage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Presentation parsing options (applies to .pptx, .ppt, .odp, .key files)
type ParsingNewParamsInputOptionsPresentation struct {
	// Include hidden PPTX slides in the output. Omitted or false skips hidden slides.
	IncludeHiddenSlides param.Opt[bool] `json:"include_hidden_slides,omitzero"`
	// Extract content positioned outside the visible slide area. Some presentations
	// have hidden notes or content that extends beyond slide boundaries
	OutOfBoundsContent param.Opt[bool] `json:"out_of_bounds_content,omitzero"`
	// Skip extraction of embedded chart data tables. When true, only the visual
	// representation of charts is captured, not the underlying data
	SkipEmbeddedData param.Opt[bool] `json:"skip_embedded_data,omitzero"`
	paramObj
}

func (r ParsingNewParamsInputOptionsPresentation) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsInputOptionsPresentation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsInputOptionsPresentation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Spreadsheet parsing options (applies to .xlsx, .xls, .csv, .ods files)
type ParsingNewParamsInputOptionsSpreadsheet struct {
	// Detect and extract multiple tables within a single sheet. Useful when
	// spreadsheets contain several data regions separated by blank rows/columns
	DetectSubTablesInSheets param.Opt[bool] `json:"detect_sub_tables_in_sheets,omitzero"`
	// Keep cell styling from .xlsx, .xlsm and .xls sheets. Bold, italic, strikethrough
	// and underline are marked in table cells: &lt;b&gt;, &lt;i&gt;, &lt;s&gt;,
	// &lt;u&gt; in HTML tables, which also carry text and background colors as the
	// cell's style, and \*_, _, ~~, &lt;u&gt; in Markdown tables. Every styled cell is
	// also listed on table items as cell_styles
	ExtractCellStyles param.Opt[bool] `json:"extract_cell_styles,omitzero"`
	// Compute formula results instead of extracting formula text. Use when you need
	// calculated values rather than formula definitions
	ForceFormulaComputationInSheets param.Opt[bool] `json:"force_formula_computation_in_sheets,omitzero"`
	// Parse hidden sheets in addition to visible ones. By default, hidden sheets are
	// skipped
	IncludeHiddenSheets param.Opt[bool] `json:"include_hidden_sheets,omitzero"`
	paramObj
}

func (r ParsingNewParamsInputOptionsSpreadsheet) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsInputOptionsSpreadsheet
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsInputOptionsSpreadsheet) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Output formatting options for markdown, text, and extracted images
type ParsingNewParamsOutputOptions struct {
	// Extract the printed page number as it appears in the document (e.g., 'Page 5 of
	// 10', 'v', 'A-3'). Useful for referencing original page numbers
	ExtractPrintedPageNumber param.Opt[bool] `json:"extract_printed_page_number,omitzero"`
	// Most rows in one table of a sheet, its repeated header row included. A longer
	// sheet comes back split across consecutive pages, each starting with the sheet's
	// first row as its header. Applies to spreadsheet inputs (CSV, TSV, XLSX)
	MaxRowsPerTable param.Opt[int64] `json:"max_rows_per_table,omitzero"`
	// Save a PDF copy of the parsed document, retrievable via
	// `expand=output_pdf_content_metadata`. Not produced for spreadsheet, plain-text,
	// or audio inputs
	SaveOutputPdf param.Opt[bool] `json:"save_output_pdf,omitzero"`
	// Image categories to save: 'screenshot' (full page renders), 'embedded' (images
	// found within the document), 'layout' (cropped figures and diagrams). Defaults to
	// saving 'layout' when the output links to cropped images; pass [] to save none
	//
	// Any of "embedded", "layout", "screenshot".
	ImagesToSave []string `json:"images_to_save,omitzero"`
	// What to do with watermark text stamped across the page (e.g., 'CONFIDENTIAL',
	// 'DRAFT'): 'move_to_end' (default) keeps it as the last block of the page's
	// markdown, 'move_to_start' as the first block, and 'remove' drops it. The text
	// output follows the same choice where the watermark is a line of its own in the
	// PDF text layer. In every mode the detected text is reported in the page's
	// `watermark` metadata. Requires version 2026-09-28 or later on the
	// cost_effective, agentic, and agentic_plus tiers; ignored otherwise
	//
	// Any of "move_to_end", "move_to_start", "remove".
	WatermarkHandling string `json:"watermark_handling,omitzero"`
	// Optional additional output artifacts to save alongside the primary parse output.
	// Each value opts in to generating and persisting one extra file; the empty list
	// (default) saves none. The three accepted values are: 'stripped_md' — per-page
	// markdown stripped of formatting (links, bold/italic, images, HTML), saved as
	// JSON for full-text-search indexing; fetch via
	// `expand=stripped_markdown_content_metadata`. 'concatenated_stripped_txt' — all
	// stripped pages concatenated into a single plain-text file with `\n\n---\n\n`
	// between pages, useful for feeding the document into search or embedding
	// pipelines as one blob; fetch via
	// `expand=concatenated_stripped_markdown_content_metadata`. 'word_bbox' — raw
	// word-level bounding boxes (one JSON object per word, with page number and
	// x/y/w/h coordinates) saved as JSONL, useful for highlighting or grounding
	// extracted answers back to the source document; fetch via
	// `expand=raw_words_content_metadata`.
	AdditionalOutputs []string `json:"additional_outputs,omitzero"`
	// Bounding-box granularity levels to compute for the parse. 'word' computes one
	// bounding box per detected word; 'line' computes one per text line; 'cell'
	// computes one per table cell; 'char' adds one box per character inside each
	// grounded word (`chars` on each word), available on the `agentic_plus` tier only.
	// Multiple levels can be requested. Empty list (default) disables granular bboxes
	// — only item-level layout boxes are returned on the result. When set, the
	// computed boxes are not inlined on the result items; they are written to a
	// separate `grounded_items` sidecar (JSONL, one row per page) and exposed as
	// `result_content_metadata.grounded_items` (a presigned download URL) on the parse
	// result. Each row matches the `GroundedJsonItem` shape.
	//
	// Any of "cell", "char", "line", "word".
	GranularBboxes []string `json:"granular_bboxes,omitzero"`
	// Markdown formatting options including table styles and link annotations
	Markdown ParsingNewParamsOutputOptionsMarkdown `json:"markdown,omitzero"`
	// Spatial text output options for preserving document layout structure
	SpatialText ParsingNewParamsOutputOptionsSpatialText `json:"spatial_text,omitzero"`
	// Options for exporting tables as XLSX spreadsheets
	TablesAsSpreadsheet ParsingNewParamsOutputOptionsTablesAsSpreadsheet `json:"tables_as_spreadsheet,omitzero"`
	paramObj
}

func (r ParsingNewParamsOutputOptions) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsOutputOptions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsOutputOptions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ParsingNewParamsOutputOptions](
		"watermark_handling", "move_to_end", "move_to_start", "remove",
	)
}

// Markdown formatting options including table styles and link annotations
type ParsingNewParamsOutputOptionsMarkdown struct {
	// Detect printed gutter line numbers and return their Markdown offsets
	AnnotateLineNumbers param.Opt[bool] `json:"annotate_line_numbers,omitzero"`
	// Add link annotations to markdown output in the format [text](url). When false,
	// only the link text is included
	AnnotateLinks param.Opt[bool] `json:"annotate_links,omitzero"`
	// Extract Word-style revisions and comments into structured page output
	AnnotateRevisions param.Opt[bool] `json:"annotate_revisions,omitzero"`
	// Show each chart as a Markdown image of its `layout` crop, with its description
	// as alt text
	ChartsAsImages param.Opt[bool] `json:"charts_as_images,omitzero"`
	// Show transcribed diagrams as Markdown images with their descriptions as alt text
	DiagramsAsImages param.Opt[bool] `json:"diagrams_as_images,omitzero"`
	// Include Markdown image tags that reference the saved image files. The files are
	// saved as `layout` images; get their download URLs with
	// `expand=images_content_metadata`
	InlineImages param.Opt[bool] `json:"inline_images,omitzero"`
	// Table formatting options including markdown vs HTML format and merging behavior
	Tables ParsingNewParamsOutputOptionsMarkdownTables `json:"tables,omitzero"`
	paramObj
}

func (r ParsingNewParamsOutputOptionsMarkdown) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsOutputOptionsMarkdown
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsOutputOptionsMarkdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Table formatting options including markdown vs HTML format and merging behavior
type ParsingNewParamsOutputOptionsMarkdownTables struct {
	// Remove extra whitespace padding in markdown table cells for more compact output
	CompactMarkdownTables param.Opt[bool] `json:"compact_markdown_tables,omitzero"`
	// Separator string for multiline cell content in markdown tables. Example:
	// '&lt;br&gt;' to preserve line breaks, ' ' to join with spaces
	MarkdownTableMultilineSeparator param.Opt[string] `json:"markdown_table_multiline_separator,omitzero"`
	// Automatically merge tables that span multiple pages into a single table. The
	// merged table appears on the first page with merged_from_pages metadata
	MergeContinuedTables param.Opt[bool] `json:"merge_continued_tables,omitzero"`
	// Output tables as markdown pipe tables instead of HTML &lt;table&gt; tags.
	// Markdown tables are simpler but cannot represent complex structures like merged
	// cells. On the `fast` tier and for uploaded Markdown files, tables can be pipe
	// tables even when this is `false` or unset. Ignored when `tables_as_spreadsheet`
	// is enabled
	OutputTablesAsMarkdown param.Opt[bool] `json:"output_tables_as_markdown,omitzero"`
	paramObj
}

func (r ParsingNewParamsOutputOptionsMarkdownTables) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsOutputOptionsMarkdownTables
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsOutputOptionsMarkdownTables) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Spatial text output options for preserving document layout structure
type ParsingNewParamsOutputOptionsSpatialText struct {
	// Keep multi-column layouts intact instead of linearizing columns into sequential
	// text. Automatically enabled for non-fast tiers
	DoNotUnrollColumns param.Opt[bool] `json:"do_not_unroll_columns,omitzero"`
	// Maintain consistent text column alignment across page boundaries. Automatically
	// enabled for document-level parsing modes
	PreserveLayoutAlignmentAcrossPages param.Opt[bool] `json:"preserve_layout_alignment_across_pages,omitzero"`
	// Include text below the normal size threshold. Useful for footnotes, watermarks,
	// or fine print that might otherwise be filtered out
	PreserveVerySmallText param.Opt[bool] `json:"preserve_very_small_text,omitzero"`
	paramObj
}

func (r ParsingNewParamsOutputOptionsSpatialText) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsOutputOptionsSpatialText
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsOutputOptionsSpatialText) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Options for exporting tables as XLSX spreadsheets
type ParsingNewParamsOutputOptionsTablesAsSpreadsheet struct {
	// Whether this option is enabled
	Enable param.Opt[bool] `json:"enable,omitzero"`
	// Automatically generate descriptive sheet names from table context (headers,
	// surrounding text) instead of using generic names like 'Table_1'
	GuessSheetName param.Opt[bool] `json:"guess_sheet_name,omitzero"`
	paramObj
}

func (r ParsingNewParamsOutputOptionsTablesAsSpreadsheet) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsOutputOptionsTablesAsSpreadsheet
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsOutputOptionsTablesAsSpreadsheet) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Page selection: limit total pages or specify exact pages to process
type ParsingNewParamsPageRanges struct {
	// Maximum number of pages to process. Pages are processed in order starting from
	// page 1. If both max_pages and target_pages are set, target_pages takes
	// precedence
	MaxPages param.Opt[int64] `json:"max_pages,omitzero"`
	// Comma-separated list of specific pages to process using 1-based indexing.
	// Supports individual pages and ranges. Examples: '1,3,5' (pages 1, 3, 5), '1-5'
	// (pages 1 through 5 inclusive), '1,3,5-8,10' (pages 1, 3, 5-8, and 10). Pages are
	// sorted and deduplicated automatically. Duplicate pages cause an error
	TargetPages param.Opt[string] `json:"target_pages,omitzero"`
	paramObj
}

func (r ParsingNewParamsPageRanges) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsPageRanges
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsPageRanges) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Job execution controls including timeouts and failure thresholds
type ParsingNewParamsProcessingControl struct {
	// Quality thresholds that determine when a job should fail vs complete with
	// partial results
	JobFailureConditions ParsingNewParamsProcessingControlJobFailureConditions `json:"job_failure_conditions,omitzero"`
	// Timeout settings for job execution. Increase for large or complex documents
	Timeouts ParsingNewParamsProcessingControlTimeouts `json:"timeouts,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingControl) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingControl
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingControl) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Quality thresholds that determine when a job should fail vs complete with
// partial results
type ParsingNewParamsProcessingControlJobFailureConditions struct {
	// Maximum ratio of pages allowed to fail before the job fails (0-1). Example: 0.1
	// means job fails if more than 10% of pages fail. Default is 0.05 (5%)
	AllowedPageFailureRatio param.Opt[float64] `json:"allowed_page_failure_ratio,omitzero"`
	// Fail the job if a problematic font is detected that may cause incorrect text
	// extraction. Buggy fonts can produce garbled or missing characters
	FailOnBuggyFont param.Opt[bool] `json:"fail_on_buggy_font,omitzero"`
	// Fail the entire job if any embedded image cannot be extracted. By default, image
	// extraction errors are logged but don't fail the job
	FailOnImageExtractionError param.Opt[bool] `json:"fail_on_image_extraction_error,omitzero"`
	// Fail the entire job if OCR fails on any image. By default, OCR errors result in
	// empty text for that image
	FailOnImageOcrError param.Opt[bool] `json:"fail_on_image_ocr_error,omitzero"`
	// Fail the entire job if markdown cannot be reconstructed for any page. By
	// default, failed pages use fallback text extraction
	FailOnMarkdownReconstructionError param.Opt[bool] `json:"fail_on_markdown_reconstruction_error,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingControlJobFailureConditions) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingControlJobFailureConditions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingControlJobFailureConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Timeout settings for job execution. Increase for large or complex documents
type ParsingNewParamsProcessingControlTimeouts struct {
	// Base timeout for the job in seconds (max 7200 = 2 hours). This is the minimum
	// time allowed regardless of document size. A value below 120 is treated as 120
	BaseInSeconds param.Opt[int64] `json:"base_in_seconds,omitzero"`
	// Additional timeout per page in seconds (max 300 = 5 minutes). Total timeout =
	// base + (this value × page count). Applies only when base_in_seconds is set
	ExtraTimePerPageInSeconds param.Opt[int64] `json:"extra_time_per_page_in_seconds,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingControlTimeouts) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingControlTimeouts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingControlTimeouts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Document processing options including OCR, table extraction, and chart parsing
type ParsingNewParamsProcessingOptions struct {
	// Use aggressive heuristics to detect table boundaries, even without visible
	// borders. Useful for documents with borderless or complex tables
	AggressiveTableExtraction param.Opt[bool] `json:"aggressive_table_extraction,omitzero"`
	// Disable automatic heuristics including outlined table extraction and adaptive
	// long table handling. Use when heuristics produce incorrect results
	DisableHeuristics param.Opt[bool] `json:"disable_heuristics,omitzero"`
	// Conditional processing rules that apply different parsing options based on page
	// content, document structure, or filename patterns. Each entry defines trigger
	// conditions and the parsing configuration to apply when triggered
	AutoModeConfiguration []ParsingNewParamsProcessingOptionsAutoModeConfiguration `json:"auto_mode_configuration,omitzero"`
	// Confidence scoring effort. Omit for standard scoring. 'high': more accurate
	// assessment of the parsing quality of every page, plus a document-level score in
	// the result metadata; costs an additional 5 credits per page
	//
	// Any of "high".
	ConfidenceScoreEffort string `json:"confidence_score_effort,omitzero"`
	// Cost optimizer configuration for reducing parsing costs on simpler pages.
	//
	// When enabled, the parser analyzes each page and routes simpler pages to faster,
	// cheaper processing while preserving quality for complex pages. Only works with
	// 'agentic' or 'agentic_plus' tiers.
	CostOptimizer ParsingNewParamsProcessingOptionsCostOptimizer `json:"cost_optimizer,omitzero"`
	// Beta: set to 'enrich' to run an additional AI form-analysis pass on pages
	// detected as forms, producing a structured tree of the form's sections, fields,
	// and fillable grids. Retrieve the result with expand=forms. 'default' (the
	// default) applies standard parsing with no extra pass. Not available on the fast
	// tier
	//
	// Any of "default", "enrich".
	Forms string `json:"forms,omitzero"`
	// Enable AI-powered chart analysis. Modes: 'efficient' (fast, lower cost),
	// 'agentic' (balanced), 'agentic_plus' (highest accuracy). Automatically enables
	// extract_layout and precise_bounding_box when set
	//
	// Any of "agentic", "agentic_plus", "efficient".
	SpecializedChartParsing string `json:"specialized_chart_parsing,omitzero"`
	// Options for ignoring specific text types (diagonal, hidden, text in images)
	Ignore ParsingNewParamsProcessingOptionsIgnore `json:"ignore,omitzero"`
	// OCR configuration including language detection settings
	OcrParameters ParsingNewParamsProcessingOptionsOcrParameters `json:"ocr_parameters,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingOptions) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingOptions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingOptions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ParsingNewParamsProcessingOptions](
		"confidence_score_effort", "high",
	)
	apijson.RegisterFieldValidator[ParsingNewParamsProcessingOptions](
		"forms", "default", "enrich",
	)
	apijson.RegisterFieldValidator[ParsingNewParamsProcessingOptions](
		"specialized_chart_parsing", "agentic", "agentic_plus", "efficient",
	)
}

// A single auto mode rule with trigger conditions and parsing configuration.
//
// Auto mode allows conditional parsing where different configurations are applied
// based on page content, structure, or filename. When triggers match, the
// parsing_conf overrides default settings for that page.
//
// The property ParsingConf is required.
type ParsingNewParamsProcessingOptionsAutoModeConfiguration struct {
	// Parsing configuration to apply when trigger conditions are met
	ParsingConf ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConf `json:"parsing_conf,omitzero" api:"required"`
	// Match every page when the document has more than N pages
	DocumentLongerThanNPages param.Opt[int64] `json:"document_longer_than_n_pages,omitzero"`
	// Match every page when the document has fewer than N pages
	DocumentShorterThanNPages param.Opt[int64] `json:"document_shorter_than_n_pages,omitzero"`
	// Single glob pattern to match against filename
	FilenameMatchGlob param.Opt[string] `json:"filename_match_glob,omitzero"`
	// Regex pattern to match against filename
	FilenameRegexp param.Opt[string] `json:"filename_regexp,omitzero"`
	// Regex mode flags (e.g., 'i' for case-insensitive)
	FilenameRegexpMode param.Opt[string] `json:"filename_regexp_mode,omitzero"`
	// Trigger if page contains a full-page image (scanned page detection)
	FullPageImageInPage param.Opt[bool] `json:"full_page_image_in_page,omitzero"`
	// Trigger if page contains non-screenshot images
	ImageInPage param.Opt[bool] `json:"image_in_page,omitzero"`
	// Trigger if page contains this layout element type
	LayoutElementInPage param.Opt[string] `json:"layout_element_in_page,omitzero"`
	// Trigger on pages with markdown extraction errors
	PageMdError param.Opt[bool] `json:"page_md_error,omitzero"`
	// Regex pattern to match in page content
	RegexpInPage param.Opt[string] `json:"regexp_in_page,omitzero"`
	// Regex mode flags for regexp_in_page
	RegexpInPageMode param.Opt[string] `json:"regexp_in_page_mode,omitzero"`
	// Trigger if page contains a table
	TableInPage param.Opt[bool] `json:"table_in_page,omitzero"`
	// Trigger if page text/markdown contains this string
	TextInPage param.Opt[string] `json:"text_in_page,omitzero"`
	// How to combine multiple trigger conditions: 'and' (all conditions must match,
	// this is the default) or 'or' (any single condition can trigger)
	TriggerMode param.Opt[string] `json:"trigger_mode,omitzero"`
	// List of glob patterns to match against filename
	FilenameMatchGlobList []string `json:"filename_match_glob_list,omitzero"`
	// Threshold for full page image detection (0.0-1.0, default 0.8)
	FullPageImageInPageThreshold ParsingNewParamsProcessingOptionsAutoModeConfigurationFullPageImageInPageThresholdUnion `json:"full_page_image_in_page_threshold,omitzero"`
	// Confidence threshold for layout element detection
	LayoutElementInPageConfidenceThreshold ParsingNewParamsProcessingOptionsAutoModeConfigurationLayoutElementInPageConfidenceThresholdUnion `json:"layout_element_in_page_confidence_threshold,omitzero"`
	// Minimum page complexity that sends a page to the escalation tier. Lower levels
	// escalate more pages: low escalates the most, high only the most complex pages.
	//
	// Any of "high", "low", "medium".
	MinComplexity string `json:"min_complexity,omitzero"`
	// Trigger if page has more than N charts
	PageContainsAtLeastNCharts ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNChartsUnion `json:"page_contains_at_least_n_charts,omitzero"`
	// Trigger if page has more than N images
	PageContainsAtLeastNImages ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNImagesUnion `json:"page_contains_at_least_n_images,omitzero"`
	// Trigger if page has more than N layout elements
	PageContainsAtLeastNLayoutElements ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNLayoutElementsUnion `json:"page_contains_at_least_n_layout_elements,omitzero"`
	// Trigger if page has more than N lines
	PageContainsAtLeastNLines ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNLinesUnion `json:"page_contains_at_least_n_lines,omitzero"`
	// Trigger if page has more than N links
	PageContainsAtLeastNLinks ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNLinksUnion `json:"page_contains_at_least_n_links,omitzero"`
	// Trigger if page has more than N numeric words
	PageContainsAtLeastNNumbers ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNNumbersUnion `json:"page_contains_at_least_n_numbers,omitzero"`
	// Trigger if page has more than N% numeric words
	PageContainsAtLeastNPercentNumbers ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNPercentNumbersUnion `json:"page_contains_at_least_n_percent_numbers,omitzero"`
	// Trigger if page has more than N tables
	PageContainsAtLeastNTables ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNTablesUnion `json:"page_contains_at_least_n_tables,omitzero"`
	// Trigger if page has more than N words
	PageContainsAtLeastNWords ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNWordsUnion `json:"page_contains_at_least_n_words,omitzero"`
	// Trigger if page has fewer than N charts
	PageContainsAtMostNCharts ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNChartsUnion `json:"page_contains_at_most_n_charts,omitzero"`
	// Trigger if page has fewer than N images
	PageContainsAtMostNImages ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNImagesUnion `json:"page_contains_at_most_n_images,omitzero"`
	// Trigger if page has fewer than N layout elements
	PageContainsAtMostNLayoutElements ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNLayoutElementsUnion `json:"page_contains_at_most_n_layout_elements,omitzero"`
	// Trigger if page has fewer than N lines
	PageContainsAtMostNLines ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNLinesUnion `json:"page_contains_at_most_n_lines,omitzero"`
	// Trigger if page has fewer than N links
	PageContainsAtMostNLinks ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNLinksUnion `json:"page_contains_at_most_n_links,omitzero"`
	// Trigger if page has fewer than N numeric words
	PageContainsAtMostNNumbers ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNNumbersUnion `json:"page_contains_at_most_n_numbers,omitzero"`
	// Trigger if page has fewer than N% numeric words
	PageContainsAtMostNPercentNumbers ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNPercentNumbersUnion `json:"page_contains_at_most_n_percent_numbers,omitzero"`
	// Trigger if page has fewer than N tables
	PageContainsAtMostNTables ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNTablesUnion `json:"page_contains_at_most_n_tables,omitzero"`
	// Trigger if page has fewer than N words
	PageContainsAtMostNWords ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNWordsUnion `json:"page_contains_at_most_n_words,omitzero"`
	// Trigger if page has more than N characters
	PageLongerThanNChars ParsingNewParamsProcessingOptionsAutoModeConfigurationPageLongerThanNCharsUnion `json:"page_longer_than_n_chars,omitzero"`
	// Trigger if page has fewer than N characters
	PageShorterThanNChars ParsingNewParamsProcessingOptionsAutoModeConfigurationPageShorterThanNCharsUnion `json:"page_shorter_than_n_chars,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingOptionsAutoModeConfiguration) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingOptionsAutoModeConfiguration
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingOptionsAutoModeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ParsingNewParamsProcessingOptionsAutoModeConfiguration](
		"min_complexity", "high", "low", "medium",
	)
}

// Parsing configuration to apply when trigger conditions are met
type ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConf struct {
	// Whether to use adaptive long table handling
	AdaptiveLongTable param.Opt[bool] `json:"adaptive_long_table,omitzero"`
	// Whether to use aggressive table extraction
	AggressiveTableExtraction param.Opt[bool] `json:"aggressive_table_extraction,omitzero"`
	// Custom AI instructions for matched pages. Overrides the base custom_prompt
	CustomPrompt param.Opt[string] `json:"custom_prompt,omitzero"`
	// Whether to extract layout information
	ExtractLayout param.Opt[bool] `json:"extract_layout,omitzero"`
	// Whether to use high resolution OCR
	HighResOcr param.Opt[bool] `json:"high_res_ocr,omitzero"`
	// Primary language of the document
	Language param.Opt[string] `json:"language,omitzero"`
	// Whether to use outlined table extraction
	OutlinedTableExtraction param.Opt[bool] `json:"outlined_table_extraction,omitzero"`
	// Crop box options for auto mode parsing configuration.
	CropBox ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfCropBox `json:"crop_box,omitzero"`
	// Ignore options for auto mode parsing configuration.
	Ignore ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfIgnore `json:"ignore,omitzero"`
	// Presentation-specific options for auto mode parsing configuration.
	Presentation ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfPresentation `json:"presentation,omitzero"`
	// Spatial text options for auto mode parsing configuration.
	SpatialText ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfSpatialText `json:"spatial_text,omitzero"`
	// Enable specialized chart parsing with the specified mode
	//
	// Any of "agentic", "agentic_plus", "efficient".
	SpecializedChartParsing string `json:"specialized_chart_parsing,omitzero"`
	// Override the parsing tier for matched pages. Must be paired with version
	//
	// Any of "agentic", "agentic_plus", "cost_effective", "fast".
	Tier string `json:"tier,omitzero"`
	// Version for the override tier. Required when `tier` is set. Use `latest`, or pin
	// one of that tier's dated versions.
	//
	// Current `latest` by tier:
	//
	// - `fast`: `2026-11-30`
	// - `cost_effective`: `2026-12-15`
	// - `agentic`: `2026-12-15`
	// - `agentic_plus`: `2026-12-14`
	//
	// Full list: `GET /api/v2/parse/versions`.
	Version string `json:"version,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConf) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConf
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConf) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConf](
		"specialized_chart_parsing", "agentic", "agentic_plus", "efficient",
	)
	apijson.RegisterFieldValidator[ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConf](
		"tier", "agentic", "agentic_plus", "cost_effective", "fast",
	)
}

// Crop box options for auto mode parsing configuration.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfCropBox struct {
	// Bottom boundary of crop box as ratio (0-1)
	Bottom param.Opt[float64] `json:"bottom,omitzero"`
	// Left boundary of crop box as ratio (0-1)
	Left param.Opt[float64] `json:"left,omitzero"`
	// Right boundary of crop box as ratio (0-1)
	Right param.Opt[float64] `json:"right,omitzero"`
	// Top boundary of crop box as ratio (0-1)
	Top param.Opt[float64] `json:"top,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfCropBox) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfCropBox
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfCropBox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Ignore options for auto mode parsing configuration.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfIgnore struct {
	// Whether to ignore diagonal text in the document
	IgnoreDiagonalText param.Opt[bool] `json:"ignore_diagonal_text,omitzero"`
	// Whether to ignore hidden text in the document
	IgnoreHiddenText param.Opt[bool] `json:"ignore_hidden_text,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfIgnore) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfIgnore
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfIgnore) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Presentation-specific options for auto mode parsing configuration.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfPresentation struct {
	// Extract out of bounds content in presentation slides
	OutOfBoundsContent param.Opt[bool] `json:"out_of_bounds_content,omitzero"`
	// Skip extraction of embedded data for charts in presentation slides
	SkipEmbeddedData param.Opt[bool] `json:"skip_embedded_data,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfPresentation) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfPresentation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfPresentation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Spatial text options for auto mode parsing configuration.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfSpatialText struct {
	// Keep column structure intact without unrolling
	DoNotUnrollColumns param.Opt[bool] `json:"do_not_unroll_columns,omitzero"`
	// Preserve text alignment across page boundaries
	PreserveLayoutAlignmentAcrossPages param.Opt[bool] `json:"preserve_layout_alignment_across_pages,omitzero"`
	// Include very small text in spatial output
	PreserveVerySmallText param.Opt[bool] `json:"preserve_very_small_text,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfSpatialText) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfSpatialText
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingOptionsAutoModeConfigurationParsingConfSpatialText) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationFullPageImageInPageThresholdUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationFullPageImageInPageThresholdUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationFullPageImageInPageThresholdUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationLayoutElementInPageConfidenceThresholdUnion struct {
	OfFloat  param.Opt[float64] `json:",omitzero,inline"`
	OfString param.Opt[string]  `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationLayoutElementInPageConfidenceThresholdUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfFloat, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationLayoutElementInPageConfidenceThresholdUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNChartsUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNChartsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNChartsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNImagesUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNImagesUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNImagesUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNLayoutElementsUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNLayoutElementsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNLayoutElementsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNLinesUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNLinesUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNLinesUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNLinksUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNLinksUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNLinksUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNNumbersUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNNumbersUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNNumbersUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNPercentNumbersUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNPercentNumbersUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNPercentNumbersUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNTablesUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNTablesUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNTablesUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNWordsUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNWordsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtLeastNWordsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNChartsUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNChartsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNChartsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNImagesUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNImagesUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNImagesUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNLayoutElementsUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNLayoutElementsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNLayoutElementsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNLinesUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNLinesUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNLinesUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNLinksUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNLinksUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNLinksUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNNumbersUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNNumbersUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNNumbersUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNPercentNumbersUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNPercentNumbersUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNPercentNumbersUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNTablesUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNTablesUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNTablesUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNWordsUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNWordsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageContainsAtMostNWordsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageLongerThanNCharsUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageLongerThanNCharsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageLongerThanNCharsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ParsingNewParamsProcessingOptionsAutoModeConfigurationPageShorterThanNCharsUnion struct {
	OfInt    param.Opt[int64]  `json:",omitzero,inline"`
	OfString param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u ParsingNewParamsProcessingOptionsAutoModeConfigurationPageShorterThanNCharsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfInt, u.OfString)
}
func (u *ParsingNewParamsProcessingOptionsAutoModeConfigurationPageShorterThanNCharsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Cost optimizer configuration for reducing parsing costs on simpler pages.
//
// When enabled, the parser analyzes each page and routes simpler pages to faster,
// cheaper processing while preserving quality for complex pages. Only works with
// 'agentic' or 'agentic_plus' tiers.
type ParsingNewParamsProcessingOptionsCostOptimizer struct {
	// Enable cost-optimized parsing. Routes simpler pages to faster processing while
	// complex pages use full AI analysis. May reduce speed on some documents.
	// IMPORTANT: Only available with 'agentic' or 'agentic_plus' tiers
	Enable param.Opt[bool] `json:"enable,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingOptionsCostOptimizer) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingOptionsCostOptimizer
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingOptionsCostOptimizer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Options for ignoring specific text types (diagonal, hidden, text in images)
type ParsingNewParamsProcessingOptionsIgnore struct {
	// Skip text rotated at an angle (not horizontal/vertical). Useful for ignoring
	// watermarks or decorative angled text
	IgnoreDiagonalText param.Opt[bool] `json:"ignore_diagonal_text,omitzero"`
	// Skip text marked as hidden in the document structure. Some PDFs contain
	// invisible text layers used for accessibility or search indexing
	IgnoreHiddenText param.Opt[bool] `json:"ignore_hidden_text,omitzero"`
	// Skip OCR text extraction from embedded images. Use when images contain
	// irrelevant text (watermarks, logos) that shouldn't be in the output
	IgnoreTextInImage param.Opt[bool] `json:"ignore_text_in_image,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingOptionsIgnore) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingOptionsIgnore
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingOptionsIgnore) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OCR configuration including language detection settings
type ParsingNewParamsProcessingOptionsOcrParameters struct {
	// Languages to use for OCR text recognition. Specify multiple languages if
	// document contains mixed-language content. Order matters - put primary language
	// first. Example: ['en', 'es'] for English with Spanish
	Languages []ParsingLanguages `json:"languages,omitzero"`
	paramObj
}

func (r ParsingNewParamsProcessingOptionsOcrParameters) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsProcessingOptionsOcrParameters
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsProcessingOptionsOcrParameters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Webhook configuration for receiving parsing job notifications.
//
// Webhooks are called when specified events occur during job processing. Configure
// multiple webhook configurations to send to different endpoints.
type ParsingNewParamsWebhookConfiguration struct {
	// Shared signing secret used to sign webhook deliveries. When set, each request
	// includes an HMAC-SHA256 signature of the request body in the 'LC-Signature'
	// header (value 'sha256=<hex>'). Recompute the HMAC over the raw request body with
	// this secret to verify the delivery is authentic.
	WebhookSigningSecret param.Opt[string] `json:"webhook_signing_secret,omitzero"`
	// HTTPS URL to receive webhook POST requests. Must be publicly accessible
	WebhookURL param.Opt[string] `json:"webhook_url,omitzero"`
	// Events that trigger this webhook. Options: 'parse.success' (job completed),
	// 'parse.error' (job failed), 'parse.partial_success' (some pages failed),
	// 'parse.pending', 'parse.running', 'parse.cancelled'. If not specified, webhook
	// fires for all events
	WebhookEvents []string `json:"webhook_events,omitzero"`
	// Custom HTTP headers to include in webhook requests. Use for authentication
	// tokens or custom routing. Example: {'Authorization': 'Bearer xyz'}
	WebhookHeaders map[string]any `json:"webhook_headers,omitzero"`
	// Format of the webhook payload body. 'string' (default) sends the payload as a
	// JSON-encoded string; 'json' sends it as a JSON object.
	//
	// Any of "json", "string".
	WebhookOutputFormat string `json:"webhook_output_format,omitzero"`
	paramObj
}

func (r ParsingNewParamsWebhookConfiguration) MarshalJSON() (data []byte, err error) {
	type shadow ParsingNewParamsWebhookConfiguration
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ParsingNewParamsWebhookConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ParsingNewParamsWebhookConfiguration](
		"webhook_output_format", "json", "string",
	)
}

type ParsingListParams struct {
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
	// Filter by job status (PENDING, RUNNING, COMPLETED, FAILED, CANCELLED)
	//
	// Any of "CANCELLED", "COMPLETED", "FAILED", "PENDING", "RUNNING".
	Status ParsingListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ParsingListParams]'s query parameters as `url.Values`.
func (r ParsingListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by job status (PENDING, RUNNING, COMPLETED, FAILED, CANCELLED)
type ParsingListParamsStatus string

const (
	ParsingListParamsStatusCancelled ParsingListParamsStatus = "CANCELLED"
	ParsingListParamsStatusCompleted ParsingListParamsStatus = "COMPLETED"
	ParsingListParamsStatusFailed    ParsingListParamsStatus = "FAILED"
	ParsingListParamsStatusPending   ParsingListParamsStatus = "PENDING"
	ParsingListParamsStatusRunning   ParsingListParamsStatus = "RUNNING"
)

type ParsingDeleteParams struct {
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [ParsingDeleteParams]'s query parameters as `url.Values`.
func (r ParsingDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ParsingCancelParams struct {
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [ParsingCancelParams]'s query parameters as `url.Values`.
func (r ParsingCancelParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ParsingGetParams struct {
	// Filter to specific image filenames (optional). Example: image_0.png,image_1.jpg
	ImageFilenames param.Opt[string] `query:"image_filenames,omitzero" json:"-"`
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	// Fields to include: text, markdown, items, metadata, forms, job_metadata, usage,
	// text_content_metadata, markdown_content_metadata, items_content_metadata,
	// metadata_content_metadata, forms_content_metadata, raw_words_content_metadata,
	// xlsx_content_metadata, output_pdf_content_metadata, images_content_metadata.
	// Metadata fields include presigned URLs.
	Expand []string `query:"expand,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ParsingGetParams]'s query parameters as `url.Values`.
func (r ParsingGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ParsingGetCompletionParams struct {
	// Filter to specific image filenames (optional). Example: image_0.png,image_1.jpg
	ImageFilenames param.Opt[string] `query:"image_filenames,omitzero" json:"-"`
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	// Longest time to hold the request, in seconds. The server may answer sooner.
	TimeoutSeconds param.Opt[float64] `query:"timeout_seconds,omitzero" json:"-"`
	// How far along the job must be for the request to answer.
	//
	// Any of "running", "terminal".
	Condition ParsingGetCompletionParamsCondition `query:"condition,omitzero" json:"-"`
	// Fields to include: text, markdown, items, metadata, forms, job_metadata, usage,
	// text_content_metadata, markdown_content_metadata, items_content_metadata,
	// metadata_content_metadata, forms_content_metadata, raw_words_content_metadata,
	// xlsx_content_metadata, output_pdf_content_metadata, images_content_metadata.
	// Metadata fields include presigned URLs.
	Expand []string `query:"expand,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ParsingGetCompletionParams]'s query parameters as
// `url.Values`.
func (r ParsingGetCompletionParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// How far along the job must be for the request to answer.
type ParsingGetCompletionParamsCondition string

const (
	ParsingGetCompletionParamsConditionRunning  ParsingGetCompletionParamsCondition = "running"
	ParsingGetCompletionParamsConditionTerminal ParsingGetCompletionParamsCondition = "terminal"
)
