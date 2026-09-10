package menu

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spurtcms/channels"
	"gorm.io/gorm"
)

type WidgetInput struct {
	Limit               int
	Offset              int
	TenantId            string
	WebsiteId           int
	Profile             bool
	MemberRoleId        int
	NoDirectAccess      bool
	GetAdditionalFields bool
	SectionFieldTypeId  int
}

func (menu *Menu) GetWidgetList(limit int, offset int, filter Filter, tenantid string, templateid int) ([]TblWidgets, int, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return []TblWidgets{}, 0, AuthError
	}

	menumodel.DataAccess = menu.DataAccess
	menumodel.Userid = menu.UserId

	_, totalcount, _ := menumodel.WidgetList(0, 0, filter, menu.DB, tenantid, templateid)

	widgetlist, _, cerr := menumodel.WidgetList(limit, offset, filter, menu.DB, tenantid, templateid)

	if cerr != nil {

		return []TblWidgets{}, 0, cerr
	}

	return widgetlist, int(totalcount), nil
}

// CreateWidget
func (menu *Menu) CreateWidget(widget *TblWidgets) (TblWidgets, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return TblWidgets{}, AuthError
	}

	widget.CreatedOn, _ = time.Parse("2006-01-02 15:04:05", time.Now().UTC().Format("2006-01-02 15:04:05"))
	widgetdetail, err := menumodel.CreateWidget(menu.DB, widget)

	if err != nil {

		return TblWidgets{}, err

	}

	if widget.ProductIds != "" {

		newids := strings.Split(widget.ProductIds, ",")

		var intids []int
		for _, idStr := range newids {

			id, _ := strconv.Atoi(idStr)

			intids = append(intids, id)
		}
		createdon, _ := time.Parse("2006-01-02 15:04:05", time.Now().UTC().Format("2006-01-02 15:04:05"))
		for _, val := range intids {

			widgerproduct := TblWidgetProducts{

				WidgetId:  widget.Id,
				ProductId: val,
				CreatedBy: widget.CreatedBy,
				CreatedOn: createdon,
				TenantId:  widget.TenantId,
			}
			err := menumodel.InsertWidgetProductIds(menu.DB, &widgerproduct)

			if err != nil {

				fmt.Println(err)
			}
		}
	}
	return widgetdetail, nil

}

func (menu *Menu) GetWidgetById(widgetid int, tenantid string) (TblWidgets, []TblWidgetProducts, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return TblWidgets{}, []TblWidgetProducts{}, AuthError
	}
	widgetdetail, product, err := menumodel.GetWidgetById(menu.DB, widgetid, tenantid)

	if err != nil {

		return TblWidgets{}, []TblWidgetProducts{}, err

	}
	return widgetdetail, product, nil
}

// UpdateWidget
func (menu *Menu) UpdateWidget(widget *TblWidgets, widgetid int) (TblWidgets, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return TblWidgets{}, AuthError
	}

	widget.Id = widgetid
	widget.ModifiedOn, _ = time.Parse("2006-01-02 15:04:05", time.Now().UTC().Format("2006-01-02 15:04:05"))

	widgetdetail, err := menumodel.UpdateWidget(menu.DB, widget)

	derr := menumodel.DeleteProductIds(menu.DB, widgetid, widget.TenantId)

	if derr != nil {
		fmt.Println(derr)
	}

	if widget.ProductIds != "" {

		newids := strings.Split(widget.ProductIds, ",")

		var intids []int
		for _, idStr := range newids {

			id, _ := strconv.Atoi(idStr)

			intids = append(intids, id)
		}
		createdon, _ := time.Parse("2006-01-02 15:04:05", time.Now().UTC().Format("2006-01-02 15:04:05"))
		for _, val := range intids {

			widgerproduct := TblWidgetProducts{

				WidgetId:  widget.Id,
				ProductId: val,
				CreatedBy: widget.CreatedBy,
				CreatedOn: createdon,
				TenantId:  widget.TenantId,
			}
			err := menumodel.InsertWidgetProductIds(menu.DB, &widgerproduct)

			if err != nil {

				fmt.Println(err)
			}
		}
	}

	if err != nil {

		return TblWidgets{}, err

	}
	return widgetdetail, nil

}

//Delete widget

func (menu *Menu) DeleteWidgetById(widgetid int, modifiedby int, tenantid string) error {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return AuthError
	}

	var widgetdetail TblWidgets

	widgetdetail.DeletedBy = modifiedby

	widgetdetail.DeletedOn, _ = time.Parse("2006-01-02 15:04:05", time.Now().UTC().Format("2006-01-02 15:04:05"))

	widgetdetail.IsDeleted = 1

	widgetdetail.Id = widgetid

	err := menumodel.DeleteWidgetById(&widgetdetail, tenantid, menu.DB)

	if err != nil {

		return err
	}

	return nil

}

// Status change
func (menu *Menu) WidgetStatusChange(widgetid int, status int, userid int, tenantid string) (bool, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return false, AuthError
	}

	var widgetdetail TblWidgets

	widgetdetail.ModifiedBy = userid

	widgetdetail.ModifiedOn, _ = time.Parse("2006-01-02 15:04:05", time.Now().UTC().Format("2006-01-02 15:04:05"))

	widgetdetail.Status = status

	widgetdetail.TenantId = tenantid

	widgetdetail.Id = widgetid

	err := menumodel.WidgetStatusChange(widgetdetail, menu.DB)

	if err != nil {

		return false, err

	}
	return true, nil
}

// GetwidgetbySlug
func (menu *Menu) GetWidgetBySlug(slug string, tenantid string) (TblWidgets, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return TblWidgets{}, AuthError
	}
	widgetdetail, err := menumodel.GetWidgetBySlug(menu.DB, slug, tenantid)

	if err != nil {

		return TblWidgets{}, err

	}
	return widgetdetail, nil

}

func (menu *Menu) FetchWidgetList(Input WidgetInput) ([]TblWidgets, error) {

	if authErr := AuthandPermission(menu); authErr != nil {
		return nil, authErr
	}

	widgets, err := menumodel.FetchBasicWidgetList(menu.DB, Input)
	if err != nil {
		return nil, err
	}

	for i, w := range widgets {

		Input.Limit = w.WidgetLimit

		Input.NoDirectAccess = true

		switch strings.ToLower(w.WidgetType) {

		case "entries":

			entries, err := menumodel.FetchWidgetEntries(menu.DB, w.Id, Input)
			if err != nil {
				return nil, err
			}

			var newentry []channels.Tblchannelentries

			for _, val := range entries {
				var sections, fields []channels.Tblfield

				if Input.GetAdditionalFields {

					additionalFields, _ := channels.EntryModel.GetChannelAdditionalFields(menu.DB, val.ChannelId)

					for _, field := range additionalFields {

						if field.FieldTypeId != Input.SectionFieldTypeId {

							if field.OptionExist == 1 {

								field.FieldOptions, _ = channels.EntryModel.GetFieldOptions(menu.DB, field.Id, val.TenantId)
							}

							field.FieldValue, _ = channels.EntryModel.GetFieldValue(menu.DB, field.Id, val.Id, val.TenantId)

							fields = append(fields, field)

						} else {

							sections = append(sections, field)
						}

					}

				}
				val.Sections = sections
				val.Fields = fields

				newentry = append(newentry, val)

			}

			widgets[i].EntriesData = newentry
		case "categories":

			entries, err := menumodel.FetchWidgetByCategoriesEntries(menu.DB, w.Id, Input)
			if err != nil {
				return nil, err
			}
			widgets[i].CategoryBaseEntryData = entries

		case "listings":
			listings, err := menumodel.FetchWidgetListings(menu.DB, w.Id, Input)
			if err != nil {
				return nil, err
			}
			widgets[i].ListingData = listings

		case "pages":
			pages, err := menumodel.FetchWidgetPages(menu.DB, w.Id, Input)
			if err != nil {
				return nil, err
			}
			widgets[i].PageData = pages
		case "channels":
			chennalsEntries, err := menumodel.FetchWidgetchennals(menu.DB, w.Id, Input)
			if err != nil {
				return nil, err
			}
			widgets[i].ChennalsEntries = chennalsEntries

		}
	}

	return widgets, nil
}

// for fixing the widget hidding issue in ragfish


func (menu *Menu) GetWidgetsByWebsiteId(DB *gorm.DB, websiteId int, tenantId string, offset, limit int) (widgets []TblWidgets, count int64, err error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return []TblWidgets{}, 0, AuthError
	}
	
widgetss, counts, errr := menumodel.GetWidgetsByWebsiteId(DB, websiteId,tenantId,offset,limit)
if errr != nil {
	return []TblWidgets{}, 0, err
}

	return widgetss, counts, err
}

func (menu *Menu)GetWidgetCountByWebsiteID(DB *gorm.DB,websiteId int,tenantId string) (count int64, err error){

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return 0, AuthError
	}
	counts,errr:=menumodel.GetWidgetCountByWebsiteID(DB,websiteId,tenantId)
	if errr!= nil {
		return 0, errr
	}
	return counts, errr
}