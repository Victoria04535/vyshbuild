package analysis

import (
	"context"
	"errors"
	"os"

	"vyshbuild/internal/domain"
)

type Artifacts interface {
	Submission(ctx context.Context, id string) (domain.Submission, error)
	Size(ctx context.Context, id string) (int64, error)
	Submissions(ctx context.Context, assignmentID string) ([]domain.Submission, error)
}

type Reports interface {
	Save(id string, report domain.Report) error
	Get(id string) (domain.Report, error)
}

type Service struct {
	artifacts Artifacts
	reports   Reports
}

func NewService(artifacts Artifacts, reports Reports) *Service {
	return &Service{artifacts: artifacts, reports: reports}
}

func (s *Service) Analyze(ctx context.Context, id string) (domain.Report, error) {
	submission, err := s.artifacts.Submission(ctx, id)
	if err != nil {
		return domain.Report{}, err
	}
	size, err := s.artifacts.Size(ctx, id)
	if err != nil {
		return domain.Report{}, err
	}
	report := domain.Check(submission, size)
	if err := s.reports.Save(id, report); err != nil {
		return domain.Report{}, err
	}
	return report, nil
}

func (s *Service) Report(id string) (domain.Report, error) {
	return s.reports.Get(id)
}

func (s *Service) Summary(ctx context.Context, assignmentID string) (domain.Summary, error) {
	submissions, err := s.artifacts.Submissions(ctx, assignmentID)
	if err != nil {
		return domain.Summary{}, err
	}
	summary := domain.Summary{
		AssignmentID: assignmentID,
		Total:        len(submissions),
		Reports:      make([]domain.Report, 0, len(submissions)),
	}
	for _, submission := range submissions {
		report, err := s.reports.Get(submission.ID)
		if errors.Is(err, os.ErrNotExist) {
			report = domain.Report{
				Submission: submission,
				Status:     domain.NotAnalyzed,
				Details:    "Build report has not been created",
			}
		} else if err != nil {
			return domain.Summary{}, err
		}
		switch report.Status {
		case domain.Success:
			summary.Successful++
		case domain.Failed:
			summary.Failed++
		case domain.NotAnalyzed:
			summary.NotAnalyzed++
		}
		summary.Reports = append(summary.Reports, report)
	}
	return summary, nil
}