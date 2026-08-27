package domain

import "fmt"

// ProjectStatus is the lifecycle stage of a translation project.
type ProjectStatus string

const (
	ProjectDraft       ProjectStatus = "draft"
	ProjectSubmitted   ProjectStatus = "submitted"
	ProjectInProgress  ProjectStatus = "in_progress"
	ProjectInReview    ProjectStatus = "in_review"
	ProjectCompleted   ProjectStatus = "completed"
	ProjectCancelled   ProjectStatus = "cancelled"
)

// projectTransitions is the explicit legal-transition table for projects.
var projectTransitions = map[ProjectStatus][]ProjectStatus{
	ProjectDraft:      {ProjectSubmitted, ProjectCancelled},
	ProjectSubmitted:  {ProjectInProgress, ProjectCancelled},
	ProjectInProgress: {ProjectInReview, ProjectCancelled},
	ProjectInReview:   {ProjectCompleted, ProjectInProgress, ProjectCancelled},
	ProjectCompleted:  {},
	ProjectCancelled:  {},
}

// CanTransition reports whether moving from the current project status to the
// target status is a legal state-machine transition.
func (s ProjectStatus) CanTransition(target ProjectStatus) bool {
	for _, allowed := range projectTransitions[s] {
		if allowed == target {
			return true
		}
	}
	return false
}

// MustTransition validates a project transition and returns a wrapped error on
// illegal moves.
func (s ProjectStatus) MustTransition(target ProjectStatus) error {
	if s == target {
		return nil
	}
	if !s.CanTransition(target) {
		return fmt.Errorf("%w: project %s -> %s", ErrInvalidState, s, target)
	}
	return nil
}

// Terminal reports whether the project status admits no further transitions.
func (s ProjectStatus) Terminal() bool {
	return len(projectTransitions[s]) == 0
}

// AssignmentStatus is the lifecycle stage of a document assignment.
type AssignmentStatus string

const (
	AssignmentPending   AssignmentStatus = "pending"
	AssignmentClaimed   AssignmentStatus = "claimed"
	AssignmentSubmitted AssignmentStatus = "submitted"
	AssignmentInReview  AssignmentStatus = "in_review"
	AssignmentApproved  AssignmentStatus = "approved"
	AssignmentRejected  AssignmentStatus = "rejected"
)

// assignmentTransitions is the explicit legal-transition table for assignments.
var assignmentTransitions = map[AssignmentStatus][]AssignmentStatus{
	AssignmentPending:   {AssignmentClaimed},
	AssignmentClaimed:   {AssignmentSubmitted},
	AssignmentSubmitted: {AssignmentInReview},
	AssignmentInReview:  {AssignmentApproved, AssignmentRejected},
	AssignmentApproved:  {},
	AssignmentRejected:  {AssignmentClaimed},
}

// CanTransition reports whether moving from the current assignment status to the
// target status is legal.
func (s AssignmentStatus) CanTransition(target AssignmentStatus) bool {
	for _, allowed := range assignmentTransitions[s] {
		if allowed == target {
			return true
		}
	}
	return false
}

// MustTransition validates an assignment transition and returns a wrapped error
// on illegal moves.
func (s AssignmentStatus) MustTransition(target AssignmentStatus) error {
	if s == target {
		return nil
	}
	if !s.CanTransition(target) {
		return fmt.Errorf("%w: assignment %s -> %s", ErrInvalidState, s, target)
	}
	return nil
}

// Terminal reports whether the assignment status admits no further transitions.
func (s AssignmentStatus) Terminal() bool {
	return len(assignmentTransitions[s]) == 0
}

// DocumentStatus tracks the workflow stage of a source document.
type DocumentStatus string

const (
	DocumentPending    DocumentStatus = "pending"
	DocumentAssigned   DocumentStatus = "assigned"
	DocumentTranslated DocumentStatus = "translated"
	DocumentReviewed   DocumentStatus = "reviewed"
)

// documentTransitions is the explicit legal-transition table for documents.
var documentTransitions = map[DocumentStatus][]DocumentStatus{
	DocumentPending:    {DocumentAssigned},
	DocumentAssigned:   {DocumentTranslated},
	DocumentTranslated: {DocumentReviewed, DocumentAssigned},
	DocumentReviewed:   {},
}

// CanTransition reports whether the document transition is legal.
func (s DocumentStatus) CanTransition(target DocumentStatus) bool {
	for _, allowed := range documentTransitions[s] {
		if allowed == target {
			return true
		}
	}
	return false
}

// MustTransition validates a document transition.
func (s DocumentStatus) MustTransition(target DocumentStatus) error {
	if s == target {
		return nil
	}
	if !s.CanTransition(target) {
		return fmt.Errorf("%w: document %s -> %s", ErrInvalidState, s, target)
	}
	return nil
}

// TranslationStatus tracks whether a translation has been finalized.
type TranslationStatus string

const (
	TranslationDraft     TranslationStatus = "draft"
	TranslationSubmitted TranslationStatus = "submitted"
)

// ReviewVerdict is the binary quality decision produced by a reviewer.
type ReviewVerdict string

const (
	ReviewApprove ReviewVerdict = "approve"
	ReviewReject  ReviewVerdict = "reject"
)

// Valid reports whether the verdict is a known value.
func (v ReviewVerdict) Valid() bool {
	return v == ReviewApprove || v == ReviewReject
}

// WorkerJobStatus is the lifecycle of a background job.
type WorkerJobStatus string

const (
	JobPending   WorkerJobStatus = "pending"
	JobRunning   WorkerJobStatus = "running"
	JobSucceeded WorkerJobStatus = "succeeded"
	JobFailed    WorkerJobStatus = "failed"
	JobDead      WorkerJobStatus = "dead"
)

// jobTransitions is the explicit legal-transition table for worker jobs.
var jobTransitions = map[WorkerJobStatus][]WorkerJobStatus{
	JobPending:   {JobRunning},
	JobRunning:   {JobSucceeded, JobFailed, JobDead, JobPending},
	JobFailed:    {JobPending, JobDead},
	JobSucceeded: {},
	JobDead:      {},
}

// CanTransition reports whether the worker job transition is legal.
func (s WorkerJobStatus) CanTransition(target WorkerJobStatus) bool {
	for _, allowed := range jobTransitions[s] {
		if allowed == target {
			return true
		}
	}
	return false
}

// MustTransition validates a worker job transition.
func (s WorkerJobStatus) MustTransition(target WorkerJobStatus) error {
	if s == target {
		return nil
	}
	if !s.CanTransition(target) {
		return fmt.Errorf("%w: job %s -> %s", ErrInvalidState, s, target)
	}
	return nil
}

// Terminal reports whether the job status admits no further transitions.
func (s WorkerJobStatus) Terminal() bool { return len(jobTransitions[s]) == 0 }
