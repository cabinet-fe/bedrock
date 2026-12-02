package migrations

import (
	"context"

	"gorm.io/gorm"

	"bedrock/internal/platform/migration"
)

func init() {
	migration.Register("000069_drop_project_iterations", upDropProjectIterations)
}

// upDropProjectIterations removes the retired iteration feature: the
// project_iterations table and project_issues.iteration_id.
func upDropProjectIterations(ctx context.Context, db *gorm.DB, driver migration.Driver) error {
	_ = ctx
	_ = driver

	return db.Transaction(func(tx *gorm.DB) error {
		if tx.Migrator().HasTable(&projectIterationDropModel{}) {
			if err := tx.Migrator().DropTable(&projectIterationDropModel{}); err != nil {
				return err
			}
		}

		issue := &projectIssueDropIterationModel{}
		if !tx.Migrator().HasTable(issue) {
			return nil
		}
		if tx.Migrator().HasIndex(issue, "idx_project_issues_iteration_id") {
			if err := tx.Migrator().DropIndex(issue, "idx_project_issues_iteration_id"); err != nil {
				return err
			}
		}
		if tx.Migrator().HasColumn(issue, "IterationID") {
			if err := tx.Migrator().DropColumn(issue, "IterationID"); err != nil {
				return err
			}
		}
		return nil
	})
}

type projectIterationDropModel struct {
	ID uint `gorm:"primaryKey"`
}

func (projectIterationDropModel) TableName() string { return "project_iterations" }

type projectIssueDropIterationModel struct {
	ID          uint  `gorm:"primaryKey"`
	IterationID *uint `gorm:"index"`
}

func (projectIssueDropIterationModel) TableName() string { return "project_issues" }
