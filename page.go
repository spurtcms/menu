package menu

import (
	"fmt"
	"time"
)

// PageList
func (menu *Menu) GetTemplatePageList(limit int, offset int, filter Filter, tenantid string, websiteid int) ([]TblTemplatePages, int, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return []TblTemplatePages{}, 0, AuthError
	}

	menumodel.DataAccess = menu.DataAccess
	menumodel.Userid = menu.UserId

	_, totalcount, _ := menumodel.TemplatePageList(0, 0, filter, menu.DB, tenantid, websiteid)

	pagelist, _, cerr := menumodel.TemplatePageList(limit, offset, filter, menu.DB, tenantid, websiteid)

	if cerr != nil {

		return []TblTemplatePages{}, 0, cerr
	}

	return pagelist, int(totalcount), nil
}

// CreatePage
func (menu *Menu) CreateTemplatePage(page *TblTemplatePages) (TblTemplatePages, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return TblTemplatePages{}, AuthError
	}
	// page.Slug = strings.ToLower(strings.ReplaceAll(page.Name, " ", "-"))
	page.CreatedOn, _ = time.Parse("2006-01-02 15:04:05", time.Now().UTC().Format("2006-01-02 15:04:05"))
	pagedetail, err := menumodel.CreateTemplatePage(menu.DB, page)

	if err != nil {

		return TblTemplatePages{}, err

	}
	return pagedetail, nil

}

//GetPagebyId

func (menu *Menu) GetPageById(pageid int, tenantid string) (TblTemplatePages, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return TblTemplatePages{}, AuthError
	}
	pagedetail, err := menumodel.GetPageById(menu.DB, pageid, tenantid)

	if err != nil {

		return TblTemplatePages{}, err

	}
	return pagedetail, nil
}

// UpdatePage
func (menu *Menu) EditTemplatePage(page *TblTemplatePages) (TblTemplatePages, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return TblTemplatePages{}, AuthError
	}

	page.ModifiedOn, _ = time.Parse("2006-01-02 15:04:05", time.Now().UTC().Format("2006-01-02 15:04:05"))

	pagedetail, err := menumodel.UpdateTemplatePage(menu.DB, page)

	if err != nil {

		return TblTemplatePages{}, err

	}
	return pagedetail, nil

}

//Delete page

func (menu *Menu) DeletePage(pageid int, modifiedby int, tenantid string) error {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return AuthError
	}
	GetData, _ := menumodel.GetPageTree(pageid, menu.DB, tenantid)

	var individualid []int

	for _, GetParent := range GetData {

		indivi := GetParent.Id

		individualid = append(individualid, indivi)
	}
	var pagedet TblTemplatePages

	pagedet.DeletedBy = modifiedby

	pagedet.DeletedOn, _ = time.Parse("2006-01-02 15:04:05", time.Now().UTC().Format("2006-01-02 15:04:05"))

	pagedet.IsDeleted = 1

	pagedet.Id = pageid

	err := menumodel.DeletePageById(&pagedet, individualid, tenantid, menu.DB)

	if err != nil {

		return err
	}

	return nil

}

// Status chage
func (menu *Menu) PageStatusChange(pageid int, status int, userid int, tenantid string) (bool, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return false, AuthError
	}

	var pagedet TblTemplatePages

	pagedet.ModifiedBy = userid

	pagedet.ModifiedOn, _ = time.Parse("2006-01-02 15:04:05", time.Now().UTC().Format("2006-01-02 15:04:05"))

	pagedet.Status = status

	pagedet.TenantId = tenantid

	pagedet.Id = pageid

	err := menumodel.PageStatusChange(pagedet, menu.DB)

	if err != nil {

		return false, err

	}
	return true, nil
}

// GetpagebySlug
func (menu *Menu) GetPageBySlug(slug string, tenantid string) (TblTemplatePages, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return TblTemplatePages{}, AuthError
	}
	pagedetail, err := menumodel.GetPageBySlug(menu.DB, slug, tenantid)

	if err != nil {

		return TblTemplatePages{}, err

	}
	return pagedetail, nil

}
func (menu *Menu) GetPageBySlugANDParentId(slug string, tenantid string, parentid int) (TblTemplatePages, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return TblTemplatePages{}, AuthError
	}
	pagedetail, err := menumodel.GetPageBySlugANDParentId(menu.DB, slug, tenantid, parentid)

	if err != nil {

		return TblTemplatePages{}, err

	}
	return pagedetail, nil

}

func (menu *Menu) GetMenusByPageId(pageid int, tenantid string) (TblMenus, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return TblMenus{}, AuthError
	}

	menus, err := menumodel.GetMenusByPageId(menu.DB, pageid, tenantid)

	if err != nil {

		fmt.Println(err)
	}

	return menus, nil
}

// Check Menuname is already exists
func (menu *Menu) CheckPageNameIsExits(id int, name string, websiteid int, tenantid string) (bool, error) {

	var pages TblTemplatePages

	err := menumodel.CheckPageNameIsExits(pages, id, name, websiteid, menu.DB, tenantid)

	if err != nil {

		return false, err

	}

	return true, nil
}
func (menu *Menu) UpdatePagesOrder(pages []OrderItem, userid int, tenantid string) error {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return AuthError
	}

	err := menumodel.UpdatePagesOrder(menu.DB, pages, userid, tenantid)

	if err != nil {

		return err
	}

	return nil
}

//clone page count update//

func (menu *Menu) CloneCountUpdate(pages TblTemplatePages) error {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return AuthError
	}

	var pageinfo TblTemplatePages

	pageinfo.Id = pages.Id

	pageinfo.CloneCount = pages.CloneCount

	err := menumodel.CloneCountUpdate(pageinfo, menu.DB)

	if err != nil {

		return err
	}

	return nil

}

//UpdatePage OrderIndex fucntion//

func (menu *Menu) UpdatePageOrderIndex(Orderindex int, pageid, userid int, tenantid string) (bool, error) {

	autherr := AuthandPermission(menu)

	if autherr != nil {

		return false, autherr
	}

	var pageinfo TblTemplatePages

	pageinfo.Id = pageid

	pageinfo.OrderIndex = Orderindex

	pageinfo.TenantId = tenantid

	pageinfo.ModifiedBy = userid

	err := menumodel.UpdatePageOrderIndex(&pageinfo, menu.DB)

	if err != nil {

		return false, err
	}

	return true, nil
}

// ===== latest pages update work stucture and grouping concept

func (menu *Menu) GetStructureDetailsBasedonId(structureid int) (TblStructures, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return TblStructures{}, AuthError
	}

	structure, err := menumodel.GetStructureDetailsBasedonId(structureid, menu.DB)

	if err != nil {
		return structure, err
	}

	return structure, nil

}

func (menu *Menu) Addpagegroupdata(group *TblPageGroup) error {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return AuthError
	}

	err := menumodel.Addpagegroupdata(group, menu.DB)

	if err != nil {
		return err
	}

	return nil

}

func (menu *Menu) GetStructureData(tenant_id string) (StructureListResponse []StructureListResponse, err error) {

	// Tenantid := TenantId // get from session/JWT

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return StructureListResponse, AuthError
	}

	structures, err := menumodel.GetStructureDataBasedOnTenant(tenant_id, menu.DB)

	if err != nil {

		return nil, err
	}

	return structures, nil

}

func (menu *Menu) Addstructuredata(structure TblStructures) (TblStructures, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {
		return TblStructures{}, AuthError
	}

	data, err := menumodel.Addstructuredata(structure, menu.DB)
	if err != nil {
		return TblStructures{}, err
	}

	return data, nil
}

func (menu *Menu) GetStructureDetails(structure_slug string, TenantId string) (sruct StructureDetailsResponse, err error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return sruct, AuthError
	}

	structure, err := menumodel.GetStructureDetails(structure_slug, menu.DB, TenantId)

	if err != nil {
		return structure, err
	}

	return structure, nil

}

func (menu *Menu) GetPageBySlugbyId(page_id int, tenantid string) (TblTemplatePages, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {

		return TblTemplatePages{}, AuthError
	}
	pagedetail, err := menumodel.GetPageBySlugbyId(menu.DB, page_id, tenantid)

	if err != nil {

		return TblTemplatePages{}, err

	}
	return pagedetail, nil

}

func (menu *Menu) EditStructure(structureID int, structureName, structureDesc, tenantID, metatitle, metadescription, metakeywords, jsonschema, breadcrumlist, ogimage, slug string) error {

	if AuthError := AuthandPermission(menu); AuthError != nil {
		return AuthError
	}

	return menumodel.EditStructure(
		structureID,
		structureName,
		structureDesc,
		tenantID,
		metatitle,
		metadescription,
		metakeywords,
		jsonschema,
		breadcrumlist,
		ogimage,
		slug,
		menu.DB,
	)
}

func (menu *Menu) DeleteStructure(structureID int, tenantID string) error {

	if AuthError := AuthandPermission(menu); AuthError != nil {
		return AuthError
	}

	return menumodel.DeleteStructure(structureID, tenantID, menu.DB)
}

func (menu *Menu) EditPageGroup(id int, groupName, groupSlug string, structureID int, tenantID string) error {

	if AuthError := AuthandPermission(menu); AuthError != nil {
		return AuthError
	}

	return menumodel.EditPageGroup(
		id,
		groupName,
		groupSlug,
		structureID,
		tenantID,
		menu.DB,
	)
}

func (menu *Menu) DeletePageGroup(pageGroupID int, tenantID string) error {

	if AuthError := AuthandPermission(menu); AuthError != nil {
		return AuthError
	}

	return menumodel.DeletePageGroup(pageGroupID, tenantID, menu.DB)
}

func (menu *Menu) CheckPageGroupDuplicateSlug(groupSlug string, structureID, groupID int, tenantID string) (bool, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {
		return false, AuthError
	}

	return menumodel.CheckPageGroupDuplicateSlug(
		groupSlug,
		structureID,
		groupID,
		tenantID,
		menu.DB,
	)
}

func (menu *Menu) DuplicateSlugBasedOnGroupStructure(slug string, groupID, structureID int) (bool, error) {

	if AuthError := AuthandPermission(menu); AuthError != nil {
		return false, AuthError
	}

	return menumodel.DuplicateSlugBasedOnGroupStructure(
		slug,
		groupID,
		structureID,
		menu.DB,
	)
}

func (menu *Menu) GetStructuresWithPages(tenantID string,
) ([]StructurePageResponse, error) {
	if AuthError := AuthandPermission(menu); AuthError != nil {

		return nil, AuthError
	}
	pagedetail, err := menumodel.GetStructuresWithPages(menu.DB, tenantID)

	if err != nil {

		return pagedetail, err

	}
	return pagedetail, nil

}
