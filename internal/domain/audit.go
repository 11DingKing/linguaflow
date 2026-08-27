package domain

import "time"

// AuditAction names the business action recorded in an audit event.
type AuditAction string

const (
	AuditUserRegistered      AuditAction = "user.registered"
	AuditUserLogin           AuditAction = "user.login"
	AuditUserLogout          AuditAction = "user.logout"
	AuditProjectCreated      AuditAction = "project.created"
	AuditProjectSubmitted    AuditAction = "project.submitted"
	AuditAssignmentCreated    AuditAction = "assignment.created"
	AuditAssignmentClaimed    AuditAction = "assignment.claimed"
	AuditAssignmentOverdue    AuditAction = "assignment.overdue"
	AuditTranslationSubmitted AuditAction = "translation.submitted"
	AuditReviewSubmitted     AuditAction = "review.submitted"
	AuditProjectFinalized    AuditAction = "project.finalized"
	AuditSessionRevoked      AuditAction = "session.revoked"
)

// AuditEvent is an immutable record of who did what to which object, along with
// the request correlation ID. It is append-only.
type AuditEvent struct {
	ID         int64
	ActorID    int64
	Action     AuditAction
	ObjectType string
	ObjectID   int64
	Result     string
	RequestID  string
	CreatedAt  time.Time
}
