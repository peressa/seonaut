package services_test

import (
	"testing"

	"github.com/stjudewashere/seonaut/internal/models"
	"github.com/stjudewashere/seonaut/internal/services"
)

type passedIssuesRepository struct{}

func (r *passedIssuesRepository) GetNumberOfPagesForIssues(int64, string) int { return 0 }
func (r *passedIssuesRepository) FindPageReportIssues(int64, int, string) []models.PageReport {
	return nil
}
func (r *passedIssuesRepository) FindIssuesByTypeAndPriority(int64, int) []models.IssueGroup {
	return nil
}
func (r *passedIssuesRepository) FindPassedIssues(cid int64) []models.IssueGroup {
	return []models.IssueGroup{
		{ErrorType: "ERROR_EXTERNAL_WITHOUT_NOFOLLOW", Priority: 3},
		{ErrorType: "ERROR_MISSING_HSTS", Priority: 3},
	}
}

// External follow links are information: they must not be listed as a passed check.
// Real checks are still listed.
func TestPassedIssuesWithoutInformational(t *testing.T) {
	s := services.NewIssueService(&passedIssuesRepository{})
	passed := s.GetIssuesCount(1).PassedIssues

	if len(passed) != 1 || passed[0].ErrorType != "ERROR_MISSING_HSTS" {
		t.Errorf("PassedIssues = %v, want only ERROR_MISSING_HSTS", passed)
	}
}
