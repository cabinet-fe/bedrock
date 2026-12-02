package migrations

import (
	"context"

	"gorm.io/gorm"

	"bedrock/internal/platform/migration"
)

func init() {
	migration.Register("000067_drop_site_links", upDropSiteLinks)
}

type siteLinkDropModel struct{}

func (siteLinkDropModel) TableName() string { return "site_links" }

// upDropSiteLinks removes the retired 网站链接 feature: the site_links table,
// the seeded site_links menu with its actions, and the matching role bindings.
func upDropSiteLinks(ctx context.Context, db *gorm.DB, driver migration.Driver) error {
	_ = ctx
	_ = driver

	const (
		menuLike    = "site_links%"
		retiredLike = "ops_site_links%"
	)

	return db.Transaction(func(tx *gorm.DB) error {
		if tx.Migrator().HasTable(&siteLinkDropModel{}) {
			if err := tx.Migrator().DropTable(&siteLinkDropModel{}); err != nil {
				return err
			}
		}
		if tx.Migrator().HasTable("role_permissions") {
			if err := tx.Exec(
				"DELETE FROM role_permissions WHERE permission LIKE ? OR permission LIKE ?",
				menuLike, retiredLike,
			).Error; err != nil {
				return err
			}
		}
		return tx.Exec(
			"DELETE FROM rbac_resources WHERE full_code LIKE ? OR full_code LIKE ?",
			menuLike, retiredLike,
		).Error
	})
}
