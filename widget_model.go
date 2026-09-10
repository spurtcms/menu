package menu

import (
	"time"

	"github.com/spurtcms/channels"
	"github.com/spurtcms/listing"
	"gorm.io/gorm"
)

type TblWidgets struct {
	Id              int       `gorm:"primaryKey;auto_increment;type:serial"`
	Title           string    `gorm:"type:character varying"`
	LongTitle       string    `gorm:"type:character varying"`
	Slug            string    `gorm:"type:character varying"`
	Position        string    `gorm:"type:character varying"`
	SortOrder       int       `gorm:"type:integer"`
	WidgetType      string    `gorm:"type:character varying"`
	TenantId        string    `gorm:"type:character varying"`
	WebsiteId       int       `gorm:"type:integer"`
	Status          int       `gorm:"type:integer;DEFAULT:1"`
	MetaTitle       string    `gorm:"type:character varying"`
	MetaDescription string    `gorm:"type:character varying"`
	MetaKeywords    string    `gorm:"type:character varying"`
	IsDeleted       int       `gorm:"type:integer;DEFAULT:0"`
	DeletedOn       time.Time `gorm:"type:timestamp without time zone;DEFAULT:NULL"`
	DeletedBy       int       `gorm:"DEFAULT:NULL"`
	CreatedOn       time.Time `gorm:"type:timestamp without time zone"`
	CreatedBy       int       `gorm:"type:integer"`
	ModifiedOn      time.Time `gorm:"type:timestamp without time zone;DEFAULT:NULL"`
	ModifiedBy      int       `gorm:"DEFAULT:NULL;type:integer"`
	CreatedDate     string    `gorm:"-:migration;<-:false"`
	ModifiedDate    string    `gorm:"-:migration;<-:false"`
	ProductIds      string    `gorm:"-:migration;<-:false"`

	EntriesData           []channels.Tblchannelentries `gorm:"-"`
	ListingData           []listing.TblListing         `gorm:"-"`
	CategoryBaseEntryData []channels.Tblchannelentries `gorm:"-"`

	WidgetTitle     string                `gorm:"-:migration;<-:false"`
	WidgetId        int                   `gorm:"-:migration;<-:false"`
	WidgetLimit     int                   `gorm:"type:integer"`
	PageData        []TblTemplatePages    `gorm:"-"`
	ChennalsEntries []channels.Tblchannel `gorm:"-"`
	TemplateId      int                   `gorm:"type:integer"`
}

type TblWidgetProducts struct {
	Id        int       `gorm:"primaryKey;auto_increment;type:serial"`
	WidgetId  int       `gorm:"type:integer"`
	ProductId int       `gorm:"type:integer"`
	TenantId  string    `gorm:"type:character varying"`
	CreatedOn time.Time `gorm:"type:timestamp without time zone"`
	CreatedBy int       `gorm:"type:integer"`
}

// WidgetList
func (menu *MenuModel) WidgetList(limit int, offset int, filter Filter, DB *gorm.DB, Tenantid string, templateid int) (widgets []TblWidgets, count int64, err error) {

	var widgetcount int64

	query := DB.Table("tbl_widgets").Where("is_deleted = 0 and template_id=? and tenant_id = ?", templateid, Tenantid).Order("tbl_widgets.created_on desc")

	if filter.Keyword != "" {

		query = query.Where("LOWER(TRIM(title)) like LOWER(TRIM(?))", "%"+filter.Keyword+"%")
	}

	if filter.ToDate != "" {
		query = query.Where("tbl_widgets.modified_on >= ? AND tbl_widgets.modified_on < ?",
			filter.ToDate+" 00:00:00",
			filter.ToDate+" 23:59:59")
	}
	if filter.Status != "" {

		if filter.Status == "Active" {

			query = query.Where("tbl_widgets.status=?", 1)
		}
		if filter.Status == "Inactive" {

			query = query.Where("tbl_widgets.status=?", 0)
		}
	}
	if limit != 0 {

		query.Limit(limit).Offset(offset).Find(&widgets)

		return widgets, widgetcount, nil

	}

	query.Find(&widgets).Count(&widgetcount)

	if query.Error != nil {

		return []TblWidgets{}, 0, query.Error
	}

	return widgets, widgetcount, nil
}

//create Widget

func (menu *MenuModel) CreateWidget(db *gorm.DB, widget *TblWidgets) (TblWidgets, error) {

	if err := db.Table("tbl_widgets").Create(&widget).Error; err != nil {

		return TblWidgets{}, err
	}
	return *widget, nil

}

func (menu *MenuModel) InsertWidgetProductIds(db *gorm.DB, widget *TblWidgetProducts) error {

	if err := db.Table("tbl_widget_products").Create(&widget).Error; err != nil {

		return err
	}

	return nil
}

// Get WidgetById
func (menu *MenuModel) GetWidgetById(DB *gorm.DB, widgetid int, tenantid string) (widget TblWidgets, products []TblWidgetProducts, err error) {

	if err := DB.Debug().
		Table("tbl_widgets").
		Where("is_deleted = 0 AND id = ? AND tenant_id = ?", widgetid, tenantid).
		Take(&widget).Error; err != nil {
		return TblWidgets{}, nil, err
	}

	if err := DB.Debug().
		Table("tbl_widget_products").
		Where("widget_id = ? and tenant_id=?", widgetid, tenantid).
		Find(&products).Error; err != nil {
		return widget, nil, err
	}

	return widget, products, nil
}

// Update Widget
func (menu *MenuModel) UpdateWidget(db *gorm.DB, widget *TblWidgets) (TblWidgets, error) {

	if err := db.Table("tbl_widgets").Where("id = ? and tenant_id=?", widget.Id, widget.TenantId).UpdateColumns(map[string]interface{}{"status": widget.Status, "modified_by": widget.ModifiedBy, "modified_on": widget.ModifiedOn, "title": widget.Title, "long_title": widget.LongTitle, "position": widget.Position, "sort_order": widget.SortOrder, "meta_title": widget.MetaTitle, "meta_description": widget.MetaDescription, "meta_keywords": widget.MetaKeywords, "slug": widget.Slug, "widget_type": widget.WidgetType, "website_id": widget.WebsiteId, "widget_limit": widget.WidgetLimit}).Error; err != nil {
		return TblWidgets{}, err
	}
	return *widget, nil

}

// Status change func
func (menu *MenuModel) WidgetStatusChange(page TblWidgets, DB *gorm.DB) error {

	if err := DB.Table("tbl_widgets").Where("id=? and tenant_id=?", page.Id, page.TenantId).UpdateColumns(map[string]interface{}{"status": page.Status, "modified_by": page.ModifiedBy, "modified_on": page.ModifiedOn}).Error; err != nil {

		return err
	}

	return nil
}

// DeleteWidgetById
func (menu *MenuModel) DeleteWidgetById(page *TblWidgets, tenantid string, DB *gorm.DB) error {

	if err := DB.Debug().Table("tbl_widgets").Where("id=? and  tenant_id = ?", page.Id, tenantid).Updates(TblWidgets{IsDeleted: page.IsDeleted, DeletedOn: page.DeletedOn, DeletedBy: page.DeletedBy}).Error; err != nil {

		return err

	}

	return nil
}

// Get PageBySlug
func (menu *MenuModel) GetWidgetBySlug(DB *gorm.DB, pageslug string, tenantid string) (page TblWidgets, err error) {

	if err := DB.Table("tbl_widgets").Where("is_deleted = 0 and slug=? and tenant_id=?", pageslug, tenantid).Order("id asc").Find(&page).Error; err != nil {

		return TblWidgets{}, err
	}

	return page, nil

}

//Delete ProductIds

func (menu *MenuModel) DeleteProductIds(DB *gorm.DB, widgetid int, tenantid string) error {

	if err := DB.Table("tbl_widget_products").
		Where("widget_id = ? AND tenant_id = ?", widgetid, tenantid).
		Delete(nil).Error; err != nil {

		return err
	}
	return nil
}

func (menu *MenuModel) FetchBasicWidgetList(DB *gorm.DB, input WidgetInput) ([]TblWidgets, error) {
	var widgets []TblWidgets
	err := DB.Table("tbl_widgets w").
		Select(`w.*, STRING_AGG(DISTINCT wp.product_id::text, ',') AS "ProductIds"`).
		Joins("LEFT JOIN tbl_widget_products wp ON w.id = wp.widget_id").
		Where("w.is_deleted = 0 AND w.tenant_id = ? AND w.status = 1", input.TenantId).
		Group("w.id").
		Order("w.id DESC").
		Scan(&widgets).Error
	return widgets, err
}

func (menu *MenuModel) FetchWidgetEntries(DB *gorm.DB, widgetid int, input WidgetInput) ([]channels.Tblchannelentries, error) {
	var entries []channels.Tblchannelentries

	query := DB.Table("tbl_widget_products AS wp").
		Select("ce.*, c.slug_name as channel_name").
		Joins("JOIN tbl_channel_entries AS ce ON wp.product_id = ce.id").
		Joins("LEFT JOIN tbl_channels AS c ON c.id = ce.channel_id").
		Where("wp.widget_id = ? AND ce.is_deleted = 0 and ce.status=1", widgetid)

	if input.Limit > 0 {

		query = query.Limit(input.Limit)
	}

	if input.NoDirectAccess {

		query = query.Debug().Where("ce.access_type <> ?", "no_direct_access")

	}

	if !input.Profile {

		query = query.Where("ce.access_type = ? OR ce.access_type IS NULL", "every_one")
	}

	if input.MemberRoleId != 2 {
		query = query.Where("ce.user_role_id = ? OR ce.user_role_id = 0", 1)
	}

	err := query.Find(&entries).Error
	return entries, err
}

func (menu *MenuModel) FetchWidgetByCategoriesEntries(DB *gorm.DB, widgetID int, input WidgetInput) ([]channels.Tblchannelentries, error) {
	var entries []channels.Tblchannelentries
	query := DB.
		Table("tbl_widget_products AS wp").
		Select("ce.*, c.slug_name as channel_name").
		Joins("JOIN tbl_channel_entries AS ce ON ?::text = ANY(string_to_array(ce.categories_id, ','))", gorm.Expr("CAST(wp.product_id AS text)")).
		Joins("LEFT JOIN tbl_channels AS c ON c.id = ce.channel_id").
		Where("wp.widget_id = ? and ce.is_deleted=0 and ce.status=1", widgetID)

	if input.NoDirectAccess {

		query = query.Debug().Where("ce.access_type <> ?", "no_direct_access")

	}

	if !input.Profile {

		query = query.Where("ce.access_type = ? OR ce.access_type IS NULL", "every_one")
	}

	if input.MemberRoleId != 2 {
		query = query.Where("ce.user_role_id = ? OR ce.user_role_id = 0", 1)
	}
	if input.Limit > 0 {

		query = query.Limit(input.Limit)
	}
	err := query.Find(&entries).Error
	return entries, err
}
func (menu *MenuModel) FetchWidgetListings(DB *gorm.DB, widgetID int, input WidgetInput) ([]listing.TblListing, error) {
	var listings []listing.TblListing
	query := DB.Table("tbl_widget_products AS wp").
		Select("l.*, ce.slug as entry_slug,ce.tech_stack_logos as tech_stack_logos").
		Joins("JOIN tbl_listings AS l ON wp.product_id = l.id").Joins("left join tbl_channel_entries as ce on ce.id =l.entry_id").
		Where("wp.widget_id = ? and l.is_deleted=0 and l.status=1 and ce.status=1", widgetID)

	// permissions
	// if !input.Profile {
	// 	query = query.Where("ce.access_type = ? OR ce.access_type IS NULL", "every_one")
	// }

	// if input.MemberRoleId != 2 {
	// 	query = query.Where("ce.user_role_id = ? OR ce.user_role_id = 0", 1)
	// }
	if input.Limit > 0 {

		query = query.Limit(input.Limit)
	}
	err := query.Find(&listings).Error
	return listings, err
}
func (menu1 *MenuModel) FetchWidgetPages(DB *gorm.DB, widgetID int, input WidgetInput) ([]TblTemplatePages, error) {
	var pages []TblTemplatePages

	query := DB.
		Table("tbl_template_pages AS tp").
		Select("tp.*").
		Joins("JOIN tbl_widget_products AS wp ON wp.product_id = tp.id").
		Where("wp.widget_id = ? AND tp.is_deleted = 0", widgetID)

	if input.Limit > 0 {

		query = query.Limit(input.Limit)
	}
	err := query.Find(&pages).Error
	return pages, err

}

func (menu1 *MenuModel) FetchWidgetchennals(DB *gorm.DB, widgetID int, input WidgetInput) ([]channels.Tblchannel, error) {

	var channels_entries []channels.Tblchannel

	query := DB.
		Table("tbl_channels AS ce").
		Select("ce.*,w.title AS widget_title").
		Joins("JOIN tbl_widget_products AS wp ON wp.product_id = ce.id").
		Joins("JOIN tbl_widgets AS w ON w.id = wp.widget_id").
		Where("wp.widget_id = ? AND ce.is_deleted = 0 ", widgetID).
		Preload("ChannelEntries", func(db *gorm.DB) *gorm.DB {
			return db.
				Where("is_deleted = 0 AND is_active = 1").
				Order("created_on DESC").Limit(5)
		})

	if input.Limit > 0 {
		query = query.Limit(input.Limit)
	}

	err := query.Find(&channels_entries).Error

	return channels_entries, err
}

// for fixing the widget hidding issue in ragfish


func (menu *MenuModel) GetWidgetsByWebsiteId(DB *gorm.DB, websiteId int, tenantId string, offset, limit int) (widgets []TblWidgets, count int64, err error) {

	query := DB.Table("tbl_widgets").
		Where("is_deleted = 0 AND website_id = ? AND tenant_id = ?", websiteId, tenantId).
		Order("tbl_widgets.created_on desc")

	if limit != 0 {
		query.Offset(offset).Limit(limit).Find(&widgets)
		return widgets, 0, nil
	}

	query.Find(&widgets).Count(&count)

	return widgets, count, nil
}

func (menu *MenuModel) GetWidgetCountByWebsiteID(DB *gorm.DB, websiteId int, tenantId string) (count int64, err error) {

	DB.Table("tbl_widgets").
		Where("is_deleted = 0 AND website_id = ? AND tenant_id = ?", websiteId, tenantId).
		Count(&count)

	return count, nil
}
