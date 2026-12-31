package service

import (
	"sort"
	"sui-admin/models"
	"sui-admin/pkg/e"
	"sui-admin/repository"

	"github.com/jinzhu/gorm"
)

func GetMenuList() (list []models.Menu, total int64, err error) {
	return repository.GetMenuList()
}

func GetMenuTree() (tree []*models.Menu, err error) {
	var list []*models.Menu
	list, err = repository.GetNMenuList()
	if err != nil {
		return nil, err
	}
	tree = BuildMenuTree(list, 0)
	return tree, nil
}

func GetAllMenus() (tree []*models.Menu, err error) {
	var list []*models.Menu
	list, err = repository.GetAllMenus()
	if err != nil {
		return nil, err
	}
	tree = BuildMenuTree(list, 0)
	return tree, nil
}

func BuildMenuTree(menus []*models.Menu, parentID int) []*models.Menu {
	tree := make([]*models.Menu, 0)
	for _, menu := range menus {
		if menu.ParentID == parentID {
			children := BuildMenuTree(menus, menu.ID)
			if len(children) > 0 {
				menu.Children = children
			}
			tree = append(tree, menu)
		}
	}

	sort.Slice(tree, func(i, j int) bool {
		return tree[i].Sort < tree[j].Sort
	})

	return tree
}

func CreateMenu(menu *models.Menu) error {
	_, err := repository.GetMenuByTitle(menu.Title, 0)
	if err == nil {
		return e.ErrMenuTitleExists
	}
	if !gorm.IsRecordNotFoundError(err) {
		return err
	}
	return repository.CreateMenu(menu)
}

func UpdateMenu(id int64, req *models.Menu) error {
	if _, err := repository.GetMenuByID(id); err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return e.ErrMenuNotFound
		}
		return err
	}

	if _, err := repository.GetMenuByTitle(req.Title, id); err == nil {
		return e.ErrMenuTitleExists
	} else if !gorm.IsRecordNotFoundError(err) {
		return err
	}

	// A menu can't be its own parent, and (optionally) you may want to guard
	// against setting parent_id to one of its own descendants — omitted here
	// for simplicity but worth adding if deep nesting is allowed.
	updates := map[string]interface{}{
		"parent_id":  req.ParentID,
		"title":      req.Title,
		"path":       req.Path,
		"component":  req.Component,
		"icon":       req.Icon,
		"permission": req.Permission,
		"type":       req.Type,
		"status":     req.Status,
		"sort":       req.Sort,
	}
	return repository.UpdateMenu(id, updates)
}

func DeleteMenu(id int64) error {
	if _, err := repository.GetMenuByID(id); err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return e.ErrMenuNotFound
		}
		return err
	}

	count, err := repository.CountChildMenus(id)
	if err != nil {
		return err
	}
	if count > 0 {
		return e.ErrMenuHasChildren
	}

	return repository.DeleteMenu(id)
}

func UpdateMenuStatus(id int64, status int) error {
	if _, err := repository.GetMenuByID(id); err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return e.ErrMenuNotFound
		}
		return err
	}
	return repository.UpdateMenuStatus(id, status)
}

// func GetUserMenusAndPermissions(userID int) ([]*models.MenuVO, []string, error) {
// 	// 1. 查出该用户所有菜单记录
// 	allMenus, err := repository.GetMenusByUserID(userID)
// 	if err != nil {
// 		return nil, nil, err
// 	}
// 	fmt.Println(allMenus)
// 	// 2. 分离：type=2 的是按钮，取 permission 字段
// 	var permissions []string
// 	var menuList []*models.Menu

// 	for _, m := range allMenus {
// 		if m.Type == models.MenuTypeButton {
// 			if m.Permission != "" {
// 				permissions = append(permissions, m.Permission)
// 			}
// 		} else {
// 			menuList = append(menuList, m)
// 		}
// 	}

// 	// 3. 菜单列表递归组装树形结构
// 	menuTree := mvbuildMenuTree(menuList, 0)
// 	fmt.Println(menuTree)
// 	return menuTree, permissions, nil
// }

func GetUserMenusAndPermissions(userID int) ([]*models.MenuVO, []string, error) {
	allMenus, err := repository.GetMenusByUserID(userID)
	if err != nil {
		return nil, nil, err
	}

	var permissions []string
	var menuList []*models.Menu

	for _, m := range allMenus {
		if m.Permission != "" {
			permissions = append(permissions, m.Permission)
		}
		if m.Type == models.MenuTypeButton {
			if m.Permission != "" {
				permissions = append(permissions, m.Permission)
			}
		} else {
			menuList = append(menuList, m)
		}
	}

	menuTree := mvbuildMenuTree(menuList, 0)
	return menuTree, permissions, nil
}

// UserHasPermission checks the current database assignment so role changes apply
// to the next API request without waiting for the user's JWT to expire.
func UserHasPermission(userID int, permission string) (bool, error) {
	return UserHasAnyPermission(userID, []string{permission})
}

func UserHasAnyPermission(userID int, permissions []string) (bool, error) {
	menus, err := repository.GetMenusByUserID(userID)
	if err != nil {
		return false, err
	}
	wanted := make(map[string]struct{}, len(permissions))
	for _, permission := range permissions {
		wanted[permission] = struct{}{}
	}
	for _, menu := range menus {
		if _, ok := wanted[menu.Permission]; ok {
			return true, nil
		}
	}
	return false, nil
}

func mvbuildMenuTree(menus []*models.Menu, parentID int) []*models.MenuVO {
	var result []*models.MenuVO
	for _, m := range menus {
		if m.ParentID != parentID {
			continue
		}
		vo := &models.MenuVO{
			ID:        m.ID,
			ParentID:  m.ParentID,
			Title:     m.Title,
			Path:      m.Path,
			Component: m.Component,
			Icon:      m.Icon,
			Sort:      m.Sort,
		}
		// 递归挂载子节点
		vo.Children = mvbuildMenuTree(menus, m.ID)
		result = append(result, vo)
	}
	return result
}
